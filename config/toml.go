package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// applyToml layers config.toml, the canonical user configuration, over the
// built-in and JSON settings. PLAT_CONFIG names the file explicitly; a missing
// explicit file is an error, a missing default file is not. Load("") parses the
// embedded defaults only: package seeds use it before main reports config errors.
func (c *Config) applyToml(userDir string) error {
	if userDir == "" {
		return nil
	}
	path, forced := os.Getenv("PLAT_CONFIG"), os.Getenv("PLAT_CONFIG") != ""
	if path == "" {
		path = filepath.Join(userDir, "config.toml")
	}
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) && !forced {
		return nil
	}
	if err != nil {
		return fmt.Errorf("PLAT_CONFIG file not found: %s", path)
	}
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	t := &tomlLoader{c: c, path: path}
	for _, section := range slices.Sorted(maps.Keys(doc)) {
		table, ok := doc[section].(map[string]any)
		if !ok {
			return t.errorf("section [%s] must be a table", section)
		}
		if section == "theme" {
			if err := t.theme(table); err != nil {
				return err
			}
			continue
		}
		if err := t.section(section, table); err != nil {
			return err
		}
	}
	return nil
}

type tomlLoader struct {
	c    *Config
	path string
}

func (t *tomlLoader) errorf(format string, args ...any) error {
	return fmt.Errorf("%s: %s", t.path, fmt.Sprintf(format, args...))
}

func (t *tomlLoader) section(name string, table map[string]any) error {
	keys, ok := sectionKeys[name]
	if !ok {
		return t.errorf("unknown section [%s] (did you mean [%s]?)", name, nearest(name, slices.Sorted(maps.Keys(sectionKeys))))
	}
	for _, key := range slices.Sorted(maps.Keys(table)) {
		apply, known := keys[key]
		if !known {
			if apply, known = keys["*"]; known {
				if err := apply(t, key, table[key]); err != nil {
					return t.errorf("[%s] %s: %s", name, key, err)
				}
				continue
			}
			return t.errorf("unknown key %s in [%s] (did you mean %s?)", key, name, nearest(key, slices.Sorted(maps.Keys(keys))))
		}
		if err := apply(t, key, table[key]); err != nil {
			return t.errorf("[%s] %s: %s", name, key, err)
		}
	}
	return nil
}

// sectionKeys lists every accepted key per section; each entry validates its
// value and applies it, or ignores it when the setting has no effect yet.
var sectionKeys = map[string]map[string]func(*tomlLoader, string, any) error{
	"editor": {
		"line_numbers": func(t *tomlLoader, _ string, v any) error { return setBool(&t.c.Settings.LineNumbers, v) },
		"indent_width": func(t *tomlLoader, _ string, v any) error { return setClampedInt(&t.c.Settings.TabWidth, v, 1, 8) },
		"syntax":       ignore,
		"theme": func(t *tomlLoader, _ string, v any) error {
			name, ok := v.(string)
			if !ok {
				return errors.New("theme must be a name")
			}
			t.themeFile(name)
			return nil
		},
		"key_debug":       ignore,
		"git_gutter":      ignore,
		"terminal_height": ignore,
		"format_on_save":  func(t *tomlLoader, _ string, v any) error { return setBool(&t.c.Settings.FormatOnSave, v) },
	},
	"sidebar": {
		"width": func(t *tomlLoader, _ string, v any) error {
			return setClampedInt(&t.c.Settings.SidebarWidth, v, 10, 50)
		},
		"ignore": ignore,
		"icons":  ignore,
	},
	"ui": {
		"mouse": ignore,
	},
	"lsp":        {"*": setServer},
	"formatting": {"*": setFormatter},
	"keys":       {"*": setKey},
}

func ignore(_ *tomlLoader, _ string, v any) error {
	switch v.(type) {
	case bool, string, int64, []any:
		return nil
	}
	return errors.New("value has an unexpected type")
}

// theme has its own ui and syntax subtables.
func (t *tomlLoader) theme(table map[string]any) error {
	handlers := map[string]func(map[string]any) error{
		"ui":     t.themeUI,
		"syntax": t.themeSyntax,
	}
	for _, name := range slices.Sorted(maps.Keys(table)) {
		handler, known := handlers[name]
		if !known {
			return t.errorf("unknown section [theme.%s] (did you mean [theme.%s]?)", name, nearest(name, slices.Sorted(maps.Keys(handlers))))
		}
		sub, ok := table[name].(map[string]any)
		if !ok {
			return t.errorf("[theme.%s] must be a table", name)
		}
		if err := handler(sub); err != nil {
			return err
		}
	}
	return nil
}

// themeFile layers themes/<name>.toml, next to the config, under the
// [theme.ui]/[theme.syntax] overrides; the built-in base is the fallback and
// a missing or broken file only warns (REFERENCE: Themes).
func (t *tomlLoader) themeFile(name string) {
	if name == "" || name == "dark" {
		return
	}
	path := filepath.Join(filepath.Dir(t.path), "themes", name+".toml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.c.ThemeWarning = fmt.Sprintf("theme %q not found: %s", name, path)
		return
	}
	var doc struct {
		UI     map[string]any `toml:"ui"`
		Syntax map[string]any `toml:"syntax"`
	}
	if err := toml.Unmarshal(data, &doc); err != nil {
		t.c.ThemeWarning = fmt.Sprintf("theme %q is broken: %v", name, err)
		return
	}
	theme, err := mergeTheme(t.c.Theme, doc.UI, doc.Syntax)
	if err != nil {
		t.c.ThemeWarning = fmt.Sprintf("theme %q: %v", name, err)
		return
	}
	t.c.Theme = theme
}

// themeFileUI maps a theme file's [ui] keys onto palette fields: the field and
// which part of the colour applies. Keys platypus has no field for yet
// (status_mode, tab_*, current_line_no, completion_sel, sidebar_*, palette_sel,
// find_match fg, breadcrumbs, diag_info/hint) are ignored.
var themeFileUI = map[string]struct{ field, part string }{
	"default":    {"foreground", "fg"},
	"line_no":    {"muted", "fg"},
	"selection":  {"selection", "bg"},
	"status_bar": {"status_bar", "bg"},
	"menu_bg":    {"panel_background", "bg"},
	"find_match": {"search_match", "bg"},
	"diag_error": {"error", "fg"},
	"diag_warn":  {"warning", "fg"},
}

func mergeTheme(base Theme, ui, syntax map[string]any) (Theme, error) {
	theme := base
	for _, name := range slices.Sorted(maps.Keys(ui)) {
		target, known := themeFileUI[name]
		if !known {
			continue
		}
		if name == "default" {
			if bg, err := colorSpecPart(ui["default"], "bg"); err == nil {
				theme.Background = bg
			}
		}
		spec, err := colorSpecPart(ui[name], target.part)
		if err != nil {
			return base, fmt.Errorf("ui %s: %w", name, err)
		}
		if field, ok := themeUIField(&theme, target.field); ok {
			*field = spec
		}
	}
	if len(syntax) > 0 {
		merged := make(map[string]string, len(base.Syntax)+len(syntax))
		maps.Copy(merged, base.Syntax)
		for _, name := range slices.Sorted(maps.Keys(syntax)) {
			spec, err := colorSpec(syntax[name])
			if err != nil {
				return base, fmt.Errorf("syntax %s: %w", name, err)
			}
			merged[name] = spec
		}
		theme.Syntax = merged
	}
	return theme, nil
}

var themeUIKeyNames = []string{
	"background", "panel_background", "border", "foreground", "muted", "accent",
	"modal_border", "success", "selection", "search_match", "cursor_line",
	"error", "warning", "status_bar", "bright_text", "dark_text",
}

func themeUIField(t *Theme, name string) (*string, bool) {
	switch name {
	case "background":
		return &t.Background, true
	case "panel_background":
		return &t.PanelBackground, true
	case "border":
		return &t.Border, true
	case "foreground":
		return &t.Foreground, true
	case "muted":
		return &t.Muted, true
	case "accent":
		return &t.Accent, true
	case "modal_border":
		return &t.ModalBorder, true
	case "success":
		return &t.Success, true
	case "selection":
		return &t.Selection, true
	case "search_match":
		return &t.SearchMatch, true
	case "cursor_line":
		return &t.CursorLine, true
	case "error":
		return &t.Error, true
	case "warning":
		return &t.Warning, true
	case "status_bar":
		return &t.StatusBar, true
	case "bright_text":
		return &t.BrightText, true
	case "dark_text":
		return &t.DarkText, true
	}
	return nil, false
}

func (t *tomlLoader) themeUI(table map[string]any) error {
	for _, name := range slices.Sorted(maps.Keys(table)) {
		field, known := themeUIField(&t.c.Theme, name)
		if !known {
			return t.errorf("unknown theme ui key: %s (did you mean %s?)", name, nearest(name, themeUIKeyNames))
		}
		part := "fg"
		if isBackgroundField(name) {
			part = "bg"
		}
		spec, err := colorSpecPart(table[name], part)
		if err != nil {
			return t.errorf("theme.ui %s: %s", name, err)
		}
		*field = spec
	}
	return nil
}

// isBackgroundField names the theme fields the UI paints as backgrounds.
func isBackgroundField(name string) bool {
	switch name {
	case "background", "panel_background", "selection", "search_match", "cursor_line", "status_bar":
		return true
	}
	return false
}

func (t *tomlLoader) themeSyntax(table map[string]any) error {
	if t.c.Theme.Syntax == nil {
		t.c.Theme.Syntax = map[string]string{}
	}
	for _, name := range slices.Sorted(maps.Keys(table)) {
		spec, err := colorSpec(table[name])
		if err != nil {
			return t.errorf("theme.syntax %s: %s", name, err)
		}
		t.c.Theme.Syntax[name] = spec
	}
	return nil
}

func colorSpec(v any) (string, error) {
	return colorSpecPart(v, "fg")
}

// colorSpecPart validates one color from the reference grammar: named,
// bright-*, light-* alias, dark-cyan/dark-yellow, gray/grey, reset, hex or
// 256 index. Tables carry { fg, bg, ... }; first names the part to apply.
func colorSpecPart(v any, first string) (string, error) {
	switch value := v.(type) {
	case int64:
		if value < 0 || value > 255 {
			return "", fmt.Errorf("color index %d is out of range", value)
		}
		return strconv.FormatInt(value, 10), nil
	case string:
		return normalizeColor(value)
	case map[string]any:
		part, ok := value[first]
		if !ok {
			part, ok = value[otherPart(first)]
		}
		if !ok {
			return "", errors.New("table needs fg or bg")
		}
		return colorSpec(part)
	}
	return "", fmt.Errorf("%v is not a color", v)
}

func otherPart(part string) string {
	if part == "fg" {
		return "bg"
	}
	return "fg"
}

var colorNames = map[string]string{
	"black": "black", "white": "white", "red": "red", "green": "green",
	"yellow": "yellow", "blue": "blue", "magenta": "magenta", "cyan": "cyan",
	"gray": "gray", "grey": "gray", "dark-gray": "gray", "dark-grey": "gray",
	"dark-cyan": "cyan", "dark-yellow": "yellow",
	"bright-black": "bright-black", "bright-red": "bright-red", "bright-green": "bright-green",
	"bright-yellow": "bright-yellow", "bright-blue": "bright-blue", "bright-magenta": "bright-magenta",
	"bright-cyan": "bright-cyan", "bright-white": "bright-white",
	"reset": "",
}

func normalizeColor(s string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(s))
	if color, ok := colorNames[name]; ok {
		return color, nil
	}
	if light, ok := strings.CutPrefix(name, "light-"); ok {
		return "bright-" + light, nil
	}
	if bright, ok := strings.CutPrefix(name, "bright-"); ok {
		if !slices.Contains([]string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}, bright) {
			return "", fmt.Errorf("invalid color %q", s)
		}
		return "bright-" + bright, nil
	}
	if isHexColor(name) || isDecimal(name) {
		return name, nil
	}
	return "", fmt.Errorf("invalid color %q", s)
}

func isHexColor(s string) bool {
	if !strings.HasPrefix(s, "#") {
		return false
	}
	digits := strings.TrimPrefix(s, "#")
	if len(digits) != 3 && len(digits) != 6 {
		return false
	}
	return strings.IndexFunc(digits, func(r rune) bool {
		return !strings.ContainsRune("0123456789abcdefABCDEF", r)
	}) < 0
}

func isDecimal(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

func setBool(target *bool, v any) error {
	value, ok := v.(bool)
	if !ok {
		return fmt.Errorf("%v is not a bool", v)
	}
	*target = value
	return nil
}

func setClampedInt(target *int, v any, low, high int) error {
	value, ok := v.(int64)
	if !ok {
		return fmt.Errorf("%v is not an int", v)
	}
	*target = min(max(int(value), low), high)
	return nil
}

func commandArgs(v any) ([]string, bool) {
	switch value := v.(type) {
	case bool:
		return nil, value
	case string:
		if value == "" {
			return nil, false
		}
		return strings.Fields(value), true
	case []any:
		args := make([]string, 0, len(value))
		for _, part := range value {
			text, ok := part.(string)
			if !ok {
				return nil, false
			}
			args = append(args, text)
		}
		return args, len(args) > 0
	}
	return nil, false
}

func setServer(t *tomlLoader, lang string, v any) error {
	args, ok := commandArgs(v)
	if !ok {
		delete(t.c.Languages.Servers, lang)
		return nil
	}
	t.c.Languages.Servers[lang] = args
	return nil
}

func setFormatter(t *tomlLoader, lang string, v any) error {
	args, ok := commandArgs(v)
	if !ok {
		delete(t.c.Languages.Formatting, lang)
		return nil
	}
	if t.c.Languages.Formatting == nil {
		t.c.Languages.Formatting = map[string][]string{}
	}
	t.c.Languages.Formatting[lang] = args
	return nil
}

// setKey takes a keyspec as its name and the action to bind as its value;
// binding to "none" unbinds the key everywhere.
func setKey(t *tomlLoader, keyspec string, v any) error {
	action, ok := v.(string)
	if !ok {
		return fmt.Errorf("%q must be bound to a string", keyspec)
	}
	key, err := parseKeySpec(keyspec)
	if err != nil {
		return fmt.Errorf("%s", err)
	}
	for _, table := range []map[string]string{t.c.Keymap.Global, t.c.Keymap.Editor, t.c.Keymap.Tree, t.c.Keymap.Action, t.c.Keymap.Edit} {
		delete(table, key)
	}
	if action == "none" {
		return nil
	}
	binding, known := keyBindings[action]
	if !known {
		return fmt.Errorf("unknown action %q (did you mean %s?)", action, nearest(action, slices.Sorted(maps.Keys(keyBindings))))
	}
	table, ok := t.c.Keymap.table(binding.Table)
	if !ok {
		return fmt.Errorf("no key table named %s", binding.Table)
	}
	table[key] = binding.Action
	return nil
}

// nearest suggests the accepted name closest to a typo.
func nearest(given string, options []string) string {
	best, bestDistance := "", len(given)+1
	for _, option := range options {
		if distance := levenshtein(given, option); distance < bestDistance {
			best, bestDistance = option, distance
		}
	}
	return best
}

func levenshtein(a, b string) int {
	rows := make([]int, len(b)+1)
	for j := range rows {
		rows[j] = j
	}
	for i := 1; i <= len(a); i++ {
		diagonal := rows[0]
		rows[0] = i
		for j := 1; j <= len(b); j++ {
			above := rows[j]
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			rows[j] = min(min(above+1, rows[j-1]+1), diagonal+cost)
			diagonal = above
		}
	}
	return rows[len(b)]
}

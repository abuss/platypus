package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadWithToml(t *testing.T, toml string) (*Config, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(dir)
}

func TestTomlMissingOverrideIsError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone.toml")
	t.Setenv("PLAT_CONFIG", missing)
	_, err := Load(t.TempDir())
	if err == nil {
		t.Fatal("a PLAT_CONFIG file that does not exist must be an error")
	}
	if !strings.Contains(err.Error(), missing) {
		t.Fatalf("error should name the missing file, got: %v", err)
	}
}

func TestEmbeddedDefaultsIgnoreTheUserEnvironment(t *testing.T) {
	t.Setenv("PLAT_CONFIG", filepath.Join(t.TempDir(), "gone.toml"))
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("the embedded defaults must not read the user environment: %v", err)
	}
	if got, want := cfg.Settings.SidebarWidth, Builtin().Settings.SidebarWidth; got != want {
		t.Fatalf("embedded sidebar width changed: got %d, want %d", got, want)
	}
}

func TestTomlDefaultFileIsOptional(t *testing.T) {
	cfg, err := Load(t.TempDir())
	if err != nil {
		t.Fatalf("a missing config.toml must stay silent: %v", err)
	}
	if got, want := cfg.Settings.SidebarWidth, Builtin().Settings.SidebarWidth; got != want {
		t.Fatalf("built-in sidebar width lost: got %d, want %d", got, want)
	}
}

func TestUnknownKeyReportsNameAndSuggestion(t *testing.T) {
	_, err := loadWithToml(t, "[editor]\nident_width = 2\n")
	if err == nil {
		t.Fatal("an unknown key must be an error")
	}
	if !strings.Contains(err.Error(), "ident_width") {
		t.Errorf("error must name the unknown key, got: %v", err)
	}
	if !strings.Contains(err.Error(), "indent_width") {
		t.Errorf("error must suggest the nearest name, got: %v", err)
	}
}

func TestUnknownSectionIsError(t *testing.T) {
	_, err := loadWithToml(t, "[editer]\nindent_width = 2\n")
	if err == nil {
		t.Fatal("an unknown section must be an error")
	}
	if !strings.Contains(err.Error(), "editer") || !strings.Contains(err.Error(), "editor") {
		t.Errorf("error must name the section and suggest the nearest one, got: %v", err)
	}
}

func TestTomlOverridesBuiltIns(t *testing.T) {
	cfg, err := loadWithToml(t, `
[editor]
indent_width = 3
format_on_save = false
line_numbers = false

[sidebar]
width = 30

[lsp]
go = ["gopls", "-v"]
rust = false

[formatting]
go = ["gofmt", "-w", "{file}"]
`)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Settings.TabWidth; got != 3 {
		t.Errorf("indent_width: got %d, want 3", got)
	}
	if cfg.Settings.FormatOnSave {
		t.Error("format_on_save = false must clear the setting")
	}
	if got := cfg.Settings.SidebarWidth; got != 30 {
		t.Errorf("sidebar width: got %d, want 30", got)
	}
	if cfg.Settings.LineNumbers {
		t.Error("line_numbers = false must clear the setting")
	}
	if server, fields, ok := cfg.Languages.LookupServer("go"); !ok || server != "gopls" || fields[0] != "-v" {
		t.Errorf("lsp override for go: got %q %v ok=%v", server, fields, ok)
	}
	if _, _, ok := cfg.Languages.LookupServer("rust"); ok {
		t.Error("rust = false must disable the language server")
	}
	if args, ok := cfg.Languages.Formatting["go"]; !ok || args[0] != "gofmt" {
		t.Errorf("formatting command for go: got %v", args)
	}
}

func TestTomlIndentWidthIsClamped(t *testing.T) {
	cfg, err := loadWithToml(t, "[editor]\nindent_width = 20\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Settings.TabWidth != 8 {
		t.Errorf("indent_width must clamp at 8, got %d", cfg.Settings.TabWidth)
	}
}

func TestTomlThemeOverrides(t *testing.T) {
	cfg, err := loadWithToml(t, `
[theme.ui]
accent = "#ff0000"
foreground = "blue"
status_bar = { fg = "white", bg = "#1e1e2e" }

[theme.syntax]
keyword = { fg = "magenta", bold = true }
comment = "gray"
function = 5
`)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme.Accent != "#ff0000" {
		t.Errorf("accent: got %q", cfg.Theme.Accent)
	}
	if cfg.Theme.Foreground != "blue" {
		t.Errorf("foreground: got %q", cfg.Theme.Foreground)
	}
	if cfg.Theme.StatusBar != "#1e1e2e" {
		t.Errorf("status_bar bg: got %q", cfg.Theme.StatusBar)
	}
	if cfg.Theme.Syntax["keyword"] != "magenta" {
		t.Errorf("syntax keyword: got %q", cfg.Theme.Syntax["keyword"])
	}
	if cfg.Theme.Syntax["comment"] != "gray" {
		t.Errorf("syntax comment: got %q", cfg.Theme.Syntax["comment"])
	}
	if cfg.Theme.Syntax["function"] != "5" {
		t.Errorf("index color must be kept as written, got %q", cfg.Theme.Syntax["function"])
	}
}

func TestEditorThemeSelectsThemeFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[editor]\ntheme = \"tokyonight\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	theme := `
[ui]
default = { fg = "#c0caf5", bg = "#1a1b26" }
line_no = { fg = "#3b4261" }
selection = { bg = "#283457" }
status_bar = { fg = "#c0caf5", bg = "#16161e" }
menu_bg = { bg = "#16161e" }
find_match = { fg = "#1a1b26", bg = "#e0af68" }
diag_error = { fg = "#f7768e" }
status_mode = { fg = "#7aa2f7", bold = true }
tab_active = { bold = true }

[syntax]
keyword = { fg = "#bb9af7" }
"function.method" = { fg = "#7aa2f7" }
comment = { fg = "#565f89", italic = true }
`
	if err := os.WriteFile(filepath.Join(dir, "themes", "tokyonight.toml"), []byte(theme), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct{ name, got, want string }{
		{"foreground", cfg.Theme.Foreground, "#c0caf5"},
		{"background", cfg.Theme.Background, "#1a1b26"},
		{"muted", cfg.Theme.Muted, "#3b4261"},
		{"selection", cfg.Theme.Selection, "#283457"},
		{"status_bar", cfg.Theme.StatusBar, "#16161e"},
		{"panel_background", cfg.Theme.PanelBackground, "#16161e"},
		{"search_match", cfg.Theme.SearchMatch, "#e0af68"},
		{"error", cfg.Theme.Error, "#f7768e"},
		{"syntax keyword", cfg.Theme.Syntax["keyword"], "#bb9af7"},
		{"syntax function.method", cfg.Theme.Syntax["function.method"], "#7aa2f7"},
		{"syntax comment", cfg.Theme.Syntax["comment"], "#565f89"},
	} {
		if check.got != check.want {
			t.Errorf("%s: got %q want %q", check.name, check.got, check.want)
		}
	}
	if cfg.ThemeWarning != "" {
		t.Errorf("unmapped keys like status_mode should be ignored, warning %q", cfg.ThemeWarning)
	}
}

func TestThemeUIOverridesBeatThemeFile(t *testing.T) {
	dir := t.TempDir()
	toml := "[editor]\ntheme = \"one\"\n\n[theme.ui]\nbackground = \"blue\"\n"
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := "[ui]\ndefault = { fg = \"white\", bg = \"#111111\" }\n"
	if err := os.WriteFile(filepath.Join(dir, "themes", "one.toml"), []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme.Background != "blue" {
		t.Errorf("[theme.ui] must win over the theme file, got %q", cfg.Theme.Background)
	}
	if cfg.Theme.Foreground != "white" {
		t.Errorf("foreground: got %q", cfg.Theme.Foreground)
	}
}

func TestMissingThemeFileWarnsWithoutFailing(t *testing.T) {
	cfg, err := loadWithToml(t, "[editor]\ntheme = \"nope\"\n")
	if err != nil {
		t.Fatalf("a missing theme file must not fail the load: %v", err)
	}
	if !strings.Contains(cfg.ThemeWarning, "nope") {
		t.Errorf("warning should name the theme, got %q", cfg.ThemeWarning)
	}
	if cfg.Theme.Foreground != Default().Theme.Foreground {
		t.Errorf("the palette should stay at the built-in base, got %q", cfg.Theme.Foreground)
	}
}

func TestTomlThemeColorAliasesNormalize(t *testing.T) {
	cfg, err := loadWithToml(t, `
[theme.ui]
accent = "light-cyan"
muted = "dark-yellow"
bright_text = "reset"
`)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme.Accent != "bright-cyan" {
		t.Errorf("light-cyan must normalize to bright-cyan, got %q", cfg.Theme.Accent)
	}
	if cfg.Theme.Muted != "yellow" {
		t.Errorf("dark-yellow must normalize to yellow, got %q", cfg.Theme.Muted)
	}
	if cfg.Theme.BrightText != "" {
		t.Errorf(`reset must clear the color, got %q`, cfg.Theme.BrightText)
	}
}

func TestTomlInvalidColorIsError(t *testing.T) {
	_, err := loadWithToml(t, "[theme.ui]\nforeground = \"notacolor\"\n")
	if err == nil {
		t.Fatal("an invalid color must be an error")
	}
	if !strings.Contains(err.Error(), "notacolor") {
		t.Errorf("error should name the bad color, got: %v", err)
	}
}

func TestTomlKeysOverrideBuiltInBindings(t *testing.T) {
	cfg, err := loadWithToml(t, `
[keys]
"C-q" = "close_buffer"
"A-Right" = "move.word_next"
"C-\\" = "none"
"C-S-End" = "move.buffer_end"
`)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Keymap.Global["ctrl+q"] != "closeTab" {
		t.Errorf("close_buffer: global map is %v", cfg.Keymap.Global)
	}
	if cfg.Keymap.Editor["alt+right"] != "nextWord" {
		t.Errorf("move.word_next: editor map is %v", cfg.Keymap.Editor)
	}
	for name, table := range map[string]map[string]string{"global": cfg.Keymap.Global, "editor": cfg.Keymap.Editor, "tree": cfg.Keymap.Tree, "action": cfg.Keymap.Action, "edit": cfg.Keymap.Edit} {
		if action, bound := table["ctrl+\\"]; bound {
			t.Errorf(`toggle_terminal = none must unbind ctrl+\, %s still binds %q`, name, action)
		}
	}
	if cfg.Keymap.Editor["ctrl+shift+end"] != "documentEnd" {
		t.Errorf("move.buffer_end: editor map is %v", cfg.Keymap.Editor)
	}
}

func TestTomlUnknownActionSuggests(t *testing.T) {
	_, err := loadWithToml(t, "[keys]\n\"C-q\" = \"close_buferr\"\n")
	if err == nil {
		t.Fatal("an unknown action must be an error")
	}
	if !strings.Contains(err.Error(), "close_buferr") || !strings.Contains(err.Error(), "close_buffer") {
		t.Errorf("error must name the action and suggest the nearest, got: %v", err)
	}
}

func TestTomlShiftKeyCanonicalizes(t *testing.T) {
	cfg, err := loadWithToml(t, "[keys]\n\"S-9\" = \"save\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Keymap.Global["("] != "save" {
		t.Errorf("S-9 must bind the shifted glyph the terminal reports, global map is %v", cfg.Keymap.Global)
	}
}

func TestTomlUnbindClearsTheEditTable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keymap.json"), []byte(`{"edit": {"ctrl+u": "undo"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[keys]\n\"C-u\" = \"none\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if action, bound := cfg.Keymap.Edit["ctrl+u"]; bound {
		t.Errorf(`none must unbind ctrl+u from edit, still bound to %q`, action)
	}
}

func TestTomlTypeErrorsNameTheFileAndKey(t *testing.T) {
	_, err := loadWithToml(t, "[editor]\nline_numbers = \"yes\"\n")
	if err == nil {
		t.Fatal(`line_numbers = "yes" must be an error`)
	}
	if !strings.Contains(err.Error(), "config.toml") || !strings.Contains(err.Error(), "line_numbers") {
		t.Errorf("error must name the file and the key, got: %v", err)
	}
}

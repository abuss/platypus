package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultsLoad(t *testing.T) {
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if c.Settings.TabWidth != 4 || c.Theme.Accent == "" || c.Icons.ByExtension[".go"].Glyph == "" {
		t.Fatalf("defaults not loaded: %+v", c.Settings)
	}
	if c.Languages.Extensions[".go"].Server != "go" || c.Languages.Servers["go"][0] != "gopls" {
		t.Fatal("languages not loaded")
	}
	if c.Keymap.Global["ctrl+s"] != "save" || c.Keymap.Editor["ctrl+z"] != "undo" {
		t.Fatal("keymap not loaded")
	}
}

func TestUserFilesOverrideOnlyWhatTheyMention(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"tabWidth": 2}`), 0o644)
	os.WriteFile(filepath.Join(dir, "icons.json"), []byte(`{"byExtension": {".zz": {"glyph": "Z", "color": "#fff"}}}`), 0o644)
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Settings.TabWidth != 2 || c.Settings.SidebarWidth != Default().Settings.SidebarWidth {
		t.Fatalf("settings merge: %+v", c.Settings)
	}
	if c.Icons.ByExtension[".zz"].Glyph != "Z" || c.Icons.ByExtension[".go"].Glyph == "" {
		t.Fatal("icon maps should merge")
	}
}

// An old config file can spell a section as null (an editor from before this
// port writes it that way). Dropping the section's defaults loses every binding
// in it, which showed up as Action mode doing nothing at all.
func TestNullSectionKeepsTheDefaults(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "keymap.json"), []byte(`{"global": {"ctrl+q": "quit"}, "action": null, "edit": null}`), 0o644)
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Keymap.Action[":"] != "commandMode" {
		t.Fatalf(`"action": null should keep the default bindings, got %v`, c.Keymap.Action)
	}
	if c.Keymap.Edit == nil || len(c.Keymap.Edit) != len(Default().Keymap.Edit) {
		t.Fatalf(`"edit": null should keep the default bindings, got %v`, c.Keymap.Edit)
	}
	if c.Keymap.Global["ctrl+q"] != "quit" {
		t.Fatalf("the keys a user file does name should still apply, got %v", c.Keymap.Global)
	}
}

func TestBrokenUserFileNamesTheFile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "keymap.json"), []byte(`{oops`), 0o644)
	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "keymap.json") {
		t.Fatalf("err %v", err)
	}
}

func TestSaveSettingsRoundTrips(t *testing.T) {
	dir := t.TempDir()
	c, _ := Load(dir)
	c.Settings.ShowHiddenFiles = true
	if err := SaveSettings(dir, c.Settings); err != nil {
		t.Fatal(err)
	}
	again, _ := Load(dir)
	if !again.Settings.ShowHiddenFiles {
		t.Fatal("saved setting not loaded back")
	}
}

func TestConfigOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PLATYPUS_CONFIG", dir)
	if got := UserDir(); got != dir {
		t.Fatalf("got %s", got)
	}
}

func TestUserDirFollowsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
	if got := UserDir(); got != "/tmp/xdg/platypus" {
		t.Fatalf("got %s", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	if got := UserDir(); !strings.HasSuffix(got, "/.config/platypus") {
		t.Fatalf("got %s", got)
	}
}

func TestMenusLoad(t *testing.T) {
	c := Default()
	if len(c.Menus.MenuBar) == 0 || c.Menus.MenuBar[0].Title != "File" || len(c.Menus.ExplorerItem) == 0 {
		t.Fatal("menus not loaded")
	}
}

func TestSchemaCoversEverySettingKey(t *testing.T) {
	c := Default()
	known := map[string]bool{}
	for _, cat := range c.Schema.Categories {
		for _, item := range cat.Items {
			known[item.Key] = true
		}
	}
	for _, key := range []string{"tabWidth", "syntaxTheme", "hoverDelayMs", "multiClickMs", "showHiddenFiles", "maxFileBytes", "sidebarWidth", "menuBar"} {
		if !known[key] {
			t.Errorf("schema has no entry for %s", key)
		}
	}
}

func TestSaveKeymapRoundTrips(t *testing.T) {
	dir := t.TempDir()
	k := Default().Keymap
	k.Global["ctrl+t"] = "save"
	if err := SaveKeymap(dir, k); err != nil {
		t.Fatal(err)
	}
	again, _ := Load(dir)
	if again.Keymap.Global["ctrl+t"] != "save" {
		t.Fatal("keymap not saved")
	}
}

func TestThemeOverridesAndAutoSyntax(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "theme.json"), []byte(`{"accent": "#ff00ff"}`), 0o644)
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Theme.Accent != "#ff00ff" || c.Theme.Foreground != Default().Theme.Foreground {
		t.Fatal("a user theme.json overrides only what it sets")
	}
	if c.Settings.SyntaxTheme != "auto" {
		t.Fatalf("the raw choice must survive to the editor, got %q", c.Settings.SyntaxTheme)
	}
}

func TestMenuLabelsHaveNoEllipsis(t *testing.T) {
	for _, menu := range Default().Menus.MenuBar {
		for _, item := range menu.Items {
			if strings.Contains(item.Label, "...") || strings.Contains(item.Label, "…") {
				t.Errorf("%s › %q", menu.Title, item.Label)
			}
		}
	}
}

func TestDefaultThemeUsesTheTerminalBackground(t *testing.T) {
	theme := Default().Theme
	if theme.Background != "" || theme.StatusBar != "" {
		t.Fatalf("background %q status bar %q", theme.Background, theme.StatusBar)
	}
}

func TestDefaultThemePaintsNoBackgroundBands(t *testing.T) {
	theme := Default().Theme
	if theme.CursorLine != "" || theme.PanelBackground != "" {
		t.Fatalf("cursor line %q panel %q", theme.CursorLine, theme.PanelBackground)
	}
}

func TestAnOldOnOffFileWordsSettingNoLongerStopsTheStart(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"suggestFileWords": true}`), 0o644)
	cfg, err := Load(dir)
	if err != nil || cfg.Settings.SuggestFileWords != "fallback" {
		t.Fatalf("err %v, words %q", err, cfg.Settings.SuggestFileWords)
	}
}

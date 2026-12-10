package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"platypus/config"
	"platypus/internal/theme"
)

func TestChangingSyntaxThemeRecolorsOpenEditors(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nfunc main() {}\n"), 0o644)
	m.Open(path)
	before := m.View()
	changed := m.cfg.Settings
	changed.SyntaxTheme = "github"
	m.applySettings(changed)
	if m.View() == before {
		t.Fatal("switching the syntax theme should recolor the code")
	}
}

func TestSyntaxThemeChangedThroughSettingsDialog(t *testing.T) {
	m := openA(t)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}, Alt: true})
	m.View()
	before := m.cfg.Settings.SyntaxTheme
	for _, k := range []tea.KeyType{tea.KeyDown, tea.KeyRight} {
		m.Update(key(k))
		m.View()
	}
	if m.cfg.Settings.SyntaxTheme == before {
		t.Fatalf("syntax theme still %q", m.cfg.Settings.SyntaxTheme)
	}
}

func TestMousePicksASyntaxThemeFromTheSettingsDropdown(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nfunc main() {}\n"), 0o644)
	m.Open(path)
	before := m.View()
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}, Alt: true})
	m.View()
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	_, dx, dy, open := m.settings.Dropdown()
	if !open {
		t.Fatal("Enter should open the Syntax theme dropdown")
	}
	page := m.settingsWindow().Page()
	x, y := page.X+dx+2, page.Y+dy+2
	m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionRelease})
	if m.cfg.Settings.SyntaxTheme == "auto" {
		t.Fatalf("clicking a dropdown choice should commit it, theme still %q", m.cfg.Settings.SyntaxTheme)
	}
	if m.View() == before {
		t.Fatal("the open editor should be recolored")
	}
	defer m.applySettings(config.Default().Settings)
}

func TestThemeBackgroundIsPaintedEverywhere(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := openA(t)
	m.cfg.Theme.Background = "#ffffff"
	m.applySettings(m.cfg.Settings)
	defer theme.Apply(config.Default().Theme)
	view := m.View()
	background := "\x1b[48;2;255;255;255m"
	if !strings.HasPrefix(view, background) {
		t.Fatalf("screen should start on the theme background: %q", view[:20])
	}
	inner := strings.TrimSuffix(view, "\x1b[0m")
	if strings.Count(inner, "\x1b[0m") != strings.Count(inner, "\x1b[0m"+background) {
		t.Fatal("every reset inside the screen must restore the theme background")
	}
}

func TestChangingTheThemeRepaintsTheWholeScreen(t *testing.T) {
	m := openA(t)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}, Alt: true})
	m.View()
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	m.View()
	before := m.cfg.Settings.SyntaxTheme
	if _, cmd := m.Update(key(tea.KeyDown)); cmd != nil || m.cfg.Settings.SyntaxTheme != before {
		t.Fatal("browsing choices should only change the settings preview, not the IDE")
	}
	m.View()
	_, cmd := m.Update(key(tea.KeyEnter))
	if cmd == nil || fmt.Sprint(cmd()) != fmt.Sprint(tea.ClearScreen()) {
		t.Fatal("picking a theme should clear the screen so unchanged rows repaint")
	}
	defer m.applySettings(config.Default().Settings)
}

// A broken or missing theme file must never stop the editor; it warns in the
// status bar instead (REFERENCE: Themes).
func TestMissingThemeFileWarnsInTheStatusBar(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte("[editor]\ntheme = \"nope\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := New(dir, nil, cfg)
	if !strings.Contains(m.status, "nope") {
		t.Fatalf("status should warn about the theme, got %q", m.status)
	}
}

func TestDefaultThemeModalsUseTheQuietBorderColor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := openSettingsModal(t)
	top := strings.Split(m.View(), "\n")[m.settingsWindow().Frame().Y]
	sequence := func(c lipgloss.Color) string { return lipgloss.ColorProfile().Color(string(c)).Sequence(false) }
	if !strings.Contains(top, sequence(theme.Border)) || strings.Contains(top, sequence(theme.Accent)) {
		t.Fatal("the Default theme's modal border should be its grey border color, not the blue accent")
	}
}

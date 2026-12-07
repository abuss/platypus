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

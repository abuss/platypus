package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// REFERENCE: help, in action mode as ? and as :help, shows the keybindings for
// the current context.
func TestHelpShowsTheKeybindings(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, '?'))
	if m.settings == nil {
		t.Fatalf("? showed no keybindings: %s", screen(m))
	}
}

func TestColonHelpShowsTheKeybindings(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyEsc))
	for _, r := range ":help" {
		m.Update(key(tea.KeyRunes, r))
	}
	m.Update(key(tea.KeyEnter))
	if m.settings == nil {
		t.Fatalf(":help showed no keybindings: %s", screen(m))
	}
	if !strings.Contains(screen(m), "Global keys") {
		t.Fatalf("the keybindings panel should list the global keys: %s", screen(m))
	}
}

func screen(m *Model) string { return ansi.Strip(m.View()) }

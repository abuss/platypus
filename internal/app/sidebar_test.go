package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestHiddenSidebarViewDoesNotPanic(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m.sidebarVisible = false
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	_ = m.View()
}

func TestCtrlBTogglesSidebarVisibility(t *testing.T) {
	m, _, _ := setup(t)
	if m.sidebarVisible != true {
		t.Fatal("sidebar should be visible by default")
	}
	if got := m.cfg.Keymap.Global[key(tea.KeyCtrlB).String()]; got != "toggleTree" {
		t.Fatalf("ctrl+b maps to %q", got)
	}
	m.Update(key(tea.KeyCtrlB))
	if m.sidebarVisible {
		t.Fatal("Ctrl+B should hide the sidebar")
	}
	m.Update(key(tea.KeyCtrlB))
	if !m.sidebarVisible {
		t.Fatal("Ctrl+B should show the sidebar")
	}
}

func TestTerminalVisibleCtrlBControlsSidebar(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	before := m.sidebarVisible
	m.Update(key(tea.KeyCtrlB))
	// REFERENCE: while terminal owns the keyboard, Ctrl-B goes to the shell,
	// not the app — sidebar must NOT toggle.
	if m.sidebarVisible != before {
		t.Fatal("Ctrl+B toggled the sidebar — it should pass through to the shell per REFERENCE")
	}
}

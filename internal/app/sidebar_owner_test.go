package app

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestCtrlPOpensPicker verifies Ctrl-P opens the palette in file-picker mode.
func TestCtrlPOpensPicker(t *testing.T) {
	m, _, _ := setup(t)
	if got := m.cfg.Keymap.Global[key(tea.KeyCtrlP).String()]; got != "openFile" {
		t.Fatalf("ctrl+p should map to openFile, got %q", got)
	}
	m.Update(key(tea.KeyCtrlP))
	if m.palette == nil {
		t.Fatal("Ctrl-P should open the palette")
	}
	// File picker: SearchQuery is not active (no % prefix)
	if _, ok := m.palette.SearchQuery(); ok {
		t.Fatal("Ctrl-P should open file picker, not search mode")
	}
}

// TestCtrlTOpensPalette verifies Ctrl-T opens the command palette.
func TestCtrlTOpensPalette(t *testing.T) {
	m, _, _ := setup(t)
	if got := m.cfg.Keymap.Global[key(tea.KeyCtrlT).String()]; got != "palette" {
		t.Fatalf("ctrl+t should map to palette, got %q", got)
	}
	m.Update(key(tea.KeyCtrlT))
	if m.palette == nil {
		t.Fatal("Ctrl-T should open the command palette")
	}
}

// TestAltFOpensGlobalSearch verifies Alt-F opens the global workspace search.
func TestAltFOpensGlobalSearch(t *testing.T) {
	m, _, _ := setup(t)
	altF := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}, Alt: true}
	if got := m.cfg.Keymap.Global[altF.String()]; got != "globalSearch" {
		t.Fatalf("alt+f should map to globalSearch, got %q", got)
	}
	m.Update(altF)
	if m.palette == nil {
		t.Fatal("Alt-F should open search palette")
	}
	if m.search == nil {
		t.Fatal("Alt-F should initialize the search engine")
	}
	// Global search palette is in search mode (% prefix).
	if _, ok := m.palette.SearchQuery(); !ok {
		t.Fatal("Alt-F should open palette in search mode")
	}
}

// TestCtrlBAndCtrlPOwnSidebarModes verifies Ctrl-B tree toggle and Ctrl-P works while tree is focused.
func TestCtrlBAndCtrlPOwnSidebarModes(t *testing.T) {
	m, _, _ := setup(t)

	// Ctrl-B: sidebar was visible → now hidden
	m.Update(key(tea.KeyCtrlB))
	if m.sidebarVisible {
		t.Fatal("Ctrl-B should hide sidebar")
	}

	// Ctrl-B again → visible and focused on tree
	m.Update(key(tea.KeyCtrlB))
	if !m.sidebarVisible {
		t.Fatal("Ctrl-B should show sidebar")
	}
	if m.focus != focusTree {
		t.Fatal("Ctrl-B when opening sidebar should focus tree")
	}

	// Ctrl-P opens picker even when tree is focused (global chord)
	m.Update(key(tea.KeyCtrlP))
	if m.palette == nil {
		t.Fatal("Ctrl-P should open file picker even with sidebar focused")
	}
}

// TestCtrlShiftFOpensGlobalSearch verifies Ctrl-Shift-F also opens global workspace search.
func TestCtrlShiftFOpensGlobalSearch(t *testing.T) {
	m, _, _ := setup(t)
	if got := m.cfg.Keymap.Global["ctrl+shift+f"]; got != "globalSearch" {
		t.Fatalf("ctrl+shift+f should map to globalSearch, got %q", got)
	}
	m.runAction("globalSearch")
	if m.palette == nil {
		t.Fatal("globalSearch should open search palette")
	}
	if _, ok := m.palette.SearchQuery(); !ok {
		t.Fatal("globalSearch should open palette in search mode")
	}
}

// TestEscClearsFilterBeforeClosingSidebar verifies two-stage Esc in tree.
func TestEscClearsFilterBeforeClosingSidebar(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	// Focus tree
	m.setFocus(focusTree)

	// Type a char to set a filter
	m.Update(key(tea.KeyRunes, 'a'))
	if m.treeFilter == "" {
		t.Fatal("typing in tree should set a filter")
	}

	// First Esc: clears filter, stays in tree
	m.Update(key(tea.KeyEsc))
	if m.treeFilter != "" {
		t.Fatal("first Esc should clear filter")
	}
	if m.focus != focusTree {
		t.Fatal("first Esc with filter should not close sidebar")
	}

	// Second Esc: closes/leaves sidebar
	m.Update(key(tea.KeyEsc))
	if m.focus == focusTree {
		t.Fatal("second Esc should leave sidebar focus")
	}
}

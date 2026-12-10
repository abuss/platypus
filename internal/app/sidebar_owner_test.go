package app

import (
	"os"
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

// TestCtrlZAndCtrlYUndoRedoWithSidebarFocused pins REFERENCE: "Global Ctrl
// chords still work with the sidebar up: … Ctrl-Z Ctrl-Y … as usual."
func TestCtrlZAndCtrlYUndoRedoWithSidebarFocused(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	before := e.Buf.String()
	e.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("abc")})
	typed := e.Buf.String()
	m.setFocus(focusTree)
	m.Update(key(tea.KeyCtrlZ))
	if e.Buf.String() != before {
		t.Fatalf("ctrl+Z with the sidebar up should undo the buffer: got %q, want %q", e.Buf.String(), before)
	}
	m.Update(key(tea.KeyCtrlY))
	if e.Buf.String() != typed {
		t.Fatalf("ctrl+Y with the sidebar up should redo the buffer: got %q, want %q", e.Buf.String(), typed)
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

// TestTreeFilterChangesVisibleRows verifies that typing in a focused tree
// drives the filetree filter so only matching rows are shown.
func TestTreeFilterChangesVisibleRows(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.setFocus(focusTree)

	// Before filter: both a.txt and b.txt are visible.
	before := m.tree.Filter()
	if before != "" {
		t.Fatalf("filter should be empty at start, got %q", before)
	}

	// Type "a" — only a.txt should remain.
	m.Update(key(tea.KeyRunes, 'a'))
	if m.treeFilter != "a" {
		t.Fatalf("treeFilter should be %q, got %q", "a", m.treeFilter)
	}
	if m.tree.Filter() != "a" {
		t.Fatalf("tree.Filter() should be %q, got %q", "a", m.tree.Filter())
	}
	// b.txt must not appear in filtered nodes.
	for _, n := range m.tree.Nodes {
		if filepath.Base(n.Path) == "b.txt" {
			t.Fatal("b.txt should be filtered out when filter is 'a'")
		}
	}

	// Esc clears filter — b.txt reappears.
	m.Update(key(tea.KeyEsc))
	if m.treeFilter != "" {
		t.Fatal("Esc should clear treeFilter")
	}
	if m.tree.Filter() != "" {
		t.Fatal("Esc should clear tree.Filter()")
	}
	found := false
	for _, n := range m.tree.Nodes {
		if filepath.Base(n.Path) == "b.txt" {
			found = true
		}
	}
	if !found {
		t.Fatal("b.txt should reappear after filter cleared")
	}
}

// TestTreeFilterBackspaceEditsFilter verifies Backspace removes the last rune.
func TestTreeFilterBackspaceEditsFilter(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.setFocus(focusTree)

	m.Update(key(tea.KeyRunes, 'a'))
	m.Update(key(tea.KeyRunes, 'b'))
	if m.treeFilter != "ab" {
		t.Fatalf("expected filter 'ab', got %q", m.treeFilter)
	}
	m.Update(key(tea.KeyBackspace))
	if m.treeFilter != "a" {
		t.Fatalf("backspace should remove last char, got %q", m.treeFilter)
	}
	if m.tree.Filter() != "a" {
		t.Fatalf("tree.Filter() should follow treeFilter, got %q", m.tree.Filter())
	}
}

// REFERENCE: in the tree every printable character is a filter character, so
// vim-style k j h l n N r must not be shortcuts.
func TestTreeLettersOnlyFilter(t *testing.T) {
	for _, letter := range []rune{'k', 'j', 'h', 'l', 'n', 'N', 'r'} {
		m, _, _ := setup(t)
		m.Update(key(tea.KeyRunes, letter))
		if m.treeFilter != string(letter) {
			t.Errorf("%c set filter %q, want it as a filter char: %s", letter, m.treeFilter, m.View())
		}
		if m.promptVisible() || m.menu != nil {
			t.Errorf("%c opened a prompt or menu instead of filtering: %s", letter, m.View())
		}
	}
}

// REFERENCE: Alt-Enter in the sidebar makes the selected dir the new tree root.
func TestAltEnterReRootsTreeAtSelectedDir(t *testing.T) {
	m, dir, _ := setup(t)
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	m.tree.Refresh()
	m.tree.Cursor = 0 // select the sub dir, as a click would
	m.setFocus(focusTree)
	m.Update(tea.KeyMsg{Type: tea.KeyEnter, Alt: true})
	if m.tree.Root != sub {
		t.Fatalf("Alt-Enter should reroot to %s, got %s", sub, m.tree.Root)
	}
}

// REFERENCE: Esc enters action mode. With no buffer open the tree keeps
// focus, but action mode (and its ":" prompt) must still be reachable.
func TestEscapeFromTreeWithoutFilesOpensActionMode(t *testing.T) {
	m, _, _ := setup(t)
	if m.activeEditor() != nil {
		t.Fatal("this test needs no open files")
	}
	m.setFocus(focusTree)
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeAction {
		t.Fatalf("Esc should enter action mode, mode %v focus %v", m.Mode, m.focus)
	}
}

// REFERENCE: the sidebar owns its keys, even while action mode is active.
func TestTreeArrowsWorkInActionMode(t *testing.T) {
	m, dir, _ := setup(t)
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	m.tree.Refresh()
	m.setFocus(focusTree)
	m.Mode = ModeAction
	before := m.tree.Cursor
	m.Update(key(tea.KeyDown))
	if m.tree.Cursor == before {
		t.Fatalf("down should move the tree cursor, stayed at %d", before)
	}
}

// REFERENCE: Backspace edits the filter. With nothing typed it does nothing,
// it must never ask to delete the selected file.
func TestTreeBackspaceNeverDeletes(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyBackspace))
	if m.menu != nil {
		t.Fatalf("backspace on an empty filter asked to delete: %s", m.View())
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s should still be on disk: %v", name, err)
		}
	}
	m.Update(key(tea.KeyDelete))
	if m.menu == nil {
		t.Fatal("the delete key should still ask to delete the selection")
	}
}

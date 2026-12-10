package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/editor"
)

func TestDirtyTabMarksWithPlus(t *testing.T) {
	if editor.UnsavedMark(true) != "+" || editor.UnsavedMark(false) != "" {
		t.Errorf("the dirty mark is pinned to +, got %q", editor.UnsavedMark(true))
	}
}

func TestStatusBarRightSideLayout(t *testing.T) {
	m := openA(t)
	m.activeEditor().Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hello")})
	m.activeEditor().Key(tea.KeyMsg{Type: tea.KeyEnter})
	m.activeEditor().Key(tea.KeyMsg{Type: tea.KeyRight})
	line := statusLine(m)
	for _, want := range []string{"1 buffer"} {
		if !strings.Contains(line, want) {
			t.Errorf("status bar %q is missing %q", line, want)
		}
	}
	if !strings.HasSuffix(strings.TrimRight(line, " "), "2:2") {
		t.Errorf("the cursor should be the rightmost segment, got %q", line)
	}
}

func TestStatusBarShowsSelectionCount(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hello world")})
	e.Buf.Select(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 0, Col: 5})
	if got := statusLine(m); !strings.Contains(got, "5 selected") {
		t.Errorf("status bar should show the selection, got %q", got)
	}
}

func TestSingleBufferKeepsItsTabChip(t *testing.T) {
	m := openA(t)
	m.View()
	if row := m.tabBar(); !strings.Contains(row, "a.txt") {
		t.Errorf("one buffer should keep its chip (deviation from REFERENCE, see FEATURE_TRACKER.md): %q", row)
	}
	if m.tabs.Span(0).End <= m.tabs.Span(0).Start {
		t.Error("the tab region must stay clickable")
	}
}

func TestActionModeMovesWithArrowsHomeEndAndPages(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	e := m.activeEditor()
	m.Update(key(tea.KeyEnd))
	if e.Buf.Cursor.Col == 0 {
		t.Error("end should go to the line end")
	}
	m.Update(key(tea.KeyHome))
	if e.Buf.Cursor != (buffer.Pos{Row: 0, Col: 0}) {
		t.Errorf("home should go to the line start, got %v", e.Buf.Cursor)
	}
	m.Update(key(tea.KeyShiftRight))
	if _, _, ok := e.Buf.Selection(); !ok {
		t.Error("shift+arrow should extend the selection")
	}
	e.Buf.HasSel = false
	m.Update(key(tea.KeyDown))
	if e.Buf.Cursor.Row == 0 {
		t.Error("the down arrow should move in action mode")
	}
}

func TestActionModeSpaceSelectsCharAndJPasteYankedLine(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	e := m.activeEditor()
	m.Update(key(tea.KeyHome))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	if _, _, ok := e.Buf.Selection(); !ok {
		t.Fatal("space in action mode should start a char selection")
	}
	m.Update(key(tea.KeyHome))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m.Update(key(tea.KeyDown))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	if got := e.Buf.String(); !strings.Contains(got, "hello foo\nhello foo") {
		t.Errorf("p should paste the yanked line after the cursor, got %q", got)
	}
}

func TestActionModePPastesYankedLineAtCursor(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Row: 1, Col: 0})
	e.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("second")})
	m.Update(key(tea.KeyEsc))
	e.GoTo(buffer.Pos{Row: 0, Col: 0})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	e.GoTo(buffer.Pos{Row: 1, Col: 0})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'P'}})
	if got := e.Buf.String(); got != "hello foo\nhello foosecond" {
		t.Errorf("P should paste the yanked line at the cursor, got %q", got)
	}
	if e.Buf.Cursor != (buffer.Pos{Row: 1, Col: 9}) {
		t.Errorf("P should leave the cursor at the end of the paste, got %v", e.Buf.Cursor)
	}
}

func TestActionModeNNavigatesLastFind(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.Buf.Insert("hello foo hello bar")
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyHome))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m.Update(key(tea.KeyRunes, 'f'))
	m.Update(key(tea.KeyRunes, 'o'))
	m.Update(key(tea.KeyRunes, 'o'))
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyEsc))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	a, _, ok := e.Buf.Selection()
	if !ok || e.Buf.SelectedText() != "foo" || a == (buffer.Pos{Row: 0, Col: 6}) {
		t.Errorf("n should move to the next foo, selection %v ok=%v", a, ok)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'N'}})
	a, _, ok = e.Buf.Selection()
	if !ok || e.Buf.SelectedText() != "foo" || a != (buffer.Pos{Row: 0, Col: 6}) {
		t.Errorf("N should move back to the first foo, selection %v ok=%v", a, ok)
	}
}

// Action-mode keys dispatch only through the app's command table, so every
// name bound in the action keymap must exist there or it is a dead binding.
func TestEveryActionBindingResolvesToACommand(t *testing.T) {
	for key, name := range config.Default().Keymap.Action {
		if _, ok := commands[name]; !ok {
			t.Errorf("action key %q binds %q, which the app cannot dispatch", key, name)
		}
	}
}

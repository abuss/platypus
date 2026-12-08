package app

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
)

func TestQuitGuardWorksInActionMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyRunes, '!'))
	m.Update(key(tea.KeyEsc))
	if _, cmd := m.Update(key(tea.KeyCtrlQ)); cmd != nil {
		t.Fatal("dirty quit must confirm")
	}
	if m.Mode != ModeAction {
		t.Fatalf("mode changed during quit guard: %v", m.Mode)
	}
}

func TestActionKeymapDispatchesWordMotion(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	before := m.activeEditor().Buf.Cursor
	m.Update(key(tea.KeyRunes, 'w'))
	if m.activeEditor().Buf.Cursor == before {
		t.Fatal("w did not move the cursor")
	}
	afterForward := m.activeEditor().Buf.Cursor
	m.Update(key(tea.KeyRunes, 'b'))
	if m.activeEditor().Buf.Cursor != before {
		t.Fatalf("b did not return to %v, got %v (from %v)", before, m.activeEditor().Buf.Cursor, afterForward)
	}
}

func TestActionSelectionCommands(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'i'))
	if got := m.activeEditor().Buf.SelectedText(); got != "hello" {
		t.Fatalf("i selected %q", got)
	}
	m.Update(key(tea.KeyRunes, 'l'))
	if got := m.activeEditor().Buf.SelectedText(); got != "hello foo" {
		t.Fatalf("l selected %q", got)
	}
	m.Update(key(tea.KeyRunes, 'e'))
	if got := m.activeEditor().Buf.SelectedText(); got != "hello foo" {
		t.Fatalf("e selected %q", got)
	}
}

func TestActionMoveLineUpAndDown(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.Buf.Reload("one\ntwo\nthree\n")
	e.GoTo(buffer.Pos{Row: 1, Col: 1})
	m.Update(key(tea.KeyEsc))
	m.Update(tea.KeyMsg{Type: tea.KeyUp, Alt: true})
	if got := e.Buf.String(); got != "two\none\nthree\n" {
		t.Fatalf("move up got %q", got)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown, Alt: true})
	if got := e.Buf.String(); got != "one\ntwo\nthree\n" {
		t.Fatalf("move down got %q", got)
	}
}

func TestActionChangeReplacementUndoesAsOneStep(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'i'))
	m.Update(key(tea.KeyRunes, 'c'))
	m.Update(key(tea.KeyRunes, 'b'))
	m.Update(key(tea.KeyRunes, 'y'))
	m.Update(key(tea.KeyEsc))
	if got := m.activeEditor().Buf.String(); got != "by foo\n" {
		t.Fatalf("changed buffer %q", got)
	}
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlZ))
	if got := m.activeEditor().Buf.String(); got != "hello foo\n" {
		t.Fatalf("one undo left %q", got)
	}
}

func TestActionDeleteAndChange(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'l'))
	m.Update(key(tea.KeyRunes, 'd'))
	if got := m.activeEditor().Buf.String(); got != "\n" {
		t.Fatalf("d left %q", got)
	}
}

func TestActionYankCopiesSelection(t *testing.T) {
	m, dir, clip := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'i'))
	m.Update(key(tea.KeyRunes, 'y'))
	if clip.s != "hello" {
		t.Fatalf("yank copied %q", clip.s)
	}
}

func TestActionFAndFJumpChar(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'f'))
	m.Update(key(tea.KeyRunes, 'o'))
	if got := m.activeEditor().Buf.Cursor; got != (buffer.Pos{Row: 0, Col: 4}) {
		t.Fatalf("forward cursor at %v", got)
	}
	m.Update(key(tea.KeyRunes, 'F'))
	m.Update(key(tea.KeyRunes, 'h'))
	if got := m.activeEditor().Buf.Cursor; got != (buffer.Pos{Row: 0, Col: 0}) {
		t.Fatalf("backward cursor at %v", got)
	}
}

func TestActionObjectPrefixAndMatchBracket(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "a.txt")
	m.OpenOnStart(path)
	m.activeEditor().Buf.Reload("foo(one (two))\n")
	m.activeEditor().GoTo(buffer.Pos{Row: 0, Col: 10})
	m.Update(key(tea.KeyEsc))
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'-'}, Alt: true})
	m.Update(key(tea.KeyRunes, '('))
	if got := m.activeEditor().Buf.SelectedText(); got != "two" {
		t.Fatalf("inside object selected %q", got)
	}
	m.activeEditor().GoTo(buffer.Pos{Row: 0, Col: 8})
	m.Update(key(tea.KeyRunes, '%'))
	if got := m.activeEditor().Buf.Cursor; got != (buffer.Pos{Row: 0, Col: 12}) {
		t.Fatalf("match bracket cursor at %v", got)
	}
}

func TestJumpCharPrefix(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'f'))
	m.Update(key(tea.KeyRunes, 'o'))
	if got := m.activeEditor().Buf.Cursor; got != (buffer.Pos{Row: 0, Col: 4}) {
		t.Fatalf("cursor at %v", got)
	}
}

func TestNewBufferOpensScratchTab(t *testing.T) {
	m, _, _ := setup(t)
	before := len(m.tabs.Editors)
	m.Update(key(tea.KeyCtrlN))
	if len(m.tabs.Editors) != before+1 {
		t.Fatalf("tabs %d -> %d", before, len(m.tabs.Editors))
	}
	if got := m.activeEditor().Buf.String(); got != "" {
		t.Fatalf("scratch buffer is %q", got)
	}
}

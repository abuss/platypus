package app

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
)

func TestQuitGuardWorksInEditMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyRunes, '!'))
	if _, cmd := m.Update(key(tea.KeyCtrlQ)); cmd != nil {
		t.Fatal("dirty quit must confirm")
	}
}

func TestAltMoveLineUpAndDown(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.Buf.Reload("one\ntwo\nthree\n")
	e.GoTo(buffer.Pos{Row: 1, Col: 1})
	m.Update(tea.KeyMsg{Type: tea.KeyUp, Alt: true})
	if got := e.Buf.String(); got != "two\none\nthree\n" {
		t.Fatalf("move up got %q", got)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown, Alt: true})
	if got := e.Buf.String(); got != "one\ntwo\nthree\n" {
		t.Fatalf("move down got %q", got)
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

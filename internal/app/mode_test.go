package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
)

func TestEscEntersAndLeavesActionMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	if m.Mode != ModeEdit {
		t.Fatalf("default mode %v", m.Mode)
	}
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeAction {
		t.Fatalf("Esc should enter action mode, got %v", m.Mode)
	}
	before := m.activeEditor().Buf.String()
	m.Update(key(tea.KeyRunes, 'x'))
	if m.activeEditor().Buf.String() != before {
		t.Fatalf("action mode should not insert x")
	}
	e := m.activeEditor()
	_, _, ok := e.Buf.Selection()
	if !ok {
		t.Fatalf("x should create a selection in action mode")
	}
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeAction {
		t.Fatalf("Esc with selection should stay in action mode")
	}
	_, _, ok = e.Buf.Selection()
	if ok {
		t.Fatalf("Esc should clear selection")
	}
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeEdit {
		t.Fatalf("Esc should return to edit mode")
	}
	m.Update(key(tea.KeyRunes, 'x'))
	if !strings.Contains(m.activeEditor().Buf.String(), "x") {
		t.Fatalf("edit mode did not insert: %q", m.activeEditor().Buf.String())
	}
}

func TestEscClearsSelectionBeforeLeavingActionMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.Buf.Select(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 0, Col: 5})
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeAction {
		t.Fatal("Esc should enter action mode")
	}
	m.Update(key(tea.KeyEsc))
	if _, _, ok := e.Buf.Selection(); ok {
		t.Fatal("first Esc in Action must clear selection")
	}
	if m.Mode != ModeAction {
		t.Fatal("clear selection must not leave Action")
	}
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeEdit {
		t.Fatal("second Esc must leave Action")
	}
}

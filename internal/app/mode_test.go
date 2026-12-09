package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeEdit {
		t.Fatalf("Esc should return to edit mode")
	}
	m.Update(key(tea.KeyRunes, 'x'))
	if !strings.Contains(m.activeEditor().Buf.String(), "x") {
		t.Fatalf("edit mode did not insert: %q", m.activeEditor().Buf.String())
	}
}

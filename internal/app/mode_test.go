package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModeGate(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	text := func() string { return m.activeEditor().Buf.String() }
	if m.Mode != ModeEdit {
		t.Fatalf("default mode %v", m.Mode)
	}
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeAction {
		t.Fatalf("Esc should enter action mode, got %v", m.Mode)
	}
	before := text()
	m.Update(key(tea.KeyRunes, 'x'))
	if text() != before {
		t.Fatalf("action mode inserted %q", text())
	}
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeEdit {
		t.Fatalf("Esc should return to edit mode")
	}
	m.Update(key(tea.KeyRunes, 'x'))
	if !strings.Contains(text(), "x") {
		t.Fatalf("edit mode did not insert: %q", text())
	}
}

func TestEscClosesOverlayWithoutTogglingMode(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlP))
	if m.palette == nil {
		t.Fatal("palette did not open")
	}
	m.Update(key(tea.KeyEsc))
	if m.palette != nil {
		t.Fatal("Esc should close the palette")
	}
	if m.Mode != ModeAction {
		t.Fatalf("overlay Esc changed mode to %v", m.Mode)
	}
}

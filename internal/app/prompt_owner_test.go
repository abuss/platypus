package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/buffer"
	"platypus/internal/editor"
)

func TestPromptOwnsBottomEchoLine(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, ':'))
	if !m.promptVisible() {
		t.Fatal("colon prompt did not open")
	}
	lines := screenLines(m)
	if got := ansi.Strip(lines[len(lines)-1]); !strings.Contains(got, ":") {
		t.Fatalf("echo line %q", got)
	}
}

func TestPromptOwnsKeyboardOverTerminalAndPalette(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, ':'))
	m.terminalVisible = true
	if got := m.keyOwner(key(tea.KeyRunes, 'x')); got != OwnerPrompt {
		t.Fatalf("prompt should own keys over terminal, got %v", got)
	}
}

func TestTransientStatusAppearsInEchoLine(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.status = "file saved"
	lines := screenLines(m)
	echo := ansi.Strip(lines[len(lines)-1])
	if !strings.Contains(echo, "file saved") {
		t.Fatalf("echo line should show transient status, got %q", echo)
	}
}

func TestDiagnosticUnderCursorAppearsInEchoLine(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	e := m.activeEditor()
	e.Diags = []editor.Diag{{Row: 0, Start: 0, End: 5, Severity: editor.SevError, Message: "undefined: foo"}}
	e.GoTo(buffer.Pos{Row: 0, Col: 0})
	lines := screenLines(m)
	echo := ansi.Strip(lines[len(lines)-1])
	if !strings.Contains(echo, "undefined: foo") {
		t.Fatalf("echo line should show diagnostic under cursor, got %q", echo)
	}
}

func TestTransientStatusTakesPrecedenceOverDiagnostic(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	e := m.activeEditor()
	e.Diags = []editor.Diag{{Row: 0, Start: 0, End: 5, Severity: editor.SevError, Message: "undefined: foo"}}
	e.GoTo(buffer.Pos{Row: 0, Col: 0})
	m.status = "saved"
	lines := screenLines(m)
	echo := ansi.Strip(lines[len(lines)-1])
	if !strings.Contains(echo, "saved") {
		t.Fatalf("transient status should win over diagnostic, got %q", echo)
	}
}

func TestEchoLineMouseDoesNotTriggerStatusBarActions(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	// Click the last row (echo line) — should not route to statusBar actions.
	before := m.activeEditor().Buf.Cursor
	m.Update(mouseAt(40, m.h-1, tea.MouseActionPress, tea.MouseButtonLeft))
	if m.activeEditor().Buf.Cursor != before {
		t.Fatal("echo line click should be a no-op")
	}
}

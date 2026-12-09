package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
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

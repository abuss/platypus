package terminal

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func TestEncodeKeyCtrlAndAlt(t *testing.T) {
	if got := EncodeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}, Alt: false}, false); string(got) != "c" {
		t.Fatalf("plain rune %q", got)
	}
	if got := EncodeKey(key(tea.KeyCtrlC), false); string(got) != "\x03" {
		t.Fatalf("ctrl-c %q", got)
	}
	if got := EncodeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}, Alt: true}, false); string(got) != "\x1bx" {
		t.Fatalf("alt rune %q", got)
	}
}

func TestEncodeKeyUsesApplicationKeypad(t *testing.T) {
	if got := EncodeKey(key(tea.KeyUp), false); string(got) != "\x1b[A" {
		t.Fatalf("normal arrow %q", got)
	}
	if got := EncodeKey(key(tea.KeyUp), true); string(got) != "\x1bOA" {
		t.Fatalf("keypad arrow %q", got)
	}
}

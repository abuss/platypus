package terminal

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func TestEncodeKeyUsesApplicationKeypad(t *testing.T) {
	if got := EncodeKey(key(tea.KeyUp), false); string(got) != "\x1b[A" {
		t.Fatalf("normal arrow %q", got)
	}
	if got := EncodeKey(key(tea.KeyUp), true); string(got) != "\x1bOA" {
		t.Fatalf("keypad arrow %q", got)
	}
}

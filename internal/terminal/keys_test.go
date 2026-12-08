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

func TestEncodeKeyShiftAndAltArrows(t *testing.T) {
	if got := EncodeKey(key(tea.KeyShiftUp), false); string(got) != "\x1b[1;2A" {
		t.Fatalf("shift-up %q", got)
	}
	if got := EncodeKey(key(tea.KeyCtrlUp), false); string(got) != "\x1b[1;5A" {
		t.Fatalf("ctrl-up %q", got)
	}
	if got := EncodeKey(key(tea.KeyCtrlShiftUp), false); string(got) != "\x1b[1;6A" {
		t.Fatalf("ctrl-shift-up %q", got)
	}
	if got := EncodeKey(key(tea.KeyUp), true); string(got) != "\x1bOA" {
		t.Fatalf("application-up %q", got)
	}
}

func TestEncodeKeyFunctionAndNavigationKeys(t *testing.T) {
	if got := EncodeKey(key(tea.KeyF5), false); string(got) != "\x1b[15~" {
		t.Fatalf("f5 %q", got)
	}
	if got := EncodeKey(key(tea.KeyCtrlPgUp), false); string(got) != "\x1b[5;5~" {
		t.Fatalf("ctrl-page-up %q", got)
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

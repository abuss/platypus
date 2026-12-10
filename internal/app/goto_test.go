package app

import "testing"

import tea "github.com/charmbracelet/bubbletea"

// TestActionModeGPrefixOpensLazygit covers REFERENCE's action-mode goto:
// "g then d / o / g" — g g opens the lazygit overlay.
func TestActionModeGPrefixOpensLazygit(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'g'))
	if m.pending != "g" {
		t.Fatalf("pending after g = %q, want \"g\"", m.pending)
	}
	m.Update(key(tea.KeyRunes, 'g'))
	// Either the overlay opened, or lazygit is not on PATH and status is set.
	if !m.lazygitVisible && m.status == "" {
		t.Fatal("g g in action mode neither opened lazygit nor set a status error")
	}
	m.closeLazygit()
}

// TestActionModeGPrefixStillGoesToDefinition checks the other goto keys kept
// working when the prefix was consolidated.
func TestActionModeGPrefixStillGoesToDefinition(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'g'))
	m.Update(key(tea.KeyRunes, 'd'))
	if m.status != "no language server for this file" {
		t.Fatalf("g d status = %q", m.status)
	}
	if m.pending != "" {
		t.Errorf("pending after g d = %q, want it cleared", m.pending)
	}
}

func TestActionModeGPrefixCancelsOnOtherKeys(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'g'))
	m.Update(key(tea.KeyRunes, 'x'))
	if m.pending != "" {
		t.Errorf("pending after g x = %q, want it cleared", m.pending)
	}
	if m.lazygitVisible {
		t.Error("g x should not open lazygit")
	}
}

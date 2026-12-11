package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestCtrlGPrefixOpensLazygit verifies that Ctrl-G followed by g opens the
// lazygit overlay (or sets a status error when lazygit is not on PATH).
func TestCtrlGPrefixOpensLazygit(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc)) // enter action mode
	m.Update(key(tea.KeyCtrlG))
	if m.pending != "ctrl+g" {
		t.Fatalf("Ctrl-G should set pending to ctrl+g, got %q", m.pending)
	}
	m.Update(key(tea.KeyRunes, 'g'))
	// Either the overlay opened, or lazygit is not on PATH and status is set.
	if !m.lazygitVisible && m.status == "" {
		t.Fatal("Ctrl-G g: lazygit not visible and no status error set")
	}
}

// TestPaletteOpensLazygit covers REFERENCE's palette table, which lists the
// lazygit command: Ctrl-T (commands mode), type lazygit, Enter opens the overlay.
func TestPaletteOpensLazygit(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyCtrlT))
	if m.palette == nil {
		t.Fatal("ctrl+t should open the palette")
	}
	for _, r := range "lazygit" {
		m.Update(key(tea.KeyRunes, r))
	}
	m.Update(key(tea.KeyEnter))
	if !m.lazygitVisible && m.status == "" {
		t.Fatal(`"lazygit" in the palette neither opened lazygit nor set a status error`)
	}
	m.closeLazygit()
}

// TestLazygitCoversWholeWindow pins the overlay to the entire screen: the
// pane must be sized to the full window, not the editor body.
func TestLazygitCoversWholeWindow(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	if err := m.openLazygit(); err != nil {
		t.Skip("lazygit not on PATH:", err)
	}
	defer m.closeLazygit()
	m.View()
	if m.lazygitCols != 120 || m.lazygitRows != 32 {
		t.Fatalf("lazygit sized %dx%d, want the whole 120x32 window", m.lazygitCols, m.lazygitRows)
	}
}

// TestHiddenLazygitRevealsWithoutRespawn verifies that pressing Ctrl-\ while
// the lazygit overlay is visible hides it without killing the process, and
// pressing Ctrl-G g re-reveals the same pane.
func TestHiddenLazygitRevealsWithoutRespawn(t *testing.T) {
	m, _, _ := setup(t)
	if err := m.openLazygit(); err != nil {
		t.Skip("lazygit not on PATH:", err)
	}
	first := m.lazygitPane
	if first == nil {
		t.Fatal("lazygit pane is nil after openLazygit")
	}
	defer m.closeLazygit()

	// Hide with Ctrl-\.
	m.Update(key(tea.KeyCtrlBackslash))
	if m.lazygitVisible {
		t.Fatal("Ctrl-\\ should have hidden the lazygit overlay")
	}
	if m.lazygitPane == nil {
		t.Fatal("Ctrl-\\ must not destroy the lazygit pane")
	}

	// Re-reveal with Ctrl-G g.
	m.Update(key(tea.KeyCtrlG))
	m.Update(key(tea.KeyRunes, 'g'))
	if !m.lazygitVisible {
		t.Fatal("Ctrl-G g should re-reveal the hidden lazygit overlay")
	}
	if m.lazygitPane != first {
		t.Fatal("Ctrl-G g should reuse the existing pane, not spawn a new one")
	}
}

// TestLazygitQAutoCloses verifies that when the lazygit process exits
// (simulated by Close + Pump), the overlay auto-closes.
func TestLazygitQAutoCloses(t *testing.T) {
	m, _, _ := setup(t)
	if err := m.openLazygit(); err != nil {
		t.Skip("lazygit not on PATH:", err)
	}
	defer m.closeLazygit()

	// Kill the process to simulate lazygit quitting.
	m.lazygitPane.Close()
	// Pump detects exit; Update should auto-close the overlay.
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	if m.lazygitVisible {
		t.Fatal("overlay should auto-close when lazygit exits")
	}
	if m.lazygitPane != nil {
		t.Fatal("lazygitPane should be nil after auto-close")
	}
}

// TestLazygitOwnsKeysWhileVisible verifies that all keys except the reserved
// trio (Ctrl-\, Ctrl-Q, Ctrl-O) are forwarded to the lazygit pane.
func TestLazygitOwnsKeysWhileVisible(t *testing.T) {
	m, _, _ := setup(t)
	if err := m.openLazygit(); err != nil {
		t.Skip("lazygit not on PATH:", err)
	}
	defer m.closeLazygit()

	// A regular key (Ctrl-B would toggle the sidebar if not intercepted).
	before := m.sidebarVisible
	m.Update(key(tea.KeyCtrlB))
	if m.sidebarVisible != before {
		t.Fatal("Ctrl-B should be forwarded to lazygit, not toggle the sidebar")
	}
}

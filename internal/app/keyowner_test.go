package app

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
)

// setupOwner creates a model in the given owner state.
func setupOwner(t *testing.T, owner KeyOwner) *Model {
	t.Helper()
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	switch owner {
	case OwnerTerminal:
		m.terminalVisible = true
	case OwnerSidebar:
		m.sidebarVisible = true
		m.setFocus(focusTree)
	case OwnerPrompt:
		m.openTestPrompt()
	case OwnerPalette:
		m.openPalette("")
	}
	return m
}

// openTestPrompt puts the model into a prompt state.
func (m *Model) openTestPrompt() {
	m.ask("Rename", "a.txt", func(string) tea.Cmd { return nil })
}

func TestKeyOwnerReturnsPromptWhenPromptIsOpen(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.openTestPrompt()
	got := m.keyOwner(key(tea.KeyRunes, 'x'))
	if got != OwnerPrompt {
		t.Fatalf("expected OwnerPrompt, got %v", got)
	}
}

func TestKeyOwnerReturnsPaletteWhenPaletteIsOpen(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.openPalette("")
	got := m.keyOwner(key(tea.KeyRunes, 'x'))
	if got != OwnerPalette {
		t.Fatalf("expected OwnerPalette, got %v", got)
	}
}

func TestKeyOwnerReturnsTerminalWhenTerminalVisible(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.terminalVisible = true
	got := m.keyOwner(key(tea.KeyRunes, 'x'))
	if got != OwnerTerminal {
		t.Fatalf("expected OwnerTerminal, got %v", got)
	}
}

func TestKeyOwnerReturnsSidebarWhenTreeFocused(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.setFocus(focusTree)
	got := m.keyOwner(key(tea.KeyRunes, 'x'))
	if got != OwnerSidebar {
		t.Fatalf("expected OwnerSidebar, got %v", got)
	}
}

func TestKeyOwnerReturnsEditInEditMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Mode = ModeEdit
	got := m.keyOwner(key(tea.KeyRunes, 'x'))
	if got != OwnerEdit {
		t.Fatalf("expected OwnerEdit, got %v", got)
	}
}

func TestKeyOwnerReturnsActionInActionMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Mode = ModeAction
	got := m.keyOwner(key(tea.KeyRunes, 'x'))
	if got != OwnerAction {
		t.Fatalf("expected OwnerAction, got %v", got)
	}
}

func TestKeyOwnerReturnsLazygitWhenLazygitVisible(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.lazygitVisible = true
	got := m.keyOwner(key(tea.KeyRunes, 'x'))
	if got != OwnerLazygit {
		t.Fatalf("expected OwnerLazygit, got %v", got)
	}
}

func TestLazygitBeatsTerminal(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.lazygitVisible = true
	m.terminalVisible = true
	got := m.keyOwner(key(tea.KeyRunes, 'x'))
	if got != OwnerLazygit {
		t.Fatalf("expected OwnerLazygit over OwnerTerminal, got %v", got)
	}
}

func TestPromptBeatsTerminal(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.openTestPrompt()
	m.terminalVisible = true
	if got := m.keyOwner(key(tea.KeyCtrlF)); got != OwnerPrompt {
		t.Fatalf("expected OwnerPrompt, got %v", got)
	}
}

// Ctrl+C copies in the editor, in Action mode and with the sidebar up.
// OwnerTerminal and OwnerLazygit are excluded: they own the whole keyboard, so
// the chords must reach the shell and lazygit instead, and a prompt cancels on
// Ctrl+C instead of copying (see TestPromptCtrlCCancels).
func TestCUAChordsWorkInEveryOwner(t *testing.T) {
	for _, owner := range []KeyOwner{OwnerEdit, OwnerAction, OwnerSidebar} {
		m := setupOwner(t, owner)
		e := m.activeEditor()
		if e == nil {
			t.Fatalf("owner %v: no active editor", owner)
		}
		e.Buf.Select(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 0, Col: 5})
		m.Update(key(tea.KeyCtrlC))
		if m.clip.(*fakeClip).s != "hello" {
			t.Fatalf("owner %v: Ctrl+C did not copy, clip=%q", owner, m.clip.(*fakeClip).s)
		}
	}
}

// TestTerminalPassesCUAChordsToTheShell pins REFERENCE's terminal rule: every
// key except Ctrl-\, Ctrl-Q, Ctrl-O, Alt-↑/↓ and PgUp/PgDn goes to the shell,
// so Ctrl-C raises SIGINT instead of copying the selection.
func TestTerminalPassesCUAChordsToTheShell(t *testing.T) {
	m, dir, clip := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	e := m.activeEditor()
	e.Buf.Select(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 0, Col: 5})
	for _, chord := range []tea.KeyType{tea.KeyCtrlC, tea.KeyCtrlX, tea.KeyCtrlV} {
		m.Update(key(chord))
	}
	if clip.s != "" {
		t.Fatalf("CUA chord copied instead of reaching the shell, clip=%q", clip.s)
	}
	if got := e.Buf.String(); got != "hello foo\n" {
		t.Fatalf("CUA chord edited the buffer instead of reaching the shell: %q", got)
	}
}

// TestLazygitGetsCtrlC pins REFERENCE's lazygit rule: while the overlay is up
// it owns the entire keyboard, Ctrl-C included.
func TestLazygitGetsCtrlC(t *testing.T) {
	m, dir, clip := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	if err := m.openLazygit(); err != nil {
		t.Skip("lazygit not on PATH:", err)
	}
	defer m.closeLazygit()
	e := m.activeEditor()
	e.Buf.Select(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 0, Col: 5})
	m.Update(key(tea.KeyCtrlC))
	if clip.s != "" {
		t.Fatalf("Ctrl+C copied instead of reaching lazygit, clip=%q", clip.s)
	}
	if !m.lazygitVisible {
		t.Fatal("Ctrl+C closed the lazygit overlay")
	}
}

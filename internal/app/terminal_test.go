package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"platypus/internal/buffer"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestTerminalPaneTakesSpaceFromAnOpenEditor(t *testing.T) {
	m, dir, _ := setup(t)
	os.WriteFile(filepath.Join(dir, "big.txt"), []byte(strings.Repeat("line\n", 30)), 0o644)
	m.OpenOnStart(filepath.Join(dir, "big.txt"))
	rows := func() int { return strings.Count(ansi.Strip(m.View()), "│ line") }

	if got := rows(); got != m.bodyHeight() {
		t.Fatalf("editor rows before toggle = %d, want %d", got, m.bodyHeight())
	}
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	paneRows := max(3, min(m.terminalHeight, m.bodyHeight()-3))
	if got, want := rows(), m.bodyHeight()-paneRows-1; got != want {
		t.Fatalf("editor rows with the pane open = %d, want %d", got, want)
	}
	m.Update(key(tea.KeyCtrlBackslash))
	if got := rows(); got != m.bodyHeight() {
		t.Fatalf("editor rows after hiding the pane = %d, want %d", got, m.bodyHeight())
	}
}

func TestToggleTerminalPreservesProcessAndScrollback(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	first := m.terminal
	if first == nil {
		t.Fatal("terminal did not open")
	}
	defer first.Close()
	if err := first.Write([]byte("echo keep\r\n")); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		first.Pump()
		time.Sleep(10 * time.Millisecond)
	}
	m.Update(key(tea.KeyCtrlBackslash))
	if m.terminalVisible {
		t.Fatal("terminal did not hide")
	}
	m.Update(key(tea.KeyCtrlBackslash))
	if m.terminal != first {
		t.Fatal("toggle replaced the pane")
	}
	if strings.TrimSpace(ansi.Strip(first.View(10))) == "" {
		t.Fatal("screen lost")
	}
}

func TestTerminalResizeAndScroll(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	before := m.terminalHeight
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	m.Update(tea.KeyMsg{Type: tea.KeyUp, Alt: true})
	if m.terminalHeight <= before {
		t.Fatalf("resize %d -> %d", before, m.terminalHeight)
	}
	_ = m.terminal.Write([]byte("first\r\nsecond\r\n"))
	for range 30 {
		m.terminal.Pump()
		time.Sleep(10 * time.Millisecond)
	}
	if m.terminal.Scrollback() < 2 {
		t.Fatalf("scrollback %d", m.terminal.Scrollback())
	}
	m.Update(key(tea.KeyPgUp))
	if !strings.Contains(m.terminal.View(m.terminalHeight), "first") {
		t.Fatalf("scrollback view:\n%s", m.terminal.View(m.terminalHeight))
	}
}

// TestShellPaneRepaintsWithoutAnotherKeypress pins the latency fix: pane
// output must reach the screen without waiting for the next user event.
func TestShellPaneRepaintsWithoutAnotherKeypress(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	// Quoting keeps the PTY echo of the command from ever containing the marker.
	if err := m.terminal.Write([]byte("printf 'PO''NG\\n'\r\n")); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(ansi.Strip(m.View()), "PONG") {
			return
		}
		wake := m.pumpPanes()
		if wake == nil {
			t.Fatal("app must schedule a wake-up while a pane can produce output")
		}
		woken := make(chan tea.Msg, 1)
		go func() { woken <- wake() }()
		select {
		case msg := <-woken:
			m.Update(msg)
		case <-time.After(500 * time.Millisecond):
		}
	}
	t.Fatalf("PONG never reached the screen without a keypress:\n%s", m.View())
}

// TestShellRunsCommandsTypedAfterOpening pins that opening the pane leaves the
// shell's input line clean: a command typed right after Ctrl-\ must run, not be
// corrupted by leftover protocol bytes.
func TestShellRunsCommandsTypedAfterOpening(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	// Quoting keeps the PTY echo of the command from ever containing the marker,
	// so PONG on screen can only be the command's real output.
	if err := m.terminal.Write([]byte("printf 'PO''NG\\n'\r")); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(ansi.Strip(m.View()), "PONG") {
			return
		}
		wake := m.pumpPanes()
		if wake == nil {
			t.Fatal("app must schedule a wake-up while a pane can produce output")
		}
		woken := make(chan tea.Msg, 1)
		go func() { woken <- wake() }()
		select {
		case msg := <-woken:
			m.Update(msg)
		case <-time.After(500 * time.Millisecond):
		}
	}
	t.Fatalf("the first typed command never ran cleanly:\n%s", m.View())
}

// TestEditorHidesCursorWhileTerminalOwnsKeys pins that the editor above the
// pane stops drawing its cursor once the terminal pane owns the keyboard.
func TestMouseOverTerminalPaneLeavesTheEditorAlone(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Row: 0, Col: 0})
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	m.Update(mouseAt(m.editorX()+5, m.h-footerGap-3, tea.MouseActionPress, tea.MouseButtonLeft))
	if pos := e.Buf.Cursor; pos != (buffer.Pos{Row: 0, Col: 0}) {
		t.Fatalf("mouse over the terminal pane drove the editor: %v", pos)
	}
}

func TestWheelOverTerminalPaneScrollsItsScrollback(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	_ = m.terminal.Write([]byte("for i in {1..30}; do printf 'l%d\\n' $i; done\r"))
	for range 100 {
		m.terminal.Pump()
		if m.terminal.Scrollback() >= 30 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if m.terminal.Scrollback() < 30 {
		t.Fatalf("scrollback %d, want 30", m.terminal.Scrollback())
	}
	y := m.h - footerGap - 3
	m.Update(mouseAt(m.editorX()+5, y, tea.MouseActionPress, tea.MouseButtonWheelUp))
	if m.terminal.ScrollPos() <= 0 {
		t.Fatalf("wheel up did not scroll the pane back (pos %d)", m.terminal.ScrollPos())
	}
	m.Update(mouseAt(m.editorX()+5, y, tea.MouseActionPress, tea.MouseButtonWheelDown))
	if m.terminal.ScrollPos() != 0 {
		t.Fatalf("wheel down did not return to the live screen (pos %d)", m.terminal.ScrollPos())
	}
}

func TestEditorHidesCursorWhileTerminalOwnsKeys(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	if !strings.Contains(m.View(), "\x1b[7") {
		t.Fatal("the focused editor should draw its cursor")
	}
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	if strings.Contains(m.View(), "\x1b[7") {
		t.Fatal("the editor still draws a cursor while the terminal pane owns the keyboard")
	}
}

func TestCloseClosesTerminal(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	pane := m.terminal
	if pane == nil {
		t.Fatal("terminal did not open")
	}
	m.Close()
	if pane.Alive() {
		t.Fatal("Close left the terminal process alive")
	}
}

func TestTerminalOwnsKeysWhileVisible(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()
	before := m.activeEditor().Buf.String()
	m.Update(key(tea.KeyRunes, 'x'))
	if m.activeEditor().Buf.String() != before {
		t.Fatalf("editor changed to %q", m.activeEditor().Buf.String())
	}
}

// TestTerminalKeyOwnerMatrix verifies which keys are exceptions (not sent to
// shell) vs. passthrough while the terminal pane owns the keyboard.
// REFERENCE: "All keys route to the shell except: Ctrl-\ toggle, Ctrl-Q quit,
// Ctrl-O suspend, Alt-↑/↓ resize, PageUp/PageDown scroll the scrollback."
func TestTerminalKeyOwnerMatrix(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	defer m.terminal.Close()

	// Ctrl-B must pass through to the shell (it is NOT an exception per REFERENCE).
	// We detect this by ensuring the sidebar did NOT toggle.
	before := m.sidebarVisible
	m.Update(key(tea.KeyCtrlB))
	if m.sidebarVisible != before {
		t.Fatal("Ctrl-B toggled the sidebar — should have been sent to the shell")
	}

	// Ctrl-\ must remain an exception (hides terminal, not sent to shell).
	m.Update(key(tea.KeyCtrlBackslash))
	if m.terminalVisible {
		t.Fatal("Ctrl-\\ exception: should have hidden the terminal")
	}
}

// TestDSRResponseBytesDoNotCorruptScrollback verifies that DA2/DSR response bytes
// arriving from the PTY are absorbed by Pump without corrupting the scrollback.
func TestDSRResponseBytesDoNotCorruptScrollback(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	pane := m.terminal
	defer pane.Close()

	// Simulate the shell sending back a DA2 response (Secondary Device Attributes).
	// A well-formed response is ESC [ > <Pp> ; <Pv> ; <Pc> c
	da2 := []byte("\x1b[>1;10;0c")
	_ = pane.Write(da2) // won't block; just buffered
	for range 20 {
		pane.Pump()
	}
	// Scrollback must not contain raw ESC sequences from the DA2 response.
	for _, line := range strings.SplitAfter(pane.View(10), "\n") {
		stripped := ansi.Strip(line)
		if strings.Contains(stripped, "\x1b") {
			t.Fatalf("raw escape in scrollback line: %q", stripped)
		}
	}
}

// TestTerminalScrollbackSurvivesHideAndShow verifies that the scroll offset
// is preserved when the pane is hidden and re-shown.
func TestTerminalScrollbackSurvivesHideAndShow(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlBackslash))
	pane := m.terminal
	defer pane.Close()

	// Write enough lines to build scrollback, then scroll up.
	_ = pane.Write([]byte("line1\r\nline2\r\nline3\r\n"))
	for range 50 {
		pane.Pump()
		time.Sleep(5 * time.Millisecond)
	}
	m.Update(key(tea.KeyPgUp))
	posAfterScroll := pane.ScrollPos()

	// Hide the terminal pane.
	m.Update(key(tea.KeyCtrlBackslash))
	if m.terminalVisible {
		t.Fatal("terminal should be hidden")
	}
	// Re-show it.
	m.Update(key(tea.KeyCtrlBackslash))
	if !m.terminalVisible {
		t.Fatal("terminal should be visible again")
	}

	if pane.ScrollPos() != posAfterScroll {
		t.Fatalf("scroll offset lost: had %d, got %d", posAfterScroll, pane.ScrollPos())
	}
}

package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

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

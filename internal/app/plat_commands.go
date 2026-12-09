package app

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/terminal"
)

func init() {
	commands["moveLineUp"] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil {
			e.Buf.MoveLines(-1)
		}
		return nil
	}
	commands["moveLineDown"] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil {
			e.Buf.MoveLines(1)
		}
		return nil
	}
	commands["suspend"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.suspend() }
	commands["newBuffer"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		e := editor.New("", "", m.cfg.ResolvedSettings(), m.cfg.Keymap.Editor)
		m.addTab(e, false)
		m.resize()
		m.setFocus(focusEditor)
		return nil
	}
	commands["toggleTerminal"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		if m.terminal == nil {
			shell := os.Getenv("SHELL")
			if shell == "" {
				shell = "/bin/sh"
			}
			p, err := terminal.New(shell, m.tree.Root, max(80, m.w), max(10, m.terminalHeight))
			if err != nil {
				m.status = err.Error()
				return nil
			}
			m.terminal = p
		}
		m.terminalVisible = !m.terminalVisible
		m.terminalCols, m.terminalRows = 0, 0
		return nil
	}
	resize := func(delta int) command {
		return func(m *Model, _ *editor.Model, _ string) tea.Cmd {
			m.terminalHeight = max(3, min(m.terminalHeight+delta, max(3, m.bodyHeight()-2)))
			m.terminalCols, m.terminalRows = 0, 0
			return nil
		}
	}
	commands["resizeTerminalUp"] = resize(1)
	commands["resizeTerminalDown"] = resize(-1)
	commands["terminalScrollUp"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		if m.terminal != nil {
			m.terminal.Scroll(max(1, m.terminalHeight))
		}
		return nil
	}
	commands["terminalScrollDown"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		if m.terminal != nil {
			m.terminal.Scroll(-max(1, m.terminalHeight))
		}
		return nil
	}
}

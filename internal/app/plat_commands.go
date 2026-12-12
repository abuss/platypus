package app

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/terminal"
)

// Action-mode commands for editing. Terminal, suspend, LSP navigation and
// global-search commands are registered by their own features.
func init() {
	withBuffer := func(f func(*editor.Model)) command {
		return func(_ *Model, e *editor.Model, _ string) tea.Cmd {
			if e != nil {
				f(e)
			}
			return nil
		}
	}
	commands["nextWord"] = withBuffer(func(e *editor.Model) {
		e.GoTo(e.Buf.NextWord(e.Buf.Cursor, false))
	})
	commands["prevWord"] = withBuffer(func(e *editor.Model) {
		e.GoTo(e.Buf.NextWord(e.Buf.Cursor, true))
	})
	commands["moveLineUp"] = withBuffer(func(e *editor.Model) { e.Buf.MoveLines(-1) })
	commands["moveLineDown"] = withBuffer(func(e *editor.Model) { e.Buf.MoveLines(1) })
	commands["selectWord"] = withBuffer(func(e *editor.Model) {
		a, z, ok := e.Buf.SelectWordAt(e.Buf.Cursor)
		if ok {
			e.Buf.Select(a, z)
		}
	})
	commands["selectLine"] = withBuffer(func(e *editor.Model) {
		a, z := e.Buf.SelectLineAt(e.Buf.Cursor)
		e.Buf.Select(a, z)
	})
	commands["expandSelection"] = withBuffer(func(e *editor.Model) {
		a, z := e.Buf.ExpandSelection(e.Buf.Cursor, e.Buf.Cursor)
		e.Buf.Select(a, z)
	})
	commands["deleteSelection"] = withBuffer(func(e *editor.Model) { e.Buf.DeleteSelection() })
	commands["change"] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil && e.Buf.StartChangeSelection() {
			m.Mode = ModeEdit
		}
		return nil
	}
	commands["yank"] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil && m.clip != nil {
			_ = m.clip.WriteAll(e.Buf.SelectedText())
		}
		return nil
	}
	commands["beginSelectChar"] = func(_ *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil {
			e.Buf.Select(e.Buf.Cursor, e.Buf.Next(e.Buf.Cursor))
		}
		return nil
	}
	commands["pasteAfter"] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil {
			m.paste(e)
			e.Buf.MoveTo(e.Buf.Next(e.Buf.Cursor), false)
		}
		return nil
	}
	commands["pasteBefore"] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil {
			m.paste(e)
		}
		return nil
	}
	commands["findNext"] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil && m.lastFind != "" {
			e.FindNext(m.lastFind, false)
		}
		return nil
	}
	commands["findPrev"] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e != nil && m.lastFind != "" {
			e.FindNext(m.lastFind, true)
		}
		return nil
	}
	commands["jumpForward"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		m.pending = "f"
		return nil
	}
	commands["jumpBackward"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		m.pending = "F"
		return nil
	}
	commands["objectPrefix"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		m.pending = "object"
		return nil
	}
	commands["matchBracket"] = withBuffer(func(e *editor.Model) {
		if at, ok := e.Buf.MatchBracket(e.Buf.Cursor); ok {
			e.GoTo(at)
		}
	})
	commands["suspend"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.suspend() }
	commands["ctrlGPrefix"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		m.pending = "ctrl+g"
		return nil
	}
	commands["gotoPrefix"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		m.pending = "g"
		return nil
	}
	commands["newBuffer"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		e := editor.New("", "", m.cfg.Settings, m.cfg.Keymap.Editor)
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
		m.resize()
		return nil
	}
	resize := func(delta int) command {
		return func(m *Model, _ *editor.Model, _ string) tea.Cmd {
			m.terminalHeight = max(3, min(m.terminalHeight+delta, max(3, m.bodyHeight()-2)))
			m.terminalCols, m.terminalRows = 0, 0
			m.resize()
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

// gotoKeys is the second key of the goto prefix, shared by "g" in action mode
// and Ctrl-G from any mode.
var gotoKeys = map[string]string{"d": "goToDefinition", "o": "jump_back", "g": "lazygit"}

func (m *Model) gotoKey(msg tea.KeyMsg, e *editor.Model) tea.Cmd {
	if name, ok := gotoKeys[msg.String()]; ok {
		if cmd, ok := commands[name]; ok {
			return cmd(m, e, "")
		}
	}
	return nil
}

// pendingAction handles a two-key prefix in action mode. It reports whether
// the key was consumed and the resulting command, if any.
func (m *Model) pendingAction(msg tea.KeyMsg, e *editor.Model) (bool, tea.Cmd) {
	prefix := m.pending
	m.pending = ""
	if prefix == "g" {
		return true, m.gotoKey(msg, e)
	}
	if prefix == "" || e == nil {
		return prefix != "", nil
	}
	switch prefix {
	case "f", "F":
		if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 {
			backward := prefix == "F"
			if at, ok := e.Buf.JumpToChar(e.Buf.Cursor, msg.Runes[0], backward); ok {
				e.GoTo(at)
			}
		}
		return true, nil
	case "object":
		if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 {
			if a, z, ok := e.Buf.InsideObject(e.Buf.Cursor, msg.Runes[0]); ok {
				e.Buf.Select(a, z)
			}
		}
		return true, nil
	}
	return true, nil
}

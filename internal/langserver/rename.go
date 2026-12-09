package langserver

import (
	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
	"platypus/internal/editor"
)

type RenameMsg struct {
	edits map[string][]buffer.Edit
	err   error
}

type WorkspaceEdit struct {
	Edits map[string][]buffer.Edit
}

func (s *Session) Rename(e *editor.Model, name string) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return func() tea.Msg { return RenameMsg{err: errNoServer} }
	}
	path, pos := e.Path, lspPos(e, e.Buf.Cursor)
	return func() tea.Msg {
		edits, err := c.Rename(path, pos, name)
		return RenameMsg{edits, err}
	}
}

func gotRename(msg RenameMsg) Effect {
	switch {
	case msg.err != nil:
		return Effect{Status: "rename failed " + errText(msg.err)}
	case len(msg.edits) == 0:
		return Effect{Status: "nothing to rename"}
	}
	return Effect{WorkspaceEdit: &WorkspaceEdit{msg.edits}}
}

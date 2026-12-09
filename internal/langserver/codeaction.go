package langserver

import (
	"encoding/json"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/lsp"
)

type CodeActionsMsg struct {
	path    string
	actions []lsp.CodeAction
	err     error
}

type Actions struct {
	Path  string
	Items []lsp.CodeAction
}

func (s *Session) CodeActions(e *editor.Model) (tea.Cmd, Effect) {
	c := s.client(e)
	if c == nil {
		return nil, Effect{Status: noServerStatus}
	}
	path, pos := e.Path, lspPos(e, e.Buf.Cursor)
	context, _ := json.Marshal(s.diags[path])
	return func() tea.Msg {
		actions, err := c.CodeActions(path, pos, context)
		return CodeActionsMsg{path, actions, err}
	}, Effect{}
}

type ActionResolveMsg struct {
	edits map[string][]buffer.Edit
	err   error
}

// ResolveAction asks the server for the edit of an action it sent unresolved.
func (s *Session) ResolveAction(e *editor.Model, action lsp.CodeAction) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	return func() tea.Msg {
		resolved, err := c.ResolveAction(action)
		return ActionResolveMsg{resolved.Edits(), err}
	}
}

func gotActionResolve(msg ActionResolveMsg) Effect {
	switch {
	case msg.err != nil:
		return Effect{Status: "code action failed " + errText(msg.err)}
	case len(msg.edits) == 0:
		return Effect{Status: "code action had no edits"}
	}
	return Effect{WorkspaceEdit: &WorkspaceEdit{msg.edits}}
}

func gotCodeActions(msg CodeActionsMsg) Effect {
	if msg.err != nil || len(msg.actions) == 0 {
		return Effect{Status: "no code actions " + errText(msg.err)}
	}
	return Effect{Actions: &Actions{msg.path, msg.actions}}
}

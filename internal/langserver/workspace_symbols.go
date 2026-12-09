package langserver

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/lsp"
)

type WorkspaceSymbolsMsg struct {
	query   string
	symbols []lsp.Symbol
	err     error
}

type WorkspaceSymbols struct {
	Query string
	Items []lsp.Symbol
}

var errNoServer = errors.New(noServerStatus)

func (s *Session) WorkspaceSymbols(e *editor.Model, query string) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	return func() tea.Msg {
		symbols, err := c.WorkspaceSymbols(query)
		return WorkspaceSymbolsMsg{query, symbols, err}
	}
}

func gotWorkspaceSymbols(msg WorkspaceSymbolsMsg) Effect {
	if msg.err != nil {
		return Effect{}
	}
	return Effect{Workspace: &WorkspaceSymbols{msg.query, msg.symbols}}
}

package langserver

import (
	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/lsp"
)

type SymbolsMsg struct {
	path    string
	symbols []lsp.Symbol
}

type Symbols struct {
	Path  string
	Items []lsp.Symbol
}

func (s *Session) Symbols(e *editor.Model) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	path := e.Path
	return func() tea.Msg {
		found, _ := c.Symbols(path)
		return SymbolsMsg{path, found}
	}
}

// shortcut: scopes refresh only when the server publishes diagnostics; poll on edits if a server stays quiet.
func applyScopes(editors []*editor.Model, msg SymbolsMsg) {
	for _, e := range editors {
		if e.Path != msg.path {
			continue
		}
		e.Scopes = e.Scopes[:0]
		for _, s := range msg.symbols {
			e.Scopes = append(e.Scopes, editor.Scope{Name: s.Name, Kind: s.Kind, FirstRow: s.Span.Start.Line, LastRow: s.Span.End.Line})
		}
	}
}

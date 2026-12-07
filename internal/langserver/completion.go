package langserver

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/lsp"
)

type CompletionMsg struct {
	path  string
	items []lsp.CompletionItem
}

type ResolvedMsg struct {
	path string
	item lsp.CompletionItem
}

type Resolved struct {
	Path string
	Item lsp.CompletionItem
}

type Completions struct {
	Path  string
	Items []lsp.CompletionItem
}

func (s *Session) Complete(e *editor.Model) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	path, pos := e.Path, lspPos(e, e.Buf.Cursor)
	return func() tea.Msg {
		items, _ := c.Completion(path, pos)
		return CompletionMsg{path, items}
	}
}

func (s *Session) Resolve(e *editor.Model, item lsp.CompletionItem) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	path := e.Path
	return func() tea.Msg {
		resolved, _ := c.ResolveCompletion(item)
		return ResolvedMsg{path, resolved}
	}
}

// Describe is an item's signature in a code block, then its documentation,
// wrapped to fit a box of the given width.
func (s *Session) Describe(item lsp.CompletionItem, width int) string {
	width = min(width, popupW)
	if item.Detail == "" && item.Documentation == "" {
		return ""
	}
	key := fmt.Sprint(width, "\x00", item.Detail, "\x00", item.Documentation)
	if key != s.described.key {
		var md strings.Builder
		if item.Detail != "" {
			fmt.Fprintf(&md, "```\n%s\n```\n\n", item.Detail)
		}
		md.WriteString(item.Documentation)
		s.described.key, s.described.text = key, strings.Join(fitPopupTo(strings.Split(s.markdownAt(md.String(), width), "\n"), width), "\n")
	}
	return s.described.text
}

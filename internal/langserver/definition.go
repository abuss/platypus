package langserver

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/lsp"
)

const noServerStatus = "no language server for this file"

type DefinitionMsg struct {
	locs []lsp.Location
	err  error
}

func (s *Session) Definition(e *editor.Model, p buffer.Pos) (tea.Cmd, Effect) {
	c := s.client(e)
	if c == nil {
		return nil, Effect{Status: noServerStatus}
	}
	path, pos := e.Path, lspPos(e, p)
	return func() tea.Msg {
		locs, err := c.Definition(path, pos)
		return DefinitionMsg{locs, err}
	}, Effect{}
}

func gotDefinition(msg DefinitionMsg) Effect {
	if msg.err != nil || len(msg.locs) == 0 {
		return Effect{Status: fmt.Sprint("no definition found ", errText(msg.err))}
	}
	return Effect{Jump: &msg.locs[0]}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return "(" + err.Error() + ")"
}

func JumpTarget(e *editor.Model, loc lsp.Location) buffer.Pos {
	row := loc.Range.Start.Line
	return buffer.Pos{Row: row, Col: e.Buf.RuneCol(row, loc.Range.Start.Character)}
}

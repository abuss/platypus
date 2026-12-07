package langserver

import (
	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/lsp"
)

type FormattedMsg struct {
	editor  *editor.Model
	version int
	edits   []lsp.TextEdit
	save    bool
	err     error
}

func (s *Session) FormatForSave(e *editor.Model, tabSize int) tea.Cmd {
	c := s.client(e)
	if c == nil || !c.CanFormat() {
		return nil
	}
	s.Sync([]*editor.Model{e})
	path, version, opts := e.Path, e.Buf.Version, formatOptions(e, tabSize)
	return func() tea.Msg {
		edits, err := c.Format(path, opts)
		return FormattedMsg{e, version, edits, true, err}
	}
}

func (s *Session) FormatTyped(e *editor.Model, typed string, tabSize int) tea.Cmd {
	c := s.client(e)
	if c == nil || !c.FormatsOnType(typed) {
		return nil
	}
	s.Sync([]*editor.Model{e})
	path, version, pos, opts := e.Path, e.Buf.Version, lspPos(e, e.Buf.Cursor), formatOptions(e, tabSize)
	return func() tea.Msg {
		edits, err := c.FormatTyped(path, pos, typed, opts)
		return FormattedMsg{e, version, edits, false, err}
	}
}

func formatOptions(e *editor.Model, tabSize int) lsp.FormatOptions {
	for _, line := range e.Buf.Lines {
		if len(line) > 0 && line[0] == '\t' {
			return lsp.FormatOptions{TabSize: tabSize}
		}
	}
	return lsp.FormatOptions{TabSize: tabSize, InsertSpaces: true}
}

func formatted(msg FormattedMsg) Effect {
	e := msg.editor
	if msg.err == nil && e.Buf.Version == msg.version {
		edits := make([]buffer.Edit, len(msg.edits))
		for i, edit := range msg.edits {
			edits[i] = buffer.Edit{From: bufferPos(e, edit.Range.Start), To: bufferPos(e, edit.Range.End), Text: edit.NewText}
		}
		e.Buf.ApplyEdits(edits)
	}
	effect := Effect{Status: errText(msg.err)}
	if msg.save {
		effect.Save = e
	}
	return effect
}

func bufferPos(e *editor.Model, p lsp.Position) buffer.Pos {
	if p.Line >= len(e.Buf.Lines) {
		return e.Buf.End()
	}
	return buffer.Pos{Row: p.Line, Col: e.Buf.RuneCol(p.Line, p.Character)}
}

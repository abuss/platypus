package lsp

import (
	"encoding/json"

	"platypus/internal/buffer"
)

// CodeAction is a quickfix/source action offered for a position.
type CodeAction struct {
	Title string          `json:"title"`
	Edit  json.RawMessage `json:"edit"`
}

func (c *Client) CodeActions(path string, pos Position, diagnostics json.RawMessage) ([]CodeAction, error) {
	if diagnostics == nil {
		diagnostics = json.RawMessage(`[]`)
	}
	raw, err := c.call("textDocument/codeAction", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"range":        Range{Start: pos, End: pos},
		"context":      map[string]any{"diagnostics": diagnostics},
	})
	if err != nil {
		return nil, err
	}
	var actions []CodeAction
	if err := json.Unmarshal(raw, &actions); err != nil {
		return nil, err
	}
	return actions, nil
}

func (c *Client) Rename(path string, pos Position, name string) ([]buffer.Edit, error) {
	raw, err := c.call("textDocument/rename", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"position":     pos,
		"newName":      name,
	})
	if err != nil {
		return nil, err
	}
	var edit struct {
		Changes map[string][]struct {
			Range   Range  `json:"range"`
			NewText string `json:"newText"`
		} `json:"changes"`
	}
	if err := json.Unmarshal(raw, &edit); err != nil {
		return nil, err
	}
	var out []buffer.Edit
	for _, e := range edit.Changes[pathToURI(path)] {
		out = append(out, buffer.Edit{
			From: buffer.Pos{Row: e.Range.Start.Line, Col: e.Range.Start.Character},
			To:   buffer.Pos{Row: e.Range.End.Line, Col: e.Range.End.Character},
			Text: e.NewText,
		})
	}
	return out, nil
}

func (c *Client) WorkspaceSymbols(query string) ([]Symbol, error) {
	raw, err := c.call("workspace/symbol", map[string]any{"query": query})
	if err != nil {
		return nil, err
	}
	var found []struct {
		Name     string   `json:"name"`
		Kind     int      `json:"kind"`
		Location Location `json:"location"`
	}
	if err := json.Unmarshal(raw, &found); err != nil {
		return nil, err
	}
	out := make([]Symbol, 0, len(found))
	for _, s := range found {
		out = append(out, Symbol{
			Name:     s.Name,
			Kind:     symbolKindName(s.Kind),
			Position: s.Location.Range.Start,
			Span:     s.Location.Range,
		})
	}
	return out, nil
}

func symbolKindName(kind int) string {
	if name, ok := symbolKinds[kind]; ok {
		return name
	}
	return "symbol"
}

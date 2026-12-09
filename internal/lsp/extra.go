package lsp

import (
	"encoding/json"

	"platypus/internal/buffer"
)

// CodeAction is a quickfix/source action offered for a position.
type CodeAction struct {
	Title string          `json:"title"`
	Kind  string          `json:"kind,omitempty"`
	Edit  json.RawMessage `json:"edit"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// Edits are the buffer changes the action applies, keyed by file path.
func (a CodeAction) Edits() map[string][]buffer.Edit { return workspaceEdits(a.Edit) }

// ResolveAction fills in the edit for actions the server sends unresolved,
// which is how gopls defers the cost of its refactors.
func (c *Client) ResolveAction(action CodeAction) (CodeAction, error) {
	if action.Edit != nil {
		return action, nil
	}
	raw, err := c.call("codeAction/resolve", action)
	if err != nil {
		return CodeAction{}, err
	}
	var resolved CodeAction
	if err := json.Unmarshal(raw, &resolved); err != nil {
		return CodeAction{}, err
	}
	return resolved, nil
}

type textEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

// workspaceEdits decodes an LSP WorkspaceEdit, both the changes-by-URI and the
// documentChanges spellings, into edits grouped by file path.
func workspaceEdits(raw json.RawMessage) map[string][]buffer.Edit {
	var w struct {
		Changes         map[string][]textEdit `json:"changes"`
		DocumentChanges []struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Edits []textEdit `json:"edits"`
		} `json:"documentChanges"`
	}
	if err := json.Unmarshal(raw, &w); err != nil {
		return nil
	}
	out := map[string][]buffer.Edit{}
	collect := func(uri string, edits []textEdit) {
		path := uriToPath(uri)
		for _, e := range edits {
			out[path] = append(out[path], buffer.Edit{
				From: buffer.Pos{Row: e.Range.Start.Line, Col: e.Range.Start.Character},
				To:   buffer.Pos{Row: e.Range.End.Line, Col: e.Range.End.Character},
				Text: e.NewText,
			})
		}
	}
	for uri, edits := range w.Changes {
		collect(uri, edits)
	}
	for _, change := range w.DocumentChanges {
		collect(change.TextDocument.URI, change.Edits)
	}
	return out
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

// Rename returns the workspace edit that renames the symbol at pos, keyed by
// file path. Positions stay UTF-16 until they are applied to a buffer.
func (c *Client) Rename(path string, pos Position, name string) (map[string][]buffer.Edit, error) {
	raw, err := c.call("textDocument/rename", map[string]any{
		"textDocument": map[string]any{"uri": pathToURI(path)},
		"position":     pos,
		"newName":      name,
	})
	if err != nil {
		return nil, err
	}
	return workspaceEdits(raw), nil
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
			Path:     s.Location.Path(),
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

package lsp

import (
	"encoding/json"
	"slices"
)

type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

type FormatOptions struct {
	TabSize      int  `json:"tabSize"`
	InsertSpaces bool `json:"insertSpaces"`
}

type formatting struct {
	whole  bool
	onType []string
}

func readFormatting(initialized json.RawMessage) formatting {
	var reply struct {
		Capabilities struct {
			Document json.RawMessage `json:"documentFormattingProvider"`
			OnType   *struct {
				First string   `json:"firstTriggerCharacter"`
				More  []string `json:"moreTriggerCharacter"`
			} `json:"documentOnTypeFormattingProvider"`
		} `json:"capabilities"`
	}
	json.Unmarshal(initialized, &reply)
	f := formatting{whole: !slices.Contains([]string{"", "false", "null"}, string(reply.Capabilities.Document))}
	if t := reply.Capabilities.OnType; t != nil {
		f.onType = append([]string{t.First}, t.More...)
	}
	return f
}

func (c *Client) CanFormat() bool { return c.formatting.whole }

func (c *Client) FormatsOnType(typed string) bool { return slices.Contains(c.formatting.onType, typed) }

func (c *Client) Format(path string, opts FormatOptions) ([]TextEdit, error) {
	raw, err := c.call("textDocument/formatting", map[string]any{"textDocument": doc(path), "options": opts})
	return textEdits(raw), err
}

func (c *Client) FormatTyped(path string, pos Position, typed string, opts FormatOptions) ([]TextEdit, error) {
	raw, err := c.call("textDocument/onTypeFormatting", map[string]any{"textDocument": doc(path), "position": pos, "ch": typed, "options": opts})
	return textEdits(raw), err
}

func textEdits(raw json.RawMessage) []TextEdit {
	var edits []TextEdit
	json.Unmarshal(raw, &edits)
	return edits
}

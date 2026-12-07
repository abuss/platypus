package lsp

import (
	"encoding/json"
	"strings"
	"unicode/utf16"
)

// Signature is the call the cursor is in; Active holds the byte range of the
// argument being typed within Label, empty when there is none.
type Signature struct {
	Label, Documentation string
	Active               [2]int
}

func (c *Client) SignatureHelp(path string, pos Position) (*Signature, error) {
	raw, err := c.call("textDocument/signatureHelp", map[string]any{"textDocument": doc(path), "position": pos})
	return signature(raw), err
}

type parameterLabel struct {
	text    string
	offsets []int
}

func (p *parameterLabel) UnmarshalJSON(data []byte) error {
	if json.Unmarshal(data, &p.text) == nil {
		return nil
	}
	return json.Unmarshal(data, &p.offsets)
}

func signature(raw json.RawMessage) *Signature {
	var help struct {
		ActiveSignature int  `json:"activeSignature"`
		ActiveParameter *int `json:"activeParameter"`
		Signatures      []struct {
			Label           string       `json:"label"`
			Documentation   markedString `json:"documentation"`
			ActiveParameter *int         `json:"activeParameter"`
			Parameters      []struct {
				Label parameterLabel `json:"label"`
			} `json:"parameters"`
		} `json:"signatures"`
	}
	if json.Unmarshal(raw, &help) != nil || len(help.Signatures) == 0 {
		return nil
	}
	chosen := help.Signatures[min(max(help.ActiveSignature, 0), len(help.Signatures)-1)]
	sig := &Signature{Label: chosen.Label, Documentation: string(chosen.Documentation)}
	active := help.ActiveParameter
	if chosen.ActiveParameter != nil {
		active = chosen.ActiveParameter
	}
	if active == nil || *active < 0 || *active >= len(chosen.Parameters) {
		return sig
	}
	label := chosen.Parameters[*active].Label
	if len(label.offsets) == 2 {
		sig.Active = [2]int{byteOffset(chosen.Label, label.offsets[0]), byteOffset(chosen.Label, label.offsets[1])}
	} else if at := strings.Index(chosen.Label, label.text); at >= 0 && label.text != "" {
		sig.Active = [2]int{at, at + len(label.text)}
	}
	return sig
}

// byteOffset turns an LSP offset, counted in UTF-16 units, into a byte offset.
func byteOffset(s string, units int) int {
	for i, r := range s {
		if units <= 0 {
			return i
		}
		units -= len(utf16.Encode([]rune{r}))
	}
	return len(s)
}

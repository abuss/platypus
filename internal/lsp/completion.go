package lsp

import (
	"cmp"
	"encoding/json"
	"slices"
)

type CompletionItem struct {
	Label, Kind, Detail, Insert string
	Documentation               string
	Snippet                     bool
	From                        *Position
	unresolved                  json.RawMessage
}

func (c CompletionItem) NeedsResolve() bool { return c.unresolved != nil }

const snippetFormat = 2

var completionKinds = map[int]string{
	2: "method", 3: "function", 4: "constructor", 5: "field", 6: "variable", 7: "class",
	8: "interface", 9: "module", 10: "property", 13: "enum", 14: "keyword", 15: "snippet",
	20: "enum member", 21: "constant", 22: "struct", 25: "type parameter",
}

type completionItem struct {
	Label            string          `json:"label"`
	Kind             int             `json:"kind"`
	Detail           string          `json:"detail"`
	Documentation    markedString    `json:"documentation"`
	SortText         string          `json:"sortText"`
	InsertText       string          `json:"insertText"`
	InsertTextFormat int             `json:"insertTextFormat"`
	Data             json.RawMessage `json:"data"`
	TextEdit         *struct {
		NewText string `json:"newText"`
		Range   *Range `json:"range"`
		Insert  *Range `json:"insert"`
	} `json:"textEdit"`
}

func (c completionItem) insert() string {
	switch {
	case c.TextEdit != nil && c.TextEdit.NewText != "":
		return c.TextEdit.NewText
	default:
		return cmp.Or(c.InsertText, c.Label)
	}
}

func completions(raw json.RawMessage) []CompletionItem {
	var list struct {
		Items []json.RawMessage `json:"items"`
	}
	if json.Unmarshal(raw, &list) != nil {
		json.Unmarshal(raw, &list.Items)
	}
	type keyed struct {
		item CompletionItem
		key  string
	}
	all := make([]keyed, len(list.Items))
	for i, rawItem := range list.Items {
		all[i].item, all[i].key = completion(rawItem)
	}
	slices.SortStableFunc(all, func(a, b keyed) int { return cmp.Compare(a.key, b.key) })
	items := make([]CompletionItem, len(all))
	for i, k := range all {
		items[i] = k.item
	}
	return items
}

func completion(raw json.RawMessage) (CompletionItem, string) {
	var c completionItem
	json.Unmarshal(raw, &c)
	item := CompletionItem{Label: c.Label, Kind: completionKinds[c.Kind], Detail: c.Detail, Documentation: string(c.Documentation), Insert: c.insert(), Snippet: c.InsertTextFormat == snippetFormat}
	if c.Data != nil {
		item.unresolved = raw
	}
	if edit := c.TextEdit; edit != nil {
		if r := cmp.Or(edit.Range, edit.Insert); r != nil {
			item.From = &r.Start
		}
	}
	return item, cmp.Or(c.SortText, c.Label)
}

func (c *Client) Completion(path string, pos Position) ([]CompletionItem, error) {
	raw, err := c.call("textDocument/completion", map[string]any{"textDocument": doc(path), "position": pos})
	return completions(raw), err
}

func (c *Client) ResolveCompletion(item CompletionItem) (CompletionItem, error) {
	raw, err := c.call("completionItem/resolve", item.unresolved)
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		item.unresolved = nil
		return item, err
	}
	resolved, _ := completion(raw)
	resolved.unresolved = nil
	return resolved, nil
}

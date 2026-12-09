package lsp

import "testing"

func TestCodeActionsRequest(t *testing.T) {
	c, s := newPair(t, map[string]string{"textDocument/codeAction": `[]`})
	if _, err := c.CodeActions("a.go", Position{Line: 0, Character: 2}, nil); err != nil {
		t.Fatal(err)
	}
	if got := <-s.got; got.Method != "textDocument/codeAction" {
		t.Fatalf("sent %q", got.Method)
	}
}

func TestWorkspaceEditCoversDocumentChanges(t *testing.T) {
	edits := `{"documentChanges":[{"textDocument":{"uri":"file:///b.go"},"edits":[{"range":{"start":{"line":1,"character":2},"end":{"line":1,"character":3}},"newText":"x"}]},{"kind":"create","uri":"file:///c.go"}]}`
	c, _ := newPair(t, map[string]string{"textDocument/rename": edits})
	got, err := c.Rename("/a.go", Position{Line: 0, Character: 2}, "renamed")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got["/b.go"]) != 1 {
		t.Fatalf("got %+v", got)
	}
	if got["/b.go"][0].From.Row != 1 || got["/b.go"][0].From.Col != 2 {
		t.Fatalf("range %+v", got["/b.go"][0])
	}
}

func TestRenameReturnsCurrentFileEdits(t *testing.T) {
	edits := `{"changes":{"file:///a.go":[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":3}},"newText":"renamed"}]}}`
	c, _ := newPair(t, map[string]string{"textDocument/rename": edits})
	got, err := c.Rename("/a.go", Position{Line: 0, Character: 2}, "renamed")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got["/a.go"]) != 1 || got["/a.go"][0].Text != "renamed" {
		t.Fatalf("got %+v", got)
	}
	edit := got["/a.go"][0]
	if edit.From.Row != 0 || edit.From.Col != 0 || edit.To.Col != 3 {
		t.Fatalf("range %+v", edit)
	}
}

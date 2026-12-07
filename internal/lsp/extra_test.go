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

func TestRenameReturnsCurrentFileEdits(t *testing.T) {
	edits := `{"changes":{"file:///a.go":[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":3}},"newText":"renamed"}]}}`
	c, _ := newPair(t, map[string]string{"textDocument/rename": edits})
	got, err := c.Rename("/a.go", Position{Line: 0, Character: 2}, "renamed")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Text != "renamed" {
		t.Fatalf("got %+v", got)
	}
	if got[0].From.Row != 0 || got[0].From.Col != 0 || got[0].To.Col != 3 {
		t.Fatalf("range %+v", got[0])
	}
}

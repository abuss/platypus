package lsp

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestFormattingIsOfferedOnlyWhenTheServerSaysSo(t *testing.T) {
	c, _ := newPair(t, map[string]string{"initialize": `{"capabilities":{"documentFormattingProvider":true,
		"documentOnTypeFormattingProvider":{"firstTriggerCharacter":"}","moreTriggerCharacter":[";","\n"]}}}`})
	if err := c.initialize("/x", nil); err != nil {
		t.Fatal(err)
	}
	if !c.CanFormat() || !c.FormatsOnType(";") || !c.FormatsOnType("}") || c.FormatsOnType("a") {
		t.Fatal("capabilities not read")
	}
	bare, _ := newPair(t, map[string]string{"initialize": `{"capabilities":{}}`})
	bare.initialize("/x", nil)
	if bare.CanFormat() || bare.FormatsOnType("}") {
		t.Fatal("a server without formatting must not be asked")
	}
}

func TestFormattingSendsOptionsAndReturnsEdits(t *testing.T) {
	edits := `[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":2}},"newText":"\t"}]`
	c, s := newPair(t, map[string]string{"textDocument/formatting": edits, "textDocument/onTypeFormatting": edits})
	want := []TextEdit{{Range{Position{0, 0}, Position{0, 2}}, "\t"}}
	got, err := c.Format("/x/a.go", FormatOptions{TabSize: 4})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v err %v", got, err)
	}
	var sent struct{ Options FormatOptions }
	json.Unmarshal(s.next("textDocument/formatting").Params, &sent)
	if sent.Options.TabSize != 4 || sent.Options.InsertSpaces {
		t.Fatalf("options %+v", sent.Options)
	}
	if got, err := c.FormatTyped("/x/a.go", Position{0, 1}, "}", FormatOptions{TabSize: 4}); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("on type: got %v err %v", got, err)
	}
}

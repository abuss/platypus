package lsp

import (
	"encoding/json"
	"testing"
)

func TestTheActiveSignatureMarksItsActiveParameter(t *testing.T) {
	reply := json.RawMessage(`{"activeSignature":1,"activeParameter":1,"signatures":[
		{"label":"f()"},
		{"label":"Println(a ...any, b int)","documentation":"Println formats.","parameters":[{"label":"a ...any"},{"label":"b int"}]}]}`)
	got := signature(reply)
	if got == nil || got.Label != "Println(a ...any, b int)" || got.Label[got.Active[0]:got.Active[1]] != "b int" || got.Documentation != "Println formats." {
		t.Fatalf("got %+v", got)
	}
	offsets := signature(json.RawMessage(`{"signatures":[{"label":"g(x, y)","activeParameter":0,"parameters":[{"label":[2,3]},{"label":[5,6]}]}]}`))
	if offsets == nil || offsets.Label[offsets.Active[0]:offsets.Active[1]] != "x" {
		t.Fatalf("offsets %+v", offsets)
	}
	for _, none := range []string{`null`, `{"signatures":[]}`} {
		if signature(json.RawMessage(none)) != nil {
			t.Fatalf("%s is no signature", none)
		}
	}
}

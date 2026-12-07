package editor

import (
	"testing"

	"github.com/alecthomas/chroma/v2"
)

func TestNamesAreSplitIntoCallsPropertiesAndPlainNames(t *testing.T) {
	h := newHighlighter("a.js", "monokai")
	got := map[string]chroma.TokenType{}
	for _, tok := range h.tokens("const v = JSON.parse(s);\nv.foo;\n") {
		got[tok.Value] = tok.Type
	}
	want := map[string]chroma.TokenType{"JSON": chroma.Name, "parse": chroma.NameFunction, "foo": chroma.NameProperty, "v": chroma.Name}
	for name, typ := range want {
		if got[name] != typ {
			t.Errorf("%s: %s, want %s", name, got[name], typ)
		}
	}
	if h.tokenColor(chroma.Name) == h.tokenColor(chroma.NameFunction) {
		t.Error("JSON and parse should get different colors in monokai")
	}
}

package syntax

import (
	"path/filepath"
	"testing"
)

type sample struct {
	name string
	src  string
}

// The nine grammars named in REFERENCE.md.
var nineSamples = []sample{
	{"main.rs", "fn main() {\n    let x = add(1, 2);\n}\n"},
	{"config.toml", "[editor]\ntab_size = 4\n"},
	{"readme.md", "# Title\n\nSome *bold* text\n"},
	{"data.json", "{\"key\": [1, 2]}\n"},
	{"main.c", "int main(void) { return 0; }\n"},
	{"run.sh", "#!/bin/bash\necho hi\n"},
	{"app.py", "def greet():\n    return 1\n"},
	{"main.go", "package main\n\nfunc main() {}\n"},
	{"init.lua", "local t = {}\n"},
}

func TestTreeSitterNineGrammarsBuild(t *testing.T) {
	for _, s := range nineSamples {
		h := New(s.name)
		if h == nil {
			t.Errorf("no tree-sitter grammar for %s", s.name)
			continue
		}
		spans := h.Whole([]byte(s.src))
		if len(spans) == 0 {
			t.Errorf("%s produced no highlight spans", s.name)
		}
		if err := h.LastError(); err != nil {
			t.Errorf("%s parsed with ERROR nodes: %v", s.name, err)
		}
		h.Close()
	}
}

func TestKeywordsAndCommentsGetScopes(t *testing.T) {
	h := New("main.go")
	if h == nil {
		t.Fatal("go grammar missing")
	}
	spans := h.Whole([]byte("package main\n\n// a comment\nfunc f() {}\n"))
	scopes := map[string]bool{}
	for _, s := range spans {
		scopes[s.Scope] = true
	}
	for _, want := range []string{"keyword", "comment"} {
		if !scopes[want] {
			t.Errorf("no %q scope in %v", want, scopes)
		}
	}
	h.Close()
}

func TestEditKeepsPriorHighlighting(t *testing.T) {
	h := New("main.go")
	if h == nil {
		t.Fatal("go grammar missing")
	}
	first := "package main\n\nfunc one() {}\n"
	h.Whole([]byte(first))

	text := []byte(first + "func two() {}\n")
	spans := h.Highlight(text)

	var sawFunc, sawTwo bool
	for _, s := range spans {
		switch string(text[s.Start:s.End]) {
		case "func":
			sawFunc = true
		case "two":
			sawTwo = s.Scope == "function"
		}
	}
	if !sawFunc {
		t.Error("keyword func lost its scope after an edit")
	}
	if !sawTwo {
		t.Error("identifier from the edited text is not highlighted as a function")
	}
	h.Close()
}

func TestNoGrammarForPlainFiles(t *testing.T) {
	for _, name := range []string{"notes.txt", "Makefile", "app.js"} {
		if h := New(name); h != nil {
			t.Errorf("%s should have no tree-sitter grammar", filepath.Base(name))
		}
	}
}

package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBundledSnippetsLoadPerLanguage(t *testing.T) {
	c := Default()
	loop, ok := c.Snippets["typescript"]["For Loop"]
	if !ok || loop.Prefix[0] != "for" || len(loop.Body) < 2 {
		t.Fatalf("typescript for loop: %+v", loop)
	}
	_, comprehension := c.Snippets["python"]["List comprehension"]
	_, def := c.Snippets["python"]["Function"]
	if len(c.Snippets["typescriptreact"]) != len(c.Snippets["typescript"]) || len(c.Snippets["go"]) == 0 || !comprehension || !def {
		t.Fatal("each language gets its files")
	}
}

func TestUserSnippetsAddToTheBundledOnesAndMayBeJustABody(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "snippets.json"), []byte(`{
		"go": {"err": "if err != nil {\n\treturn err\n}", "log": {"prefix": "lg", "body": ["log.Println($1)"]}}
	}`), 0o644)
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Snippets["go"]["err"]; got.Body[0] != "if err != nil {\n\treturn err\n}" || len(got.Prefix) != 0 {
		t.Fatalf("plain body: %+v", got)
	}
	if got := c.Snippets["go"]["log"]; got.Prefix[0] != "lg" {
		t.Fatalf("object: %+v", got)
	}
	if _, kept := c.Snippets["go"]["for statement"]; !kept {
		t.Fatal("bundled snippets stay")
	}
}

func TestALaterSnippetReplacesEarlierOnesWithTheSamePrefix(t *testing.T) {
	var tries []string
	for _, s := range Default().Snippets["typescript"] {
		if slices.Contains(s.Prefix, "try") {
			tries = append(tries, strings.Join(s.Body, "\n"))
		}
	}
	if len(tries) != 1 || !strings.Contains(tries[0], "finally") {
		t.Fatalf("try snippets %q", tries)
	}
}

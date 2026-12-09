package search

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func found(t *testing.T, root, folder, query string) []Match {
	t.Helper()
	s := New(root, folder)
	msg := s.For(query)().(FoundMsg)
	all := msg.Matches
	for !msg.Done {
		msg = s.Next(query)().(FoundMsg)
		all = append(all, msg.Matches...)
	}
	if msg.Query != query {
		t.Fatalf("results for %q, want %q", msg.Query, query)
	}
	return all
}

func TestFindsTextInEveryFileBelowTheFolderIgnoringCase(t *testing.T) {
	root := writeFiles(t, map[string]string{
		"main.go":           "package main\n\nfunc main() { Greet() }\n",
		"foo/foo.go":        "package foo\n\tfunc greet() {}\n",
		"node_modules/x.js": "greet()\n",
		"notes.txt":         "nothing here\n",
	})
	matches := found(t, root, root, "greet")
	want := []Match{
		{Path: "foo/foo.go", Line: 2, Col: 6, Text: "func greet() {}"},
		{Path: "main.go", Line: 3, Col: 14, Text: "func main() { Greet() }"},
		{Path: filepath.Join("node_modules", "x.js"), Line: 1, Col: 0, Text: "greet()"},
	}
	if len(matches) != len(want) {
		t.Fatalf("matches %+v", matches)
	}
	for i := range want {
		if matches[i] != want[i] {
			t.Fatalf("match %d is %+v, want %+v", i, matches[i], want[i])
		}
	}
}

func TestSearchStaysInsideTheChosenFolder(t *testing.T) {
	root := writeFiles(t, map[string]string{"foo/a.go": "needle\n", "bar/b.go": "needle\n"})
	matches := found(t, root, filepath.Join(root, "foo"), "needle")
	if len(matches) != 1 || matches[0].Path != filepath.Join("foo", "a.go") {
		t.Fatalf("matches %+v", matches)
	}
}

func TestBinaryFilesAndGitHistoryAreSkipped(t *testing.T) {
	root := writeFiles(t, map[string]string{"logo.png": "needle\x00\x01", ".git/HEAD": "needle\n", "a.txt": "needle\n"})
	if matches := found(t, root, root, "needle"); len(matches) != 1 || matches[0].Path != "a.txt" {
		t.Fatalf("matches %+v", matches)
	}
}

func TestLongLinesShowTheTextAroundTheMatch(t *testing.T) {
	root := writeFiles(t, map[string]string{"min.js": strings.Repeat("x", 500) + "needle" + strings.Repeat("y", 50) + "\n"})
	text := found(t, root, root, "needle")[0].Text
	if !strings.HasPrefix(text, "…") || !strings.Contains(text[:60], "needle") {
		t.Fatalf("text %q", text)
	}
}

func TestTypingAgainCancelsTheSearchBefore(t *testing.T) {
	s := New(writeFiles(t, map[string]string{"a.txt": "needle\n"}), "")
	first := s.For("nee")
	s.For("needle")
	if matches := first().(FoundMsg).Matches; len(matches) != 0 {
		t.Fatalf("a replaced search still reports %+v", matches)
	}
	if s.For("needle") != nil {
		t.Fatal("the same query is not searched twice")
	}
	if s.For("") != nil {
		t.Fatal("an empty query searches nothing")
	}
}

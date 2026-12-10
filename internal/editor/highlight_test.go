package editor

import (
	"regexp"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/lipgloss"

	"platypus/config"
	"platypus/internal/theme"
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

func TestChosenSyntaxThemeRecoloursTreeSitterFiles(t *testing.T) {
	if got, want := keywordColor("auto"), theme.SyntaxColor("keyword"); got != want {
		t.Errorf("auto should keep the theme's scope colours, got %q want %q", got, want)
	}
	monokai, nord := keywordColor("monokai"), keywordColor("nord")
	if monokai == keywordColor("auto") || nord == keywordColor("auto") || monokai == nord {
		t.Errorf("a chosen style should recolour tree-sitter tokens: auto=%q monokai=%q nord=%q", keywordColor("auto"), monokai, nord)
	}
}

func keywordColor(style string) lipgloss.Color {
	settings := config.Default().Settings
	settings.SyntaxTheme = style
	m := New("a.go", "package main\n", settings, nil)
	m.highlighter.update(m.Buf.String, m.Buf.Lines, m.Buf.Version)
	return m.highlighter.color(0, 0)
}

func TestPreviewSyntaxThemeFallsBackToTheThemeStyle(t *testing.T) {
	settings := config.Default().Settings
	settings.SyntaxTheme = "auto"
	if got, want := New("a.md", "", settings, nil).SyntaxTheme(), config.Default().Theme.SyntaxTheme; got != want {
		t.Errorf("auto previews should use the theme's style, got %q want %q", got, want)
	}
	settings.SyntaxTheme = "nord"
	if got := New("a.md", "", settings, nil).SyntaxTheme(); got != "nord" {
		t.Errorf("chosen style should pass through, got %q", got)
	}
}

func TestGoFileIsHighlightedWithTreeSitter(t *testing.T) {
	m := New("a.go", "package main\n", config.Default().Settings, nil)
	if m.Language() != "Go" {
		t.Fatalf("go files should report the tree-sitter grammar, got %q", m.Language())
	}
	m.highlighter.update(m.Buf.String, m.Buf.Lines, m.Buf.Version)
	if m.highlighter.color(0, 0) == "" {
		t.Error("the keyword package should be coloured")
	}
}

func TestClosingDuringBackgroundColoringIsSafe(t *testing.T) {
	text := strings.Repeat("package main\n\nfunc main() { println(1) } // note\n", 3000)
	lines := strings.Split(text, "\n")
	counts := make([]int, len(lines))
	for i, line := range lines {
		counts[i] = len([]rune(line))
	}
	h := newHighlighter("big.go", "monokai")
	parse := make(chan coloring, 1)
	go func() { parse <- h.colorize(text, counts, 1) }()
	h.Close()
	<-parse
	if c := h.colorize(text, counts, 2); len(c.palette) != 1 {
		t.Error("a closed highlighter must not produce colors")
	}
}

func TestLineNumbersCanBeHidden(t *testing.T) {
	settings := config.Default().Settings
	settings.LineNumbers = false
	m := New("a.txt", "one\ntwo\n", settings, nil)
	m.SetSize(40, 10)
	view := ansiRe.ReplaceAllString(m.View(true), "")
	if strings.ContainsAny(view, "0123456789") {
		t.Errorf("hiding line numbers should blank the gutter, view was:\n%s", view)
	}
}

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

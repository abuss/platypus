package palette

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func sample() *Model {
	p := New(Sources{
		Files:    []string{"cmd/platypus/main.go", "internal/app/app.go", "internal/editor/editor.go", "README.md"},
		Commands: []Entry{{Label: "Save", Action: "save"}, {Label: "Toggle Hidden Files", Action: "toggleHidden"}},
		Buffers:  []string{"internal/app/app.go", "notes.txt"},
	}, "")
	p.SetBounds(0, 0, 60, 12)
	return p
}

func typeText(p *Model, text string) {
	for _, r := range text {
		p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func enter(p *Model) (Entry, bool) { return p.Update(tea.KeyMsg{Type: tea.KeyEnter}) }

func TestFuzzyFindsFiles(t *testing.T) {
	p := sample()
	typeText(p, "edtr")
	chosen, done := enter(p)
	if !done || chosen.Path != "internal/editor/editor.go" {
		t.Fatalf("chose %+v", chosen)
	}
}

func TestCommandMode(t *testing.T) {
	p := sample()
	typeText(p, ">hidden")
	chosen, _ := enter(p)
	if chosen.Action != "toggleHidden" {
		t.Fatalf("chose %+v", chosen)
	}
}

func TestBufferMode(t *testing.T) {
	p := sample()
	typeText(p, "#notes")
	chosen, _ := enter(p)
	if chosen.Buffer != "notes.txt" {
		t.Fatalf("chose %+v", chosen)
	}
}

func TestGoToLineMode(t *testing.T) {
	p := sample()
	typeText(p, ":42")
	chosen, _ := enter(p)
	if chosen.Line != 42 {
		t.Fatalf("chose %+v", chosen)
	}
}

func TestStartsWithPrefix(t *testing.T) {
	p := New(Sources{}, ":")
	typeText(p, "7")
	if chosen, _ := enter(p); chosen.Line != 7 {
		t.Fatalf("chose %+v", chosen)
	}
}

func TestEscClosesWithoutChoice(t *testing.T) {
	p := sample()
	if chosen, done := p.Update(tea.KeyMsg{Type: tea.KeyEsc}); !done || chosen != (Entry{}) {
		t.Fatal("esc closes without a choice")
	}
}

func TestArrowsAndClickPickEntries(t *testing.T) {
	p := sample()
	p.Update(tea.KeyMsg{Type: tea.KeyDown})
	if chosen, _ := enter(p); chosen.Path != "internal/app/app.go" {
		t.Fatalf("down then enter chose %+v", chosen)
	}
	p = sample()
	view := strings.Split(ansi.Strip(p.View()), "\n")
	for y, line := range view {
		if strings.Contains(line, "README.md") {
			chosen, done := p.Update(tea.MouseMsg{X: 5, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			if !done || chosen.Path != "README.md" {
				t.Fatalf("click chose %+v", chosen)
			}
			return
		}
	}
	t.Fatal("README.md not shown")
}

func TestHoverMovesCursorAndOutsideClickCloses(t *testing.T) {
	p := sample()
	p.View()
	p.Update(tea.MouseMsg{X: 5, Y: 5, Action: tea.MouseActionMotion})
	if p.cursor != 2 {
		t.Fatalf("hover cursor %d", p.cursor)
	}
	if _, done := p.Update(tea.MouseMsg{X: 5, Y: 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}); done {
		t.Fatal("clicking the input row keeps the palette open")
	}
	if chosen, done := p.Update(tea.MouseMsg{X: 90, Y: 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}); !done || chosen != (Entry{}) {
		t.Fatal("clicking outside closes")
	}
}

func TestEmptyPaletteShowsPrefixHintsAndRecentFilesFirst(t *testing.T) {
	p := New(Sources{Files: []string{"a.go", "b.go", "c.go"}, Recent: []string{"c.go"}}, "")
	p.SetBounds(0, 0, 60, 12)
	view := ansi.Strip(p.View())
	for _, hint := range []string{"> commands", "# open tabs", "@ symbols", ": go to line"} {
		if !strings.Contains(view, hint) {
			t.Errorf("missing hint %q:\n%s", hint, view)
		}
	}
	if chosen, _ := enter(p); chosen.Path != "c.go" || chosen.Hint != recentHint {
		t.Fatalf("first entry should be the recent file, got %+v", chosen)
	}
	if strings.Count(view, "c.go") != 1 {
		t.Fatal("a recent file is listed once")
	}
}

func TestSymbolModeListsSymbolsArrivingLater(t *testing.T) {
	p := New(Sources{}, "@")
	p.SetSymbols([]Entry{{Label: "Server.Start", Hint: "method", Line: 8, Col: 1}, {Label: "main", Hint: "function", Line: 3}})
	typeText(p, "sta")
	if chosen, _ := enter(p); chosen.Label != "Server.Start" || chosen.Line != 8 {
		t.Fatalf("chose %+v", chosen)
	}
}

func TestSearchModeAsksForTextThenShowsWhatTheSearchFound(t *testing.T) {
	p := New(Sources{SearchScope: "foo/"}, SearchPrefix)
	p.SetBounds(0, 0, 60, 12)
	if view := ansi.Strip(p.View()); !strings.Contains(view, "Search text in foo/") {
		t.Fatalf("an empty search names its folder:\n%s", view)
	}
	typeText(p, "greet")
	if query, ok := p.SearchQuery(); !ok || query != "greet" {
		t.Fatalf("search query %q, %v", query, ok)
	}
	if view := ansi.Strip(p.View()); !strings.Contains(view, "Searching") {
		t.Fatalf("a running search says so:\n%s", view)
	}
	p.SetFound("gree", []Entry{{Label: "stale.go:1  gree"}})
	p.SetFound("greet", []Entry{{Label: "foo/foo.go:2  func greet()", Path: "foo/foo.go", Line: 2, Col: 6}})
	view := ansi.Strip(p.View())
	if strings.Contains(view, "stale") || !strings.Contains(view, "foo/foo.go:2  func greet()") {
		t.Fatalf("only results for the typed text show:\n%s", view)
	}
	if chosen, done := enter(p); !done || chosen.Path != "foo/foo.go" || chosen.Line != 2 {
		t.Fatalf("chose %+v", chosen)
	}
}

func TestSearchWithNothingFoundSaysSo(t *testing.T) {
	p := New(Sources{}, SearchPrefix+"zzz")
	p.SetBounds(0, 0, 60, 12)
	p.SetFound("zzz", nil)
	if view := ansi.Strip(p.View()); !strings.Contains(view, "No matches") {
		t.Fatalf("view:\n%s", view)
	}
}

func TestOtherModesAreNotSearches(t *testing.T) {
	if _, ok := sample().SearchQuery(); ok {
		t.Fatal("file mode is not a text search")
	}
}

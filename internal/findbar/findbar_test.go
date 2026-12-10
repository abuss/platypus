package findbar

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/icons"
)

const width = 80

func typeInto(b *Bar, text string) {
	for _, r := range text {
		b.Key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func shown(b *Bar, current, total int) string { return ansi.Strip(b.View(width, current, total)) }

func TestTypingAndDeletingChangeTheQuery(t *testing.T) {
	var b Bar
	typeInto(&b, "foo")
	if action := b.Key(tea.KeyMsg{Type: tea.KeyBackspace}); action != Edited || b.Query != "fo" {
		t.Fatalf("after backspace: query %q, action %v", b.Query, action)
	}
}

func TestEnterAndArrowsStepAndEscClears(t *testing.T) {
	var b Bar
	typeInto(&b, "x")
	steps := map[tea.KeyType]Action{tea.KeyEnter: Next, tea.KeyDown: Next, tea.KeyUp: Previous}
	for key, want := range steps {
		if got := b.Key(tea.KeyMsg{Type: key}); got != want {
			t.Errorf("%v gives %v, want %v", key, got, want)
		}
	}
	if b.Key(tea.KeyMsg{Type: tea.KeyEsc}) != Close || b.Query != "" {
		t.Fatalf("esc should close and clear, query %q", b.Query)
	}
}

func TestTheCountSaysWhichMatchIsShown(t *testing.T) {
	var b Bar
	typeInto(&b, "foo")
	counts := map[string][2]int{"No matches": {0, 0}, "1 match": {0, 1}, "3 matches": {0, 3}, "2 of 3": {2, 3}}
	for want, at := range counts {
		if got := shown(&b, at[0], at[1]); !strings.Contains(got, "Find: foo") || !strings.Contains(got, gap+want+gap) {
			t.Errorf("bar %q lacks %q", got, want)
		}
	}
}

// The block caret in the fields is the configured caret icon, not a hardcoded
// glyph.
func TestCaretComesFromTheIconTable(t *testing.T) {
	table := config.Builtin()
	table.Icons.UI.Caret = "@"
	icons.Configure(table.Icons)
	defer icons.Configure(config.Builtin().Icons)

	var b Bar
	typeInto(&b, "foo")
	if bar := shown(&b, 1, 1); !strings.Contains(bar, "foo@") {
		t.Fatalf("bar %q should draw the configured caret", bar)
	}
}

func TestClickingTheArrowsSteps(t *testing.T) {
	var b Bar
	bar := shown(&b, 1, 2)
	previous := ansi.StringWidth(bar[:strings.Index(bar, icons.UI().FindPrevious)])
	next := ansi.StringWidth(bar[:strings.Index(bar, icons.UI().FindNext)])
	click := func(x int) Action {
		return b.Mouse(tea.MouseMsg{X: x, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	}
	if click(previous) != Previous || click(next) != Next || click(0) != None {
		t.Fatal("clicks should step back on the up arrow, forward on the down arrow, and nothing elsewhere")
	}
}

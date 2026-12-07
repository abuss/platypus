package menu

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
)

var items = []config.MenuItem{
	{Label: "New File", Action: "newFile"},
	{Label: "-"},
	{Label: "Rename", Action: "rename"},
	{Label: "Delete", Action: "delete"},
}

func key(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }

func mouse(x, y int, action tea.MouseAction, button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: action, Button: button}
}

func TestKeyboardSkipsSeparatorsAndChooses(t *testing.T) {
	m := New(items, nil, 10, 5)
	m.Key(key(tea.KeyDown))
	if chosen, done := m.Key(key(tea.KeyEnter)); !done || chosen != "rename" {
		t.Fatalf("chose %q done %v", chosen, done)
	}
}

func TestEscClosesWithoutChoice(t *testing.T) {
	m := New(items, nil, 0, 0)
	if chosen, done := m.Key(key(tea.KeyEsc)); !done || chosen != "" {
		t.Fatal("esc should close without a choice")
	}
}

func TestClickingAnItemChoosesIt(t *testing.T) {
	m := New(items, nil, 10, 5)
	x, y := m.ItemPosition(3)
	if chosen, done := m.Mouse(mouse(x, y, tea.MouseActionPress, tea.MouseButtonLeft)); !done || chosen != "delete" {
		t.Fatalf("chose %q", chosen)
	}
}

func TestHoverHighlightsAndOutsideClickCloses(t *testing.T) {
	m := New(items, nil, 10, 5)
	x, y := m.ItemPosition(2)
	m.Mouse(mouse(x, y, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.cursor != 2 {
		t.Fatalf("hover cursor %d", m.cursor)
	}
	if chosen, done := m.Mouse(mouse(0, 0, tea.MouseActionPress, tea.MouseButtonLeft)); !done || chosen != "" {
		t.Fatal("clicking outside closes without a choice")
	}
	if _, done := m.Mouse(mouse(x, y-1, tea.MouseActionPress, tea.MouseButtonLeft)); done {
		t.Fatal("clicking a separator does nothing")
	}
}

func TestViewListsLabelsOnly(t *testing.T) {
	view := ansi.Strip(New(items, nil, 0, 0).View())
	if !strings.Contains(view, "New File") || !strings.Contains(view, "Delete") || strings.Contains(view, "newFile") {
		t.Fatalf("view:\n%s", view)
	}
}

func TestShortcutsAreRightAlignedAndDim(t *testing.T) {
	view := ansi.Strip(New(items, map[string]string{"newFile": "ctrl+n"}, 0, 0).View())
	row := strings.Split(view, "\n")[1]
	if !strings.Contains(row, "New File") || !strings.HasSuffix(strings.TrimRight(row, "│ "), "ctrl+n") {
		t.Fatalf("row %q", row)
	}
}

func TestLongMenusScrollToKeepTheCursorVisible(t *testing.T) {
	var many []config.MenuItem
	for i := range 30 {
		many = append(many, config.MenuItem{Label: fmt.Sprint("item ", i), Action: fmt.Sprint(i)})
	}
	m := New(many, nil, 0, 0)
	m.SetMaxRows(5)
	if m.Height() != 7 {
		t.Fatalf("height %d", m.Height())
	}
	for range 10 {
		m.Key(key(tea.KeyDown))
	}
	if view := ansi.Strip(m.View()); !strings.Contains(view, "item 10") || strings.Contains(view, "item 0 ") {
		t.Fatalf("cursor row should scroll into view:\n%s", view)
	}
	x, y := m.ItemPosition(10)
	if chosen, done := m.Mouse(mouse(x+1, y, tea.MouseActionPress, tea.MouseButtonLeft)); !done || chosen != "10" {
		t.Fatalf("clicked %q", chosen)
	}
}

func TestWheelScrollSurvivesRepeatedSizing(t *testing.T) {
	items := make([]config.MenuItem, 20)
	for i := range items {
		items[i] = config.MenuItem{Label: "item", Action: "a"}
	}
	m := New(items, nil, 0, 0)
	m.SetMaxRows(5)
	m.Mouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	m.SetMaxRows(5)
	if m.top != 1 {
		t.Fatalf("top %d, want 1", m.top)
	}
}

func TestSidewaysScrollNeitherClosesNorChooses(t *testing.T) {
	m := New(items, nil, 0, 0)
	for _, x := range []int{2, 100} {
		if action, done := m.Mouse(tea.MouseMsg{X: x, Y: 1, Button: tea.MouseButtonWheelLeft, Action: tea.MouseActionPress}); done {
			t.Fatalf("sideways scroll at x=%d closed the menu with %q", x, action)
		}
	}
}

func TestShortcutsReadAsTheKeysPeoplePress(t *testing.T) {
	m := New([]config.MenuItem{{Label: "Show suggestions", Action: "complete"}}, map[string]string{"complete": "ctrl+@"}, 0, 0)
	if view := ansi.Strip(m.View()); !strings.Contains(view, "ctrl+space") {
		t.Fatalf("menu %q", view)
	}
}

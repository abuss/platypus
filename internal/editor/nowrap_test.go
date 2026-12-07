package editor

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/buffer"
)

const longLine = "aaaaaaaaaabbbbbbbbbbccccccccccddddddddddeeeeeeeeee"

func noWrapEd(src string) *Model {
	s := config.Default().Settings
	s.WordWrap = false
	m := New("a.txt", src, s, config.Default().Keymap.Editor)
	m.SetSize(30, 5)
	m.View(true)
	return m
}

func screenRows(m *Model) []string { return strings.Split(ansi.Strip(m.View(true)), "\n") }

func TestWrapIsTheDefault(t *testing.T) {
	if !config.Default().Settings.WordWrap {
		t.Fatal("long lines should wrap unless turned off")
	}
}

func TestWithoutWrapALongLineStaysOnOneRowAndFollowsTheCursor(t *testing.T) {
	m := noWrapEd(longLine + "\nnext")
	if rows := screenRows(m); !strings.Contains(rows[1], "next") || strings.Contains(rows[0], "e") {
		t.Fatalf("the long line should take one row and be cut at the edge: %q", rows[:2])
	}
	m.GoTo(buffer.Pos{Row: 0, Col: len(longLine)})
	rows := screenRows(m)
	if !strings.Contains(rows[0], "eeeee") || strings.Contains(rows[0], "aaaaa") {
		t.Fatalf("the view should slide to show the cursor at the line end: %q", rows[0])
	}
	if x, _ := m.CursorScreen(); x < m.GutterWidth() || x >= 30 {
		t.Fatalf("cursor drawn at x=%d, outside the text area", x)
	}
}

func TestSidewaysWheelScrollsTheViewNotTheCursor(t *testing.T) {
	m := noWrapEd(longLine)
	m.Mouse(tea.MouseMsg{Button: tea.MouseButtonWheelRight, Action: tea.MouseActionPress})
	if rows := screenRows(m); !strings.HasPrefix(ansi.TruncateLeft(rows[0], m.GutterWidth(), ""), longLine[wheelColumns:wheelColumns+10]) {
		t.Fatalf("one sideways step should start the line %d columns in: %q", wheelColumns, rows[0])
	}
	if m.Buf.Cursor != (buffer.Pos{}) {
		t.Fatalf("cursor moved to %v", m.Buf.Cursor)
	}
	m.Mouse(tea.MouseMsg{X: m.GutterWidth(), Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.Buf.Cursor.Col != wheelColumns {
		t.Fatalf("clicking the first visible cell should land on col %d, got %d", wheelColumns, m.Buf.Cursor.Col)
	}
	m.Mouse(tea.MouseMsg{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress, Shift: true})
	if rows := screenRows(m); !strings.HasPrefix(ansi.TruncateLeft(rows[0], m.GutterWidth(), ""), longLine[:10]) {
		t.Fatalf("shift+wheel should scroll sideways too: %q", rows[0])
	}
}

func TestSwitchingWrapKeepsTheViewValid(t *testing.T) {
	m := newEd(strings.Repeat(longLine+"\n", 10))
	m.Scroll(7)
	s := config.Default().Settings
	s.WordWrap = false
	m.ApplySettings(s)
	m.View(true)
	s.WordWrap = true
	m.ApplySettings(s)
	m.View(true)
}

func TestEveryRowKeepsItsLineNumberWhenScrolledSideways(t *testing.T) {
	m := noWrapEd(longLine + "\nshort\n\n" + longLine + "\n" + longLine)
	for range 3 {
		m.ScrollSideways(wheelColumns)
	}
	for i, row := range screenRows(m) {
		if !strings.HasPrefix(strings.TrimSpace(row), fmt.Sprint(i+1)) {
			t.Fatalf("row %d lost its line number: %q", i+1, row)
		}
	}
}

func TestWrappedContinuationRowsStayUnnumbered(t *testing.T) {
	rows := screenRows(newEd(longLine + longLine))
	if strings.ContainsAny(ansi.Truncate(rows[1], newEd("x").GutterWidth(), ""), "0123456789") {
		t.Fatalf("a wrapped continuation should not repeat the number: %q", rows[1])
	}
}

func TestScrollingLocksToOneAxisPerGesture(t *testing.T) {
	m := noWrapEd(strings.Repeat(longLine+"\n", 20))
	clock := &fakeClock{now: time.Unix(0, 0)}
	m.now = func() time.Time { return clock.now }
	wheel := func(b tea.MouseButton) { m.Mouse(tea.MouseMsg{Button: b, Action: tea.MouseActionPress}) }
	wheel(tea.MouseButtonWheelRight)
	clock.advance(20 * time.Millisecond)
	wheel(tea.MouseButtonWheelDown)
	if m.HiddenAbove() {
		t.Fatal("a vertical nudge during a sideways swipe should be ignored")
	}
	clock.advance(axisLock)
	wheel(tea.MouseButtonWheelDown)
	if !m.HiddenAbove() {
		t.Fatal("after a pause, vertical scrolling should work again")
	}
	clock.advance(20 * time.Millisecond)
	before := screenRows(m)[0]
	wheel(tea.MouseButtonWheelLeft)
	if screenRows(m)[0] != before {
		t.Fatal("a sideways nudge during a vertical scroll should be ignored")
	}
}

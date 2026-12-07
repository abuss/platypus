package tabs

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/editor"
	"platypus/internal/icons"
)

const barWidth = 40

func barWithTabs(count int) *Bar {
	b := New()
	for i := range count {
		b.Add(editor.New(fmt.Sprintf("file%02d.go", i), "", config.Default().ResolvedSettings(), nil))
	}
	return b
}

func wheel(button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{Button: button, Action: tea.MouseActionPress}
}

func TestActiveTabIsKeptInView(t *testing.T) {
	b := barWithTabs(10)
	if view := ansi.Strip(b.View(barWidth)); !strings.Contains(view, "file09.go") {
		t.Fatalf("the newest, active tab should be visible: %q", view)
	}
}

func TestWheelScrollsByColumnsNotWholeTabs(t *testing.T) {
	b := barWithTabs(10)
	before := ansi.Strip(b.View(barWidth))
	b.Mouse(wheel(tea.MouseButtonWheelUp), 0)
	after := ansi.Strip(b.View(barWidth))
	if shift := strings.Index(after, "file09.go") - strings.Index(before, "file09.go"); shift != scrollColumns {
		t.Fatalf("one wheel step should shift %d columns, shifted %d:\n%q\n%q", scrollColumns, shift, before, after)
	}
	b.Mouse(wheel(tea.MouseButtonWheelRight), 0)
	if ansi.Strip(b.View(barWidth)) != before {
		t.Fatal("horizontal wheel should scroll back")
	}
}

func TestScrollStopsAtTheEdges(t *testing.T) {
	b := barWithTabs(10)
	for range 200 {
		b.Mouse(wheel(tea.MouseButtonWheelUp), 0)
	}
	if view := ansi.Strip(b.View(barWidth)); !strings.Contains(view, "file00.go") || len([]rune(view)) != barWidth {
		t.Fatalf("scrolling far left should stop at the first tab: %q", view)
	}
}

func newEditor(name string) *editor.Model {
	return editor.New(name, "", config.Default().ResolvedSettings(), nil)
}

func TestPreviewTabIsReplacedUntilPinned(t *testing.T) {
	b := barWithTabs(1)
	first := newEditor("a.go")
	if replaced := b.AddPreview(first); replaced != nil || !b.IsPreview(b.Active) {
		t.Fatal("the first preview opens a new tab")
	}
	if !strings.Contains(b.Label(b.Active), icons.UI().PreviewTab) || strings.Contains(b.Label(0), icons.UI().PreviewTab) {
		t.Fatal("only the preview tab shows the preview icon")
	}
	if replaced := b.AddPreview(newEditor("b.go")); replaced != first || len(b.Editors) != 2 {
		t.Fatalf("the next preview replaces it, %d tabs", len(b.Editors))
	}
	b.Pin(b.Active)
	b.AddPreview(newEditor("c.go"))
	if len(b.Editors) != 3 {
		t.Fatal("after pinning, a new preview gets its own tab")
	}
}

func TestPreviewIndexFollowsClosedTabs(t *testing.T) {
	b := barWithTabs(2)
	b.AddPreview(newEditor("p.go"))
	b.Remove(0)
	if !b.IsPreview(1) || filepath.Base(b.Editors[1].Path) != "p.go" {
		t.Fatal("closing a tab before the preview keeps the preview marked")
	}
	b.Remove(1)
	if b.IsPreview(0) {
		t.Fatal("closing the preview clears it")
	}
}

func TestTabShowsErrorAndWarningCountsApart(t *testing.T) {
	b := barWithTabs(1)
	e := b.Editors[0]
	e.Diags = []editor.Diag{{Severity: editor.SevWarning}, {Severity: editor.SevWarning}}
	if label := ansi.Strip(b.Label(0)); !strings.Contains(label, "file00.go "+icons.Label(icons.UI().Warnings, "2")) {
		t.Fatalf("warnings: %q", label)
	}
	e.Diags = append(e.Diags, editor.Diag{Severity: editor.SevError})
	if label := ansi.Strip(b.Label(0)); !strings.Contains(label, icons.Label(icons.UI().Errors, "1")+" "+icons.Label(icons.UI().Warnings, "2")) {
		t.Fatalf("errors and warnings each show their own count: %q", label)
	}
}

func TestProblemBadgeKeepsClearOfTheNameMarkAndClose(t *testing.T) {
	b := barWithTabs(1)
	e := b.Editors[0]
	e.Buf.Insert("x")
	e.Diags = []editor.Diag{{Severity: editor.SevError}}
	label := ansi.Strip(b.Label(0))
	want := "file00.go" + editor.UnsavedMark(true) + " " + icons.Label(icons.UI().Errors, "1") + "  " + icons.UI().TabClose
	if !strings.Contains(label, want) {
		t.Fatalf("label %q, want %q", label, want)
	}
}

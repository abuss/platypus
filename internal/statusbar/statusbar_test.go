package statusbar

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"platypus/config"
	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/theme"
)

const width = 40

func TestLeftAndRightSegmentsWithClickableActions(t *testing.T) {
	var bar Bar
	sources := map[string]Source{
		"name":  func() Segment { return Plain("main.go") },
		"lines": func() Segment { return Clickable("LF", "toggle", theme.StatusMuted) },
		"empty": func() Segment { return Segment{} },
	}
	line := ansi.Strip(bar.View(width, config.StatusBar{Left: []string{"name", "empty"}, Right: []string{"lines", "unknown"}}, sources))
	if len([]rune(line)) != width || !strings.HasPrefix(strings.TrimSpace(line), "main.go") || !strings.HasSuffix(strings.TrimSpace(line), "LF") {
		t.Fatalf("line %q", line)
	}
	if got := bar.ActionAt(strings.Index(line, "LF")); got != "toggle" {
		t.Fatalf("action at LF %q", got)
	}
	if got := bar.ActionAt(strings.Index(line, "main.go")); got != "" {
		t.Fatalf("plain text should not be clickable, got %q", got)
	}
}

func TestOnlyNonZeroProblemCountsShowInTheirColor(t *testing.T) {
	e := editor.New("x.go", "abc\n", config.Default().ResolvedSettings(), nil)
	e.Diags = []editor.Diag{{Row: 0, Start: 0, End: 1, Severity: editor.SevError}, {Row: 0, Start: 2, End: 3, Severity: editor.SevError}}
	segment := Diagnostics(e)
	if len(segment.Parts) != 1 || segment.Parts[0].Color != theme.ErrorFg || segment.Parts[0].Action != nextErrorAction || strings.Contains(segment.Text, icons.UI().Warnings) {
		t.Fatalf("parts %+v", segment.Parts)
	}
	if segment.HoverIcon != icons.UI().Jump {
		t.Fatal("hovering the counts should hint that clicking jumps")
	}
	if !strings.HasSuffix(segment.Text, " 1/2") {
		t.Fatalf("cursor on the first error should read 1/2, got %q", segment.Text)
	}
}

func TestHoveringPathOrBranchSwapsItsIconForCopy(t *testing.T) {
	e := editor.New("x.go", "a\n", config.Default().ResolvedSettings(), nil)
	for name, segment := range map[string]Segment{"file": File(e, "x.go"), "branch": Branch("main", 0, 0, 0)} {
		var bar Bar
		sources := map[string]Source{name: func() Segment { return segment }}
		layout := config.StatusBar{Left: []string{name}}
		if line := bar.View(width, layout, sources); strings.Contains(line, icons.UI().Copy) {
			t.Fatalf("%s: copy icon before hovering", name)
		}
		bar.Hover(padding + 2)
		line := bar.View(width, layout, sources)
		if !strings.Contains(line, icons.UI().Copy) || bar.ActionAt(padding+2) == "" {
			t.Fatalf("%s: hover should show copy and be clickable: %q", name, line)
		}
	}
}

func TestSegmentsAreSeparatedAndClicksStillLandOnTheRightOne(t *testing.T) {
	var bar Bar
	sources := map[string]Source{
		"a": func() Segment { return Clickable("aaa", "first", theme.StatusMuted) },
		"b": func() Segment { return Clickable("bbb", "second", theme.StatusMuted) },
	}
	line := ansi.Strip(bar.View(width, config.StatusBar{Left: []string{"a", "b"}}, sources))
	if strings.Count(line, icons.UI().Separator) != 1 {
		t.Fatalf("want one separator between two segments: %q", line)
	}
	if got := bar.ActionAt(len([]rune(line[:strings.Index(line, "bbb")]))); got != "second" {
		t.Fatalf("click on bbb ran %q", got)
	}
}

func TestBranchShowsOnlyNonZeroCounts(t *testing.T) {
	ui := icons.UI()
	cases := map[string][4]int{
		"main": {0, 0, 0},
		"main " + ui.Ahead + " 2 " + ui.Changed + " 4": {2, 0, 4},
		"main " + ui.Behind + " 1":                     {0, 1, 0},
	}
	for want, c := range cases {
		if got := Branch("main", c[0], c[1], c[2]).Text; got != icons.Label(ui.Branch, want) {
			t.Errorf("got %q, want %q", got, icons.Label(ui.Branch, want))
		}
	}
}

func TestHoverUnderlinesOnlyTheName(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	body := Branch("main", 2, 0, 4).body(0, noHover, true)
	if !strings.Contains(body, "\x1b[4") && !strings.Contains(body, ";4m") && !strings.Contains(body, ";4;") {
		t.Fatal("the name should be underlined")
	}
	for _, text := range []string{icons.UI().Ahead, icons.UI().Copy} {
		if underlined(body, strings.Index(body, text)) {
			t.Errorf("%q should not be underlined", text)
		}
	}
}

func underlined(s string, at int) bool {
	start := strings.LastIndex(s[:at], "\x1b[")
	if start < 0 {
		return false
	}
	params := s[start+2 : start+strings.Index(s[start:], "m")]
	return slices.Contains(strings.Split(params, ";"), "4")
}

func TestGitCountsUseGitColors(t *testing.T) {
	modified, _ := theme.GitStatus("modified")
	parts := Branch("main", 0, 0, 3).Parts
	if last := parts[len(parts)-1]; last.Color != modified.GetForeground() {
		t.Fatalf("changed count color %v, want the modified color", last.Color)
	}
}

func TestHoveredServerShowsItsDotNotRawColourCodes(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	layout := config.StatusBar{Right: []string{"lsp"}}
	sources := map[string]Source{"lsp": func() Segment { return Server(icons.UI().Running, theme.Success) }}
	var bar Bar
	width := 30
	bar.Hover(width - 2)
	line := ansi.Strip(bar.View(width, layout, sources))
	if !strings.Contains(line, "LSP "+icons.UI().Running) || strings.Contains(line, "[38") {
		t.Fatalf("hovered server item %q", line)
	}
	if _, clickable := bar.SpanOf(serverAction); !clickable {
		t.Fatal("the server item should be clickable")
	}
}

func TestErrorAndWarningCountsAreSeparateButtons(t *testing.T) {
	e := editor.New("x.go", "abc\n", config.Default().ResolvedSettings(), nil)
	e.Diags = []editor.Diag{{Row: 0, Start: 0, End: 1, Severity: editor.SevError}, {Row: 0, Start: 2, End: 3, Severity: editor.SevWarning}}
	var bar Bar
	line := ansi.Strip(bar.View(40, config.StatusBar{Left: []string{"diagnostics"}}, map[string]Source{"diagnostics": func() Segment { return Diagnostics(e) }}))
	for glyph, want := range map[string]string{icons.UI().Errors: nextErrorAction, icons.UI().Warnings: nextWarningAction} {
		x := len([]rune(line[:strings.Index(line, glyph)]))
		if got := bar.ActionAt(x); got != want {
			t.Errorf("clicking %q runs %q, want %q", glyph, got, want)
		}
	}
}

func TestProblemPositionKeepsItsWidthAsItCounts(t *testing.T) {
	if got := problemCount(1, 12); got != "01/12" {
		t.Fatalf("%q", got)
	}
	if got := problemCount(0, 12); got != "12" {
		t.Fatalf("%q", got)
	}
}

func TestHoveringTheServerUnderlinesOnlyItsLabel(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	body := Server(icons.UI().Running, theme.Success).body(0, noHover, true)
	if !underlined(body, strings.Index(body, "P")) {
		t.Fatal("the LSP label should be underlined")
	}
	if dot := strings.Index(body, icons.UI().Running); underlined(body, dot) || underlined(body, dot-1) {
		t.Fatalf("the dot and the space before it should not be underlined: %q", body)
	}
}

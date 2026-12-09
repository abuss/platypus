package statusbar

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/icons"
)

var crowded = config.StatusBar{
	Left:  []string{"file", "cursor", "diagnostics", "message"},
	Right: []string{"gitBranch", "language", "lsp"},
	Drop:  []string{"message", "language", "lsp", "cursor", "gitBranch", "file", "diagnostics"},
}

func crowdedSources() map[string]Source {
	e := editor.New("/repo/internal/statusbar/segments.go", "abc\n", config.Default().ResolvedSettings(), nil)
	e.Diags = []editor.Diag{{Row: 0, Start: 0, End: 1, Severity: editor.SevError}}
	return map[string]Source{
		"file":        func() Segment { return File(e, "internal/statusbar/segments.go") },
		"cursor":      func() Segment { return Plain("Ln 93, Col 37") },
		"diagnostics": func() Segment { return Diagnostics(e) },
		"message":     func() Segment { return Message("gopls installed and started for this workspace") },
		"gitBranch":   func() Segment { return Branch("feature/footer-that-fits-any-width", 2, 0, 4) },
		"language":    func() Segment { return Plain("Go") },
		"lsp":         func() Segment { return Plain("gopls ●") },
	}
}

func footerAt(width int) string {
	var bar Bar
	return ansi.Strip(bar.View(width, crowded, crowdedSources()))
}

func TestWideFooterShowsEverythingWhole(t *testing.T) {
	line := footerAt(220)
	for _, want := range []string{"internal/statusbar/segments.go", "Ln 93, Col 37", "gopls installed and started for this workspace", "feature/footer-that-fits-any-width", "Go", "gopls ●"} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %q in %q", want, line)
		}
	}
}

func TestFooterAlwaysFitsAndGivesWayInDropOrder(t *testing.T) {
	cases := []struct {
		width         int
		shown, hidden []string
	}{
		{140, []string{"internal/statusbar/segments.go", "Ln 93, Col 37", "gopls installe…", "feature/footer-that-fits-any-width ↑ 2 ● 4", " Go ", "gopls ●"}, nil},
		{120, []string{"internal/statusbar/segments.go", "Ln 93, Col 37", "feature/footer-that-fits-any-width ↑ 2 ● 4", "gopls ●"}, []string{"gopls installed", " Go "}},
		{80, []string{"internal/statusbar/segments.go", icons.UI().Errors + " 1", "feature/footer", "…"}, []string{"Ln 93", "gopls ●"}},
		{60, []string{"internal/statusbar/segments.go", icons.UI().Errors + " 1", "feature"}, nil},
		{40, []string{"segments.go", icons.UI().Errors + " 1"}, []string{"feature"}},
		{25, []string{"segments.go"}, nil},
	}
	for _, c := range cases {
		line := footerAt(c.width)
		if got := lipgloss.Width(line); got != c.width {
			t.Errorf("%d cols: footer is %d wide: %q", c.width, got, line)
		}
		for _, want := range c.shown {
			if !strings.Contains(line, want) {
				t.Errorf("%d cols: missing %q in %q", c.width, want, line)
			}
		}
		for _, gone := range c.hidden {
			if strings.Contains(line, gone) {
				t.Errorf("%d cols: %q should have given way in %q", c.width, gone, line)
			}
		}
	}
}

func TestBreadcrumbSurvivesNarrowTerminal(t *testing.T) {
	e := editor.New("/repo/src/app.rs", strings.Repeat("fn f() {}\n", 20), config.Default().ResolvedSettings(), nil)
	e.Scopes = []editor.Scope{
		{Name: "mod", FirstRow: 0, LastRow: 19},
		{Name: "Server", FirstRow: 4, LastRow: 15},
		{Name: "Start", FirstRow: 6, LastRow: 12},
		{Name: "handle_command", FirstRow: 8, LastRow: 10},
	}
	e.Buf.MoveTo(buffer.Pos{Row: 9, Col: 3}, false)
	layout := config.StatusBar{
		Left:   []string{"mode"},
		Center: []string{"breadcrumb"},
		Right:  []string{"cursor"},
		Drop:   []string{"breadcrumb", "mode", "cursor"},
	}
	footer := func(width int) string {
		var bar Bar
		sources := map[string]Source{
			"mode":       func() Segment { return Message("Action") },
			"breadcrumb": func() Segment { return Breadcrumb(e, "repo/src/app.rs") },
			"cursor":     func() Segment { return Plain("9:3") },
		}
		return ansi.Strip(bar.View(width, layout, sources))
	}

	wide := footer(140)
	for _, want := range []string{"src", "app.rs", "Server", "Start", "handle_command"} {
		if !strings.Contains(wide, want) {
			t.Errorf("breadcrumb %q lacks %q", wide, want)
		}
	}
	if strings.Contains(wide, "mod") || strings.Contains(wide, "repo") {
		t.Errorf("breadcrumb should show only 2 path segments and the 3 innermost symbols: %q", wide)
	}

	narrow := footer(40)
	if got := lipgloss.Width(narrow); got != 40 {
		t.Errorf("breadcrumb should shrink to fit 40 cols, got %d: %q", got, narrow)
	}
	if !strings.Contains(narrow, "handle_command") {
		t.Errorf("the deepest symbol must survive a narrow terminal: %q", narrow)
	}
	if strings.Contains(narrow, "src") {
		t.Errorf("narrow terminals clip the breadcrumb from the head: %q", narrow)
	}
}

func TestNoDividerDanglesAtTheEdges(t *testing.T) {
	for _, width := range []int{120, 80, 50, 30} {
		line, sep := strings.TrimSpace(footerAt(width)), icons.UI().Separator
		if strings.HasPrefix(line, sep) || strings.HasSuffix(line, sep) || strings.Contains(line, sep+"  ") || strings.Contains(line, "  "+sep) {
			t.Errorf("%d cols: divider at an edge: %q", width, line)
		}
	}
}

func TestPathShortensButTheFileNameStays(t *testing.T) {
	e := editor.New("/repo/a/b/c/d.go", "x\n", config.Default().ResolvedSettings(), nil)
	sources := map[string]Source{"file": func() Segment { return File(e, "a/b/c/d.go") }}
	layout := config.StatusBar{Left: []string{"file"}, Drop: []string{"file"}}
	var forms []string
	for width := 30; width >= 4; width-- {
		var bar Bar
		form := strings.TrimSpace(ansi.Strip(bar.View(width, layout, sources)))
		if len(forms) == 0 || forms[len(forms)-1] != form {
			forms = append(forms, form)
		}
	}
	glyph := icons.For("d.go", false, false).Glyph
	want := []string{glyph + " a/b/c/d.go", glyph + " a/…/d.go", glyph + " d.go"}
	if !slices.Equal(forms[:3], want) || !strings.HasPrefix(forms[len(forms)-1], glyph) {
		t.Fatalf("forms %q, want %q then cut only at the screen edge", forms, want)
	}
}

func TestSymbolNamesTheScopeAroundTheCursor(t *testing.T) {
	e := editor.New("/repo/a.go", "a\nb\nc\n", config.Default().ResolvedSettings(), nil)
	e.Scopes = []editor.Scope{{Name: "spawnPingWorker", FirstRow: 1, LastRow: 2}}
	if got := Symbol(e).Text; got != "" {
		t.Fatalf("outside any scope: %q", got)
	}
	e.Buf.Cursor.Row = 1
	if got := Symbol(e).Text; got != icons.Label(icons.UI().Symbol, "spawnPingWorker") {
		t.Fatalf("inside: %q", got)
	}
}

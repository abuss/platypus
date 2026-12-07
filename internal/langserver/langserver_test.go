package langserver

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/lsp"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

func goEditor() *editor.Model {
	return editor.New("x.go", "package x\n", config.Default().ResolvedSettings(), nil)
}

func TestLabelShowsTheServerState(t *testing.T) {
	s, e := New("."), goEditor()
	cases := map[status]struct {
		text  string
		color lipgloss.TerminalColor
	}{running: {icons.UI().Running, theme.Success}, unavailable: {icons.UI().Running, theme.ErrorFg}, notStarted: {"", nil}}
	for state, want := range cases {
		s.servers[keyOf(s, e)] = server{status: state}
		if text, color := s.State(e); text != want.text || color != want.color {
			t.Errorf("status %d: %q %v, want %q %v", state, text, color, want.text, want.color)
		}
	}
}

func TestNameIsTheServerCommand(t *testing.T) {
	s, e := New("."), goEditor()
	if got := s.Name(e); got != "gopls" {
		t.Fatalf("name %q", got)
	}
}

func TestSpinnerAnimatesWhileTheServerStarts(t *testing.T) {
	s, e := New("."), goEditor()
	s.servers[keyOf(s, e)] = server{status: starting}
	first, _ := s.State(e)
	s.Update(s.spinner.Tick(), nil, nil)
	if next, _ := s.State(e); next == first || next == "" {
		t.Fatalf("spinner should animate: %q -> %q", first, next)
	}
}

func TestPopupNeverCoversTheAnchorLineOrBars(t *testing.T) {
	const width, height, top = 100, 24, 1
	bottom := height - 2
	rows := make([]string, height)
	for i := range rows {
		rows[i] = strings.Repeat(".", width)
	}
	screen := strings.Join(rows, "\n")
	popup := New(".").renderPopup(strings.Repeat("line of docs\n\n", 12))
	for _, anchor := range []int{2, 10, 21} {
		lines := strings.Split(ansi.Strip(ui.PlaceNear(screen, popup, 40, anchor, width, top, bottom)), "\n")
		if strings.ContainsAny(string([]rune(lines[anchor])[40:]), "│╭╰─") {
			t.Errorf("anchor %d covered: %q", anchor, lines[anchor])
		}
		if lines[0] != rows[0] || lines[height-1] != rows[height-1] {
			t.Errorf("anchor %d: bars covered", anchor)
		}
		joined := strings.Join(lines, "\n")
		if strings.Count(joined, "╭") != 1 || strings.Count(joined, "╰") != 1 {
			t.Errorf("anchor %d: popup frame incomplete", anchor)
		}
	}
}

func TestHoverLinksShowOnlyTheirText(t *testing.T) {
	box := ansi.Strip(New(".").renderPopup("See [https://example.com/x](https://example.com/x) and [Open](file:///a/b.go#1,2)."))
	if strings.Count(box, "https://example.com/x") != 1 || strings.Contains(box, "file://") {
		t.Fatalf("links:\n%s", box)
	}
}

func TestHoverPopupIsCompact(t *testing.T) {
	box := ansi.Strip(New(".").renderPopup("```go\nfunc Println(a ...any)\n```\n\n---\n\n### Details\n\nPrints things."))
	lines := strings.Split(box, "\n")
	if strings.TrimSpace(strings.Trim(lines[1], "│")) == "" {
		t.Fatalf("first content row should not be blank:\n%s", box)
	}
	if strings.Contains(box, "---") || strings.Contains(box, "###") {
		t.Fatalf("markdown syntax leaked into the popup:\n%s", box)
	}
	if !strings.Contains(box, "func Println(a ...any)") || !strings.Contains(box, "Prints things.") {
		t.Fatalf("content missing:\n%s", box)
	}
}

func missingServer(install ...string) lsp.Server {
	return lsp.Server{ID: "fake", Cmd: []string{"platypus-test-no-such-server"}, Install: install}
}

func TestMissingServerOffersInstallOnlyWhenItKnowsHow(t *testing.T) {
	s := New(".")
	if cmd := s.start(missingServer()); cmd != nil {
		t.Fatal("no install command, nothing to offer")
	}
	_, effect, _ := s.Update(s.start(missingServer("true"))(), nil, nil)
	if effect.Missing == nil || effect.Missing.ID != "fake" {
		t.Fatalf("effect %+v", effect)
	}
}

func TestInstallReportsFailureAndMissingPath(t *testing.T) {
	cases := map[string][]string{
		"installing platypus-test-no-such-server failed: boom":              {"sh", "-c", "echo boom; exit 1"},
		"platypus-test-no-such-server installed, but it isn't on your PATH": {"true"},
	}
	for want, install := range cases {
		s := New(".")
		srv := missingServer(install...)
		var installed tea.Msg
		for _, c := range s.Install(srv)().(tea.BatchMsg) {
			if msg, ok := c().(installedMsg); ok {
				installed = msg
			}
		}
		_, effect, _ := s.Update(installed, nil, nil)
		if effect.Status != want || s.servers[srv.Key()].status != unavailable {
			t.Errorf("got %q status %d, want %q", effect.Status, s.servers[srv.Key()].status, want)
		}
	}
}

func TestHoveringAProblemShowsItsMessageEvenWithoutDocs(t *testing.T) {
	s, e := New("."), goEditor()
	e.Diags = []editor.Diag{{Row: 0, Start: 8, End: 9, Severity: editor.SevError, Message: "Cannot find name 'process'."}}
	s.HoverAt(e, buffer.Pos{Row: 0, Col: 8}, 0, 0, 0)
	s.Update(HoverMsg{requestID: s.hover.requestID}, nil, e)
	if !strings.Contains(ansi.Strip(s.hover.popup), "Cannot find name 'process'.") {
		t.Fatalf("popup %q", ansi.Strip(s.hover.popup))
	}
	s.HoverAt(e, buffer.Pos{Row: 0, Col: 2}, 0, 0, 0)
	s.Update(HoverMsg{requestID: s.hover.requestID}, nil, e)
	if s.HasPopup() {
		t.Fatal("no problem and no docs under the mouse, no popup")
	}
}

func TestMissingServerIsMarkedInTheErrorColor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	s, e := New("."), goEditor()
	s.servers[keyOf(s, e)] = server{status: unavailable}
	if _, color := s.State(e); color != theme.ErrorFg {
		t.Fatalf("%v should be the error color", color)
	}
	if !s.Missing(e) {
		t.Fatal("gopls has an install command, so it should count as installable-missing")
	}
}

func TestServerInstalledLaterIsPickedUp(t *testing.T) {
	lsp.Configure(config.Languages{
		Servers:    map[string][]string{"fake": {"true"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	})
	defer lsp.Configure(config.Default().Languages)
	s := New(".")
	e := editor.New("x.zz", "x\n", config.Default().ResolvedSettings(), nil)
	s.servers[keyOf(s, e)] = server{status: unavailable}
	if cmd := s.Opened(e); cmd == nil || s.servers[keyOf(s, e)].status != starting {
		t.Fatalf("a server that is now on PATH should start, status %d", s.servers[keyOf(s, e)].status)
	}
	s.servers[keyOf(s, e)] = server{status: unavailable}
	if cmd := s.Retry(e); cmd == nil || s.servers[keyOf(s, e)].status != starting {
		t.Fatal("Retry should start a server that has appeared since")
	}
}

func TestRetryWithoutAnEditorDoesNothing(t *testing.T) {
	if New(".").Retry(nil) != nil {
		t.Fatal("no editor, nothing to retry")
	}
}

func fakeServerEditor(t *testing.T) *editor.Model {
	lsp.Configure(config.Languages{
		Servers:    map[string][]string{"fake": {"true"}},
		Install:    map[string][]string{"fake": {"true"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	})
	t.Cleanup(func() { lsp.Configure(config.Default().Languages) })
	return editor.New("x.zz", "x\n", config.Default().ResolvedSettings(), nil)
}

func TestServerThatFailsToStartIsNotMistakenForMissing(t *testing.T) {
	s, e := New("."), fakeServerEditor(t)
	srv, _ := s.serverFor(e)
	_, effect, _ := s.Update(startedMsg{srv: srv, err: errors.New("could not find tsserver")}, nil, e)
	if s.Missing(e) {
		t.Fatal("an installed server that crashed is not missing")
	}
	if failure, failed := s.Failure(e); !failed || failure != "could not find tsserver" {
		t.Fatalf("failure %q %v", failure, failed)
	}
	if effect.Status != "" {
		t.Fatalf("the footer should not spell out the error: %q", effect.Status)
	}
	if text, _ := s.State(e); text == "" || s.Opened(e) != nil || s.Retry(e) != nil {
		t.Fatal("a failed server shows in the footer and is only restarted on request")
	}
	if s.Restart(e) == nil || s.servers[keyOf(s, e)].status != starting {
		t.Fatal("Restart should start it again")
	}
}

func serverWith(t *testing.T, primary, fallback []string) *editor.Model {
	lsp.Configure(config.Languages{
		Servers:    map[string][]string{"fake": primary},
		Fallback:   map[string][]string{"fake": fallback},
		Install:    map[string][]string{"fake": {"true"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	})
	t.Cleanup(func() { lsp.Configure(config.Default().Languages) })
	return editor.New("x.zz", "x\n", config.Default().ResolvedSettings(), nil)
}

func runUntilSettled(t *testing.T, s *Session, cmd tea.Cmd) {
	t.Helper()
	for range 4 {
		msg := findStarted(cmd)
		if msg == nil {
			return
		}
		cmd, _, _ = s.Update(msg, nil, nil)
	}
}

func findStarted(cmd tea.Cmd) tea.Msg {
	if cmd == nil {
		return nil
	}
	switch msg := cmd().(type) {
	case startedMsg, missingMsg:
		return msg
	case tea.BatchMsg:
		for _, c := range msg {
			if found := findStarted(c); found != nil {
				return found
			}
		}
	}
	return nil
}

const crash = "echo boom >&2; exit 1"

func TestFallbackStartsWhenTheMainServerCrashes(t *testing.T) {
	e := serverWith(t, []string{"sh", "-c", crash}, []string{"false"})
	s := New(".")
	runUntilSettled(t, s, s.Opened(e))
	failure, failed := s.Failure(e)
	if !failed || !strings.Contains(failure, "sh:") || !strings.Contains(failure, "false:") {
		t.Fatalf("both attempts should be tried and reported, got %q (failed %v)", failure, failed)
	}
}

func TestFallbackIsUsedWhenTheMainServerIsNotInstalled(t *testing.T) {
	e := serverWith(t, []string{"platypus-test-no-such-server"}, []string{"sh", "-c", crash})
	s := New(".")
	runUntilSettled(t, s, s.Opened(e))
	if s.Missing(e) {
		t.Fatal("with a fallback available, nothing should be offered for install")
	}
	if _, failed := s.Failure(e); !failed {
		t.Fatal("the fallback should have been started (and here, failed)")
	}
}

func TestEachProjectGetsItsOwnServer(t *testing.T) {
	open := t.TempDir()
	for _, project := range []string{"api", "web"} {
		os.MkdirAll(filepath.Join(open, project), 0o755)
		os.WriteFile(filepath.Join(open, project, "package.json"), []byte("{}"), 0o644)
	}
	lsp.Configure(config.Languages{
		Servers:    map[string][]string{"fake": {"sh", "-c", "sleep 5"}},
		Roots:      map[string][]string{"fake": {"package.json"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	})
	t.Cleanup(func() { lsp.Configure(config.Default().Languages) })
	s := New(open)
	api := editor.New(filepath.Join(open, "api", "a.zz"), "x\n", config.Default().ResolvedSettings(), nil)
	web := editor.New(filepath.Join(open, "web", "b.zz"), "x\n", config.Default().ResolvedSettings(), nil)
	if s.Opened(api) == nil || s.Opened(web) == nil {
		t.Fatal("a file in a second project should start a second server")
	}
	apiServer, _ := s.serverFor(api)
	if apiServer.Root != filepath.Join(open, "api") {
		t.Fatalf("server root %s, want the api project", apiServer.Root)
	}
}

func keyOf(s *Session, e *editor.Model) string {
	srv, _ := s.serverFor(e)
	return srv.Key()
}

func TestSymbolsBecomeScopesOfTheirOwnFileOnly(t *testing.T) {
	mine := editor.New("/p/a.go", "x\n", config.Default().ResolvedSettings(), nil)
	other := editor.New("/p/b.go", "x\n", config.Default().ResolvedSettings(), nil)
	symbols := []lsp.Symbol{{Name: "main", Kind: "function", Span: lsp.Range{Start: lsp.Position{Line: 2}, End: lsp.Position{Line: 9}}}}
	New(".").Update(SymbolsMsg{"/p/a.go", symbols}, []*editor.Model{mine, other}, mine)
	if len(mine.Scopes) != 1 || mine.Scopes[0] != (editor.Scope{Name: "main", Kind: "function", FirstRow: 2, LastRow: 9}) || len(other.Scopes) != 0 {
		t.Fatalf("mine %+v other %+v", mine.Scopes, other.Scopes)
	}
}

func TestProblemsAreCountedPerFileTheServerReported(t *testing.T) {
	s := New(".")
	items := []lsp.Diagnostic{{Severity: 1}, {Severity: 1}, {Severity: 2}, {Severity: 4}}
	s.Update(DiagnosticsMsg{d: lsp.Diagnostics{Path: "/p/a.ts", Items: items}}, nil, nil)
	s.Update(DiagnosticsMsg{d: lsp.Diagnostics{Path: "/p/clean.ts"}}, nil, nil)
	problems := s.Problems()
	if problems["/p/a.ts"] != (editor.ProblemCount{Errors: 2, Warnings: 1}) {
		t.Fatalf("a.ts %+v", problems["/p/a.ts"])
	}
	if _, listed := problems["/p/clean.ts"]; listed {
		t.Fatal("a file without problems is not listed")
	}
}

func TestUnusedCodeCountsAsAWarningButOtherHintsDoNot(t *testing.T) {
	s := New(".")
	items := []lsp.Diagnostic{{Severity: 4, Tags: []int{lsp.TagUnnecessary}}, {Severity: 4}, {Severity: 3, Tags: []int{lsp.TagUnnecessary}}}
	s.Update(DiagnosticsMsg{d: lsp.Diagnostics{Path: "/p/a.ts", Items: items}}, nil, nil)
	if got := s.Problems()["/p/a.ts"]; got != (editor.ProblemCount{Warnings: 2}) {
		t.Fatalf("problems %+v", got)
	}
}

func TestClosedFilesKeepTheirLastProblems(t *testing.T) {
	s := New(".")
	open := editor.New("/p/a.ts", "x\n", config.Default().ResolvedSettings(), nil)
	report := func(items []lsp.Diagnostic, editors ...*editor.Model) {
		s.Update(DiagnosticsMsg{d: lsp.Diagnostics{Path: "/p/a.ts", Items: items}}, editors, nil)
	}
	report([]lsp.Diagnostic{{Severity: 1}}, open)
	report(nil)
	if s.Problems()["/p/a.ts"].Errors != 1 {
		t.Fatal("the server clearing a closed file should not wipe what was found")
	}
	report(nil, open)
	if _, listed := s.Problems()["/p/a.ts"]; listed {
		t.Fatal("an open file that the server clears has no problems")
	}
}

func TestCompletionsArriveAsAnEffectForTheirFile(t *testing.T) {
	s, e := New("."), goEditor()
	if cmd := s.Complete(e); cmd != nil {
		t.Fatal("no running server, no request")
	}
	items := []lsp.CompletionItem{{Label: "Println", Insert: "Println"}}
	_, effect, handled := s.Update(CompletionMsg{path: e.Path, items: items}, []*editor.Model{e}, e)
	if !handled || effect.Completions == nil || effect.Completions.Path != e.Path || effect.Completions.Items[0].Label != "Println" {
		t.Fatalf("effect %+v", effect)
	}
}

func TestResolvedCompletionArrivesAsAnEffect(t *testing.T) {
	s, e := New("."), goEditor()
	if cmd := s.Resolve(e, lsp.CompletionItem{Label: "x"}); cmd != nil {
		t.Fatal("no running server, no request")
	}
	item := lsp.CompletionItem{Label: "filter", Insert: "filter(${1:p})", Snippet: true}
	_, effect, _ := s.Update(ResolvedMsg{path: e.Path, item: item}, nil, e)
	if effect.Resolved == nil || effect.Resolved.Item.Insert != item.Insert || effect.Resolved.Path != e.Path {
		t.Fatalf("effect %+v", effect)
	}
}

func TestDescribeShowsSignatureThenDocumentation(t *testing.T) {
	s := New(".")
	got := ansi.Strip(s.Describe(lsp.CompletionItem{Label: "filter", Detail: "filter(predicate): T[]", Documentation: "Returns the **matching** elements."}, 80))
	signature, doc := strings.Index(got, "filter(predicate): T[]"), strings.Index(got, "Returns the matching elements.")
	if signature < 0 || doc < 0 || doc < signature {
		t.Fatalf("description %q", got)
	}
	if s.Describe(lsp.CompletionItem{Label: "x"}, 80) != "" {
		t.Fatal("nothing to say, no description")
	}
}

func TestDescribeWrapsToTheWidthItIsGiven(t *testing.T) {
	s := New(".")
	doc := strings.Repeat("Returns the elements that match the condition. ", 4)
	for _, width := range []int{40, 80} {
		lines := strings.Split(ansi.Strip(s.Describe(lsp.CompletionItem{Documentation: doc}, width)), "\n")
		for _, line := range lines {
			if ansi.StringWidth(line) > width-popupFrameInset {
				t.Fatalf("width %d: line %q too wide", width, line)
			}
		}
		if width == 40 && len(lines) < 4 {
			t.Fatalf("narrow docs wrap onto more lines: %q", lines)
		}
	}
}

func TestARunningServerCanBeRestarted(t *testing.T) {
	e := fakeServerEditor(t)
	s := New(".")
	client, _ := io.Pipe()
	s.servers[keyOf(s, e)] = server{status: running, client: lsp.NewClient(client, io.Discard)}
	s.synced[e] = e.Buf.Version
	if cmd := s.Restart(e); cmd == nil || s.servers[keyOf(s, e)].status != starting {
		t.Fatalf("restart should start the server again, status %d", s.servers[keyOf(s, e)].status)
	}
	if _, open := s.synced[e]; open {
		t.Fatal("the file should be opened again in the restarted server")
	}
}

func TestARestartedServerSaysSoOnceItIsBack(t *testing.T) {
	e := fakeServerEditor(t)
	s := New(".")
	pipe, _ := io.Pipe()
	s.servers[keyOf(s, e)] = server{status: running, name: "fake", client: lsp.NewClient(pipe, io.Discard)}
	s.Restart(e)
	srv, _ := s.serverFor(e)
	back := startedMsg{srv: srv, client: lsp.NewClient(pipe, io.Discard)}
	if _, effect, _ := s.Update(back, []*editor.Model{e}, e); effect.Restarted != "true" {
		t.Fatalf("restarted server named %q, want its command", effect.Restarted)
	}
	if _, effect, _ := s.Update(back, []*editor.Model{e}, e); effect.Restarted != "" {
		t.Fatal("only the first start after a restart counts as restarted")
	}
}

func TestARestartThatFailsSaysSo(t *testing.T) {
	e := fakeServerEditor(t)
	s := New(".")
	pipe, _ := io.Pipe()
	s.servers[keyOf(s, e)] = server{status: running, name: "fake", client: lsp.NewClient(pipe, io.Discard)}
	s.Restart(e)
	srv, _ := s.serverFor(e)
	crashed := startedMsg{srv: srv, err: errors.New("exit status 1")}
	if _, effect, _ := s.Update(crashed, []*editor.Model{e}, e); effect.RestartFailed != "true" || effect.Restarted != "" {
		t.Fatalf("a restart that cannot start should say it failed, got %+v", effect)
	}
}

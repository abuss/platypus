package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/completion"
	"platypus/internal/editor"
	"platypus/internal/langserver"
	"platypus/internal/lsp"
)

func suggest(m *Model, labels ...string) {
	items := make([]lsp.CompletionItem, len(labels))
	for i, l := range labels {
		items[i] = lsp.CompletionItem{Label: l, Kind: "field", Insert: l}
	}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: m.activeEditor().Path, Items: items}})
}

func afterFoo(t *testing.T) *Model {
	t.Helper()
	m := openA(t)
	m.activeEditor().GoTo(buffer.Pos{Col: len("hello foo")})
	suggest(m, "bar", "foobar", "football")
	return m
}

func TestChoosingASuggestionReplacesTheTypedPrefix(t *testing.T) {
	m := afterFoo(t)
	if view := ansi.Strip(m.View()); !strings.Contains(view, "foobar") || strings.Count(view, "field") != 2 {
		t.Fatalf("popup should list the matches only:\n%s", view)
	}
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	e := m.activeEditor()
	if line := string(e.Buf.Lines[0]); line != "hello football" || !e.Buf.Dirty || m.completion != nil {
		t.Fatalf("line %q dirty %v open %v", line, e.Buf.Dirty, m.completion != nil)
	}
}

func TestTypingNarrowsAndEscOrASpaceCloses(t *testing.T) {
	m := afterFoo(t)
	m.Update(key(tea.KeyRunes, 't'))
	if view := ansi.Strip(m.View()); !strings.Contains(view, "football") || strings.Contains(view, "foobar") {
		t.Fatalf("typing t should narrow to football:\n%s", view)
	}
	m.Update(key(tea.KeyEsc))
	if m.completion != nil || string(m.activeEditor().Buf.Lines[0]) != "hello foot" {
		t.Fatal("esc closes without changing the text")
	}
	m = afterFoo(t)
	m.Update(key(tea.KeySpace))
	if m.completion != nil {
		t.Fatal("leaving the word closes the list")
	}
}

func TestGoplsSuggestsAsYouType(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\t\n}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool { _, ok := msg.(langserver.DiagnosticsMsg); return ok })
	m.activeEditor().GoTo(buffer.Pos{Row: 5, Col: 1})
	for _, r := range "fmt.Pr" {
		m.Update(key(tea.KeyRunes, r))
	}
	_, cmd := m.Update(key(tea.KeyRunes, 'i'))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.CompletionMsg); return ok && m.completion != nil })
	if !strings.Contains(ansi.Strip(m.View()), "Println") {
		t.Fatalf("gopls should offer Println:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyTab))
	if line := strings.TrimSpace(string(m.activeEditor().Buf.Lines[5])); !strings.HasPrefix(line, "fmt.Print") {
		t.Fatalf("accepted line %q", line)
	}
}

func TestSnippetFillsTheCallAndTabWalksItsPlaceholders(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar(${1:n})", Snippet: true}}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: items}})
	m.Update(key(tea.KeyEnter))
	if line, selected := string(e.Buf.Lines[0]), e.Buf.SelectedText(); line != "hello foobar(n)" || selected != "n" {
		t.Fatalf("line %q selected %q", line, selected)
	}
	m.Update(key(tea.KeyRunes, 'x'))
	m.Update(key(tea.KeyTab))
	if line, cursor := string(e.Buf.Lines[0]), e.Buf.Cursor.Col; line != "hello foobar(x)" || cursor != len(line) {
		t.Fatalf("line %q cursor %d", line, cursor)
	}
	m.Update(key(tea.KeyTab))
	if line := string(e.Buf.Lines[0]); line == "hello foobar(x)" {
		t.Fatal("once the snippet is done, tab is an ordinary tab again")
	}
}

func TestResolvedSuggestionLandsOnlyIfNothingChangedMeanwhile(t *testing.T) {
	for _, typedMeanwhile := range []bool{false, true} {
		m := openA(t)
		e := m.activeEditor()
		e.GoTo(buffer.Pos{Col: len("hello foo")})
		m.pendingAccept = pendingAccept{path: e.Path, label: "foobar", start: buffer.Pos{Col: len("hello ")}, version: e.Buf.Version}
		if typedMeanwhile {
			m.Update(key(tea.KeyRunes, 'z'))
		}
		resolved := lsp.CompletionItem{Label: "foobar", Insert: "foobar(${1:n})", Snippet: true}
		m.applyLSPEffect(langserver.Effect{Resolved: &langserver.Resolved{Path: e.Path, Item: resolved}})
		got, want := string(e.Buf.Lines[0]), "hello foobar(n)"
		if typedMeanwhile {
			want = "hello fooz"
		}
		if got != want {
			t.Fatalf("typed meanwhile %v: line %q, want %q", typedMeanwhile, got, want)
		}
	}
}

func TestServerRangeDecidesWhatTheSuggestionReplaces(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Insert: "_foobar", From: &lsp.Position{Line: 0, Character: len("hello")}}}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: items}})
	m.Update(key(tea.KeyEnter))
	if line := string(e.Buf.Lines[0]); line != "hello_foobar" {
		t.Fatalf("line %q", line)
	}
}

func TestHighlightedSuggestionIsDescribedBesideTheList(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar", Detail: "foobar(): string"}, {Label: "football", Kind: "field", Insert: "football"}}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: items}})
	if view := ansi.Strip(m.View()); !strings.Contains(view, "foobar(): string") {
		t.Fatalf("the highlighted item's signature should show:\n%s", view)
	}
	m.Update(key(tea.KeyDown))
	described := lsp.CompletionItem{Label: "football", Kind: "field", Insert: "football", Detail: "football: game"}
	m.applyLSPEffect(langserver.Effect{Resolved: &langserver.Resolved{Path: e.Path, Item: described}})
	if view := ansi.Strip(m.View()); strings.Count(view, "football: game") != 1 || strings.Count(view, "foobar(): string") != 1 {
		t.Fatalf("details follow the highlight and fill in when they arrive:\n%s", view)
	}
}

func TestAReplyForAnotherSuggestionIsNotInserted(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	m.pendingAccept = pendingAccept{path: e.Path, label: "football", start: buffer.Pos{Col: len("hello ")}, version: e.Buf.Version}
	m.applyLSPEffect(langserver.Effect{Resolved: &langserver.Resolved{Path: e.Path, Item: lsp.CompletionItem{Label: "foobar", Insert: "foobar"}}})
	m.applyLSPEffect(langserver.Effect{Resolved: &langserver.Resolved{Path: e.Path, Item: lsp.CompletionItem{Label: "football", Insert: "football"}}})
	if line := string(e.Buf.Lines[0]); line != "hello football" {
		t.Fatalf("line %q", line)
	}
}

func TestTheDocsShowInFullBesideTheListAndCtrlSpaceHidesThem(t *testing.T) {
	m := openA(t)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	items := []lsp.CompletionItem{{Label: "foobar", Kind: "method", Insert: "foobar", Detail: "foobar(): string", Documentation: "Makes a foobar.\n\nMore detail here."}}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: items}})
	if view := ansi.Strip(m.View()); !strings.Contains(view, "Makes a foobar.") || !strings.Contains(view, "More detail here.") {
		t.Fatalf("all the docs at once:\n%s", view)
	}
	m.Update(key(tea.KeyCtrlAt))
	if view := ansi.Strip(m.View()); strings.Contains(view, "Makes a foobar.") || m.completion == nil {
		t.Fatalf("ctrl+space hides the docs and keeps the list open:\n%s", view)
	}
}

func TestTheListLinesUpWithTheWordBeingTyped(t *testing.T) {
	m := afterFoo(t)
	var word, label int
	for _, line := range strings.Split(ansi.Strip(m.View()), "\n") {
		if i := strings.Index(line, "hello foo"); i >= 0 {
			word = ansi.StringWidth(line[:i]) + len("hello ")
		}
		if i := strings.Index(line, "foobar"); i >= 0 && label == 0 {
			label = ansi.StringWidth(line[:i])
		}
	}
	if word == 0 || label != word {
		t.Fatalf("labels start at column %d, the word at %d:\n%s", label, word, ansi.Strip(m.View()))
	}
}

func TestDocsThatOnlyRepeatTheRowStayHidden(t *testing.T) {
	m := afterFoo(t)
	if view := ansi.Strip(m.View()); strings.Count(view, "╭") != 1 {
		t.Fatalf("one box, the list:\n%s", view)
	}
}

func TestPromiseSnippetExpandsToTheWholeBlock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("Promi\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m.Open(path)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("Promi")})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path}})
	if !strings.Contains(ansi.Strip(m.View()), "Promise  new Promise((resolve") {
		t.Fatalf("snippet should be offered:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyEnter))
	if got := e.Buf.String(); !strings.HasPrefix(got, "new Promise((resolve, reject) => {\n\t\n})") || e.Buf.SelectedText() != "resolve" {
		t.Fatalf("text %q selected %q", got, e.Buf.SelectedText())
	}
}

func TestTrySnippetKeepsTheLinesIndentation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("  try\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m.Open(path)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("  try")})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path}})
	m.Update(key(tea.KeyEnter))
	want := "  try {\n  \t\n  } catch (error) {\n  \t\n  } finally {\n  \t\n  }\n"
	if got := e.Buf.String(); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestSaveFormatsGoWithGoplsThenWrites(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte("package main\n\nfunc main() {\n}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool { _, ok := msg.(langserver.DiagnosticsMsg); return ok })
	m.activeEditor().GoTo(buffer.Pos{Row: 2, Col: 13})
	for _, r := range "\nx:=1;_=x" {
		if r == '\n' {
			m.Update(key(tea.KeyEnter))
			continue
		}
		m.Update(key(tea.KeyRunes, r))
	}
	_, cmd := m.Update(key(tea.KeyCtrlS))
	want := "package main\n\nfunc main() {\n\tx := 1\n\t_ = x\n}\n"
	drive(t, m, cmd, func(tea.Msg) bool { b, _ := os.ReadFile(path); return string(b) == want })
	if m.activeEditor().Buf.Dirty || m.activeEditor().Buf.String() != want {
		t.Fatalf("buffer %q", m.activeEditor().Buf.String())
	}
}

func TestPressingEnterFormatsTheFinishedLineInC(t *testing.T) {
	if _, err := exec.LookPath("clangd"); err != nil || testing.Short() {
		t.Skip("clangd not installed")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.c")
	os.WriteFile(path, []byte("int main() {\nint x=1;\n}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool { _, ok := msg.(langserver.DiagnosticsMsg); return ok })
	m.activeEditor().GoTo(buffer.Pos{Row: 1, Col: 8})
	_, cmd := m.Update(key(tea.KeyEnter))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.FormattedMsg); return ok })
	if got := m.activeEditor().Buf.String(); got != "int main() {\n  int x = 1;\n  \n}\n" {
		t.Fatalf("got %q", got)
	}
	if m.activeEditor().Buf.Cursor != (buffer.Pos{Row: 2, Col: 2}) {
		t.Fatalf("cursor %v", m.activeEditor().Buf.Cursor)
	}
}

func TestMembersAfterADotComeWithoutSnippetsAndSnippetsOtherwiseFollowTheServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("xs.\nfi\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m.Open(path)
	e := m.activeEditor()
	server := []lsp.CompletionItem{{Label: "filter", Kind: "method", Detail: "(method) Array.filter()"}}
	e.GoTo(buffer.Pos{Col: 3})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: server}})
	if m.completion == nil || m.completion.Chosen().Label != "filter" || strings.Contains(ansi.Strip(m.View()), "filter((item)") {
		t.Fatalf("after a dot only members:\n%s", ansi.Strip(m.View()))
	}
	if !strings.Contains(ansi.Strip(m.View()), "(method) Array.filter()") {
		t.Fatal("the chosen member is described")
	}
	m.completion = nil
	e.GoTo(buffer.Pos{Row: 1, Col: 2})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: server}})
	if m.completion.Chosen().Label != "filter" || !strings.Contains(ansi.Strip(m.View()), "filter((item)") {
		t.Fatalf("server items first, snippets after:\n%s", ansi.Strip(m.View()))
	}
}

func TestTheChosenItemIsPreviewedDimmedAfterTheCursor(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("xs.fi\n"), 0o644)
	m.Open(path)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: 5})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: []lsp.CompletionItem{{Label: "filter", Kind: "method", Insert: "filter"}}}})
	if !strings.Contains(ansi.Strip(m.View()), "xs.filter") {
		t.Fatalf("no preview:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyEsc))
	if strings.Contains(ansi.Strip(m.View()), "xs.filter") {
		t.Fatal("closing the list drops the preview")
	}
}

func typeIn(t *testing.T, name, content, typed string) *Model {
	t.Helper()
	m, dir, _ := setup(t)
	path := filepath.Join(dir, name)
	os.WriteFile(path, []byte(content), 0o644)
	m.Open(path)
	m.activeEditor().GoTo(buffer.Pos{Row: strings.Count(content, "\n")})
	for _, r := range typed {
		m.Update(key(tea.KeyRunes, r))
	}
	return m
}

func TestTypingAWordOpensTheListAndTabExpandsTheChosenSnippet(t *testing.T) {
	m := typeIn(t, "loop.ts", "\n", "for")
	if m.completion == nil || m.completion.Chosen().Label != "for" {
		t.Fatalf("the list opens on a word with its snippet first:\n%s", ansi.Strip(m.View()))
	}
	if !strings.Contains(ansi.Strip(m.View()), "for (let index = 0; index") {
		t.Fatalf("the chosen snippet is previewed dimmed:\n%s", ansi.Strip(m.View()))
	}
	m.Update(key(tea.KeyTab))
	e := m.activeEditor()
	if got := e.Buf.String(); got != "\nfor (let index = 0; index < array.length; index++) {\n\tconst element = array[index];\n\t\n}" || e.Buf.SelectedText() != "index" {
		t.Fatalf("got %q selected %q", got, e.Buf.SelectedText())
	}
	e.Buf.Insert("i")
	m.Update(key(tea.KeyTab))
	if got := e.Buf.String(); !strings.Contains(got, "for (let i = 0; i < array.length; i++)") || e.Buf.SelectedText() != "array" {
		t.Fatalf("tab copies the name to every place it repeats: %q selected %q", got, e.Buf.SelectedText())
	}
}

func TestWordsFromTheFileAreSuggestedWithoutALanguageServer(t *testing.T) {
	m := typeIn(t, "notes.txt", "the counterValue went up\n", "cou")
	if m.completion == nil || m.completion.Chosen().Label != "counterValue" {
		t.Fatalf("a word already in the file is offered:\n%s", ansi.Strip(m.View()))
	}
}

func TestLeavingTheWordClosesTheListAndItsPreview(t *testing.T) {
	m := typeIn(t, "loop.ts", "\n", "for (")
	if m.completion != nil || strings.Contains(ansi.Strip(m.View()), "let index") {
		t.Fatalf("no list or preview past the word:\n%s", ansi.Strip(m.View()))
	}
	e := m.activeEditor()
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: []lsp.CompletionItem{{Label: "for", Kind: "keyword"}}}})
	if m.completion != nil {
		t.Fatal("a late list for a word already left is ignored")
	}
}

func TestServerItemsJoinTheOpenListAheadOfLocalOnes(t *testing.T) {
	m := typeWith(t, func(s *config.Settings) { s.SuggestFileWords = completion.FileWordsAlways }, "a.ts", "const filtered = 1\n", "fil")
	e := m.activeEditor()
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: []lsp.CompletionItem{{Label: "filterItems", Kind: "function", Insert: "filterItems"}}}})
	view := ansi.Strip(m.View())
	if m.completion.Chosen().Label != "filterItems" || strings.Count(view, "filtered") != 2 {
		t.Fatalf("server first, the file's words still there:\n%s", view)
	}
}

func TestByDefaultTheFilesWordsOnlyStandInForTheServer(t *testing.T) {
	m := typeIn(t, "a.ts", "const filtered = 1\n", "fil")
	e := m.activeEditor()
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: []lsp.CompletionItem{{Label: "filterItems", Kind: "function", Insert: "filterItems"}}}})
	if view := ansi.Strip(m.View()); strings.Count(view, "filtered") != 1 {
		t.Fatalf("the server answered, so no file words:\n%s", view)
	}
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path}})
	if view := ansi.Strip(m.View()); strings.Count(view, "filtered") != 2 {
		t.Fatalf("the server had nothing, so the file's words:\n%s", view)
	}
}

func TestEnterOnAWordAlreadyCompleteStartsANewLine(t *testing.T) {
	m := typeIn(t, "notes.txt", "the counter\n", "counter")
	m.Update(key(tea.KeyEnter))
	if got := m.activeEditor().Buf.String(); got != "the counter\ncounter\n" || m.completion != nil {
		t.Fatalf("got %q", got)
	}
}

func TestTheListOpensOnWordsAndDotsButNotNumbersOrSpaces(t *testing.T) {
	e := editor.New("a.ts", "xs.\nco\n12\n", config.Default().Settings, nil)
	typed := func(row, col int, r rune) bool {
		e.GoTo(buffer.Pos{Row: row, Col: col})
		e.Buf.Insert(string(r))
		defer e.Buf.Undo()
		return completion.StartsCompletion(e, key(tea.KeyRunes, r), "typing")
	}
	if !typed(0, 3, 'f') || !typed(0, 2, '.') || !typed(1, 2, 'n') {
		t.Fatal("words and dots open the list")
	}
	if typed(1, 2, ' ') || typed(2, 2, '3') {
		t.Fatal("spaces and numbers do not")
	}
}

func withSettings(t *testing.T, change func(*config.Settings)) func(*Model) {
	t.Helper()
	return func(m *Model) {
		s := m.cfg.Settings
		change(&s)
		m.applySettings(s)
	}
}

func typeWith(t *testing.T, change func(*config.Settings), name, content, typed string) *Model {
	t.Helper()
	m, dir, _ := setup(t)
	withSettings(t, change)(m)
	path := filepath.Join(dir, name)
	os.WriteFile(path, []byte(content), 0o644)
	m.Open(path)
	m.activeEditor().GoTo(buffer.Pos{Row: strings.Count(content, "\n")})
	for _, r := range typed {
		m.Update(key(tea.KeyRunes, r))
	}
	return m
}

func TestTheSuggestionsSettingDecidesWhenTheListOpens(t *testing.T) {
	off := typeWith(t, func(s *config.Settings) { s.Suggestions = "off" }, "loop.ts", "\n", "for")
	if off.completion != nil {
		t.Fatal("off: typing opens nothing")
	}
	off.Update(key(tea.KeyCtrlAt))
	if off.completion == nil {
		t.Fatal("off: ctrl+space still opens the list")
	}
	if dot := typeWith(t, func(s *config.Settings) { s.Suggestions = "dot" }, "loop.ts", "\n", "for"); dot.completion != nil {
		t.Fatal("after a dot: a plain word opens nothing")
	}
	e := editor.New("a.ts", "xs.f\n", config.Default().Settings, nil)
	e.GoTo(buffer.Pos{Col: 4})
	if !completion.StartsCompletion(e, key(tea.KeyRunes, 'f'), "dot") || completion.StartsCompletion(e, key(tea.KeyRunes, 'f'), "off") {
		t.Fatal("after a dot: members still open the list; off: never")
	}
}

func TestEachPartOfSuggestionsCanBeTurnedOff(t *testing.T) {
	noWords := typeWith(t, func(s *config.Settings) { s.SuggestFileWords = completion.FileWordsOff }, "notes.txt", "the counterValue went up\n", "cou")
	if noWords.completion != nil {
		t.Fatal("no file words: nothing to suggest in a plain text file")
	}
	noPreview := typeWith(t, func(s *config.Settings) { s.SuggestionPreview = false }, "loop.ts", "\n", "for")
	if noPreview.completion == nil || noPreview.ghostText(noPreview.activeEditor()) != "" {
		t.Fatal("no preview: nothing dimmed after the cursor")
	}
	m := openA(t)
	withSettings(t, func(s *config.Settings) { s.SuggestionDocs = false })(m)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Col: len("hello foo")})
	m.applyLSPEffect(langserver.Effect{Completions: &langserver.Completions{Path: e.Path, Items: []lsp.CompletionItem{{Label: "foobar", Insert: "foobar", Documentation: "Makes a foobar."}}}})
	if strings.Contains(ansi.Strip(m.View()), "Makes a foobar.") {
		t.Fatal("no docs: no panel beside the list")
	}
	withSettings(t, func(s *config.Settings) { s.ArgumentHints = false })(m)
	m.applyLSPEffect(langserver.Effect{Signature: &langserver.Signature{Path: e.Path, Help: &lsp.Signature{Label: "greet(name string)"}}})
	if strings.Contains(ansi.Strip(m.View()), "greet(name string)") {
		t.Fatal("no argument hints")
	}
}

func TestLargeFilesSuggestOnlyWordsNearTheCursor(t *testing.T) {
	alwaysWords := func(s *config.Settings) { s.SuggestFileWords = completion.FileWordsAlways }
	content := "farawayword\n" + strings.Repeat("x\n", 30000) + "nearbyword\n"
	near := typeWith(t, alwaysWords, "notes.txt", content, "nea")
	if near.completion == nil || near.completion.Chosen().Label != "nearbyword" {
		t.Fatal("a word just above the cursor is still suggested")
	}
	far := typeWith(t, alwaysWords, "notes.txt", content, "far")
	if far.completion != nil && far.completion.Chosen().Label == "farawayword" {
		t.Fatal("a word thirty thousand lines away should not be scanned for")
	}
}

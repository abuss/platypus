package filetree

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"platypus/internal/git"
	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
	"regexp"

	"platypus/config"
	"platypus/internal/editor"

	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) string {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "src", "deep"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	for _, f := range []string{"b.go", "a.md", "src/main.go", ".env"} {
		os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644)
	}
	return dir
}

func names(m *Model) string {
	var out []string
	for _, n := range m.Nodes {
		out = append(out, strings.Repeat(">", n.Depth)+filepath.Base(n.Path))
	}
	return strings.Join(out, ",")
}

func TestListsDirsFirstAndHidesDotfiles(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	if got := names(m); got != "src,a.md,b.go" {
		t.Fatalf("got %s", got)
	}
}

func TestKeyboardExpandOpenCollapse(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.Key("enter")
	if got := names(m); got != "src,>deep,>main.go,a.md,b.go" {
		t.Fatalf("expand: %s", got)
	}
	m.Key("down")
	m.Key("down")
	if open := m.Key("enter"); filepath.Base(open) != "main.go" {
		t.Fatalf("open: %q", open)
	}
	m.Key("left")
	if m.Cursor != 0 {
		t.Fatalf("parent: cursor %d", m.Cursor)
	}
	m.Key("left")
	if got := names(m); got != "src,a.md,b.go" {
		t.Fatalf("collapse: %s", got)
	}
}

func TestAltEnterRerootsAtSelectedDir(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.Key("alt+enter")
	if m.Root != filepath.Join(dir, "src") {
		t.Fatalf("root is %s, want the selected src dir", m.Root)
	}
	if got := names(m); got != "deep,main.go" {
		t.Fatalf("after reroot: %s", got)
	}
}

func TestMouseRowsAndScroll(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	m.SetSize(30, 2)
	if m.NodeAt(0) != 0 || m.NodeAt(1) != 1 || m.NodeAt(9) != -1 || m.NodeAt(-1) != -1 {
		t.Fatal("NodeAt mapping")
	}
	m.Scroll(5)
	if m.FirstVisible != 1 {
		t.Fatalf("scroll clamp: top %d", m.FirstVisible)
	}
	if open := m.Activate(m.NodeAt(1)); filepath.Base(open) != "b.go" {
		t.Fatalf("click open: %q", open)
	}
	if v := m.View(true); !strings.Contains(v, "b.go") || strings.Contains(v, "src") {
		t.Fatalf("view should show scrolled rows:\n%s", v)
	}
}

func TestShowHiddenListsDotfiles(t *testing.T) {
	m := New(fixture(t), true, config.Default().Keymap.Tree)
	if got := names(m); got != ".git,src,.env,a.md,b.go" {
		t.Fatalf("got %s", got)
	}
}

func TestTreeKeysComeFromKeymap(t *testing.T) {
	m := New(fixture(t), false, map[string]string{"x": "down", "o": "toggleOrOpen"})
	m.SetSize(30, 10)
	m.Key("x")
	m.Key("down")
	if open := m.Key("o"); filepath.Base(open) != "a.md" {
		t.Fatalf("custom keys: opened %q", open)
	}
}

func TestPaging(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	m.SetSize(30, 2)
	m.Key("pgdown")
	if m.Cursor != 2 {
		t.Fatalf("pgdown cursor %d", m.Cursor)
	}
	m.Key("pgup")
	if m.Cursor != 0 {
		t.Fatalf("pgup cursor %d", m.Cursor)
	}
}

func TestLongNamesAreTruncated(t *testing.T) {
	if got := truncate("abcdefgh", 5); got != "abcd…" {
		t.Fatalf("got %q", got)
	}
	if truncate("abc", 0) != "" || truncate("abc", 5) != "abc" {
		t.Fatal("edge cases")
	}
}

func TestRightExpandsThenDoesNothingThenOpensFiles(t *testing.T) {
	m := New(fixture(t), false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.Key("right")
	m.Key("right")
	if got := names(m); got != "src,>deep,>main.go,a.md,b.go" {
		t.Fatalf("right twice should leave src expanded: %s", got)
	}
	m.Key("down")
	m.Key("down")
	if open := m.Key("right"); filepath.Base(open) != "main.go" {
		t.Fatalf("right on a file opens it, got %q", open)
	}
}

func TestGitStatusBadgesAndChangedFolders(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	plainFolder := m.row(0, false)
	if strings.Contains(strings.ToUpper(ansi.Strip(m.View(false))), strings.ToUpper(filepath.Base(dir))) {
		t.Fatal("the project name must not be shown")
	}
	m.SetGitStatuses(map[string]git.FileStatus{
		filepath.Join(dir, "a.md"):        git.Modified,
		filepath.Join(dir, "src", "x.go"): git.Untracked,
	})
	if row := m.row(1, false); !strings.HasSuffix(strings.TrimRight(ansi.Strip(row), " "), "M") {
		t.Fatalf("modified file needs an M badge: %q", ansi.Strip(row))
	}
	if m.row(0, false) == plainFolder {
		t.Fatal("folder containing changes should be colored")
	}
}

func TestRevealExpandsParentsAndSelects(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.Reveal(filepath.Join(dir, "src", "deep"))
	if names(m) != "src,>deep,>main.go,a.md,b.go" || m.CurrentPath() != filepath.Join(dir, "src", "deep") {
		t.Fatalf("tree %s current %s", names(m), m.CurrentPath())
	}
	if m.CursorRow() != 1 {
		t.Fatalf("cursor row %d", m.CursorRow())
	}
}

func TestIgnoredPathsAreHiddenUnlessShown(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetIgnored(map[string]bool{filepath.Join(dir, "b.go"): true})
	if names(m) != "src,a.md" {
		t.Fatalf("ignored file still listed: %s", names(m))
	}
	m.ShowIgnored = true
	m.Refresh()
	if names(m) != "src,a.md,b.go" {
		t.Fatalf("show ignored: %s", names(m))
	}
}

func TestHiddenAndIgnoredRowsAreDimmed(t *testing.T) {
	dir := fixture(t)
	m := New(dir, true, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.SetIgnored(map[string]bool{filepath.Join(dir, "b.go"): true})
	m.ShowIgnored = true
	m.Refresh()
	row := func(name string) string {
		for i, n := range m.Nodes {
			if filepath.Base(n.Path) == name {
				return m.row(i, false)
			}
		}
		t.Fatalf("%s not listed", name)
		return ""
	}
	if !hasItalic(row(".env")) || !hasItalic(row("b.go")) {
		t.Fatal("hidden and ignored files should be italic")
	}
	if hasItalic(row("a.md")) {
		t.Fatal("normal files are not dimmed")
	}
}

var sgr = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

func hasItalic(s string) bool {
	for _, match := range sgr.FindAllStringSubmatch(s, -1) {
		params := strings.Split(match[1], ";")
		for i := 0; i < len(params); i++ {
			if params[i] == "38" || params[i] == "48" {
				i += 4
				continue
			}
			if params[i] == "3" {
				return true
			}
		}
	}
	return false
}

func TestRefreshShowsNewFilesAndKeepsSelection(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.Reveal(filepath.Join(dir, "b.go"))
	os.WriteFile(filepath.Join(dir, "a0.txt"), []byte("x"), 0o644)
	m.Refresh()
	if got := names(m); got != "src,a.md,a0.txt,b.go" {
		t.Fatalf("got %s", got)
	}
	if filepath.Base(m.CurrentPath()) != "b.go" {
		t.Fatalf("selection moved to %s", m.CurrentPath())
	}
}

func TestFilesWithProblemsShowTheCountAndColourTheirFolders(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	plainFolder := m.row(0, false)
	m.SetGitStatuses(map[string]git.FileStatus{filepath.Join(dir, "b.go"): git.Modified})
	m.SetProblems(map[string]editor.ProblemCount{
		filepath.Join(dir, "b.go"):           {Errors: 2, Warnings: 1},
		filepath.Join(dir, "src", "main.go"): {Warnings: 1},
	})
	if row := strings.TrimRight(ansi.Strip(m.row(2, false)), " "); !strings.HasSuffix(row, icons.UI().Errors+" 2 "+icons.UI().Warnings+" 1 M") {
		t.Fatalf("b.go row %q should end with its error and warning counts then the git badge", row)
	}
	row := m.row(2, false)
	for _, part := range []string{
		ui.Count(icons.UI().Errors, "2", theme.ErrorFg, lipgloss.NewStyle()),
		ui.Count(icons.UI().Warnings, "1", theme.WarnFg, lipgloss.NewStyle()),
	} {
		if !strings.Contains(row, part) {
			t.Errorf("b.go row lacks the %q count in its own colour: %q", ansi.Strip(part), row)
		}
	}
	if gitColor, _ := theme.GitStatus(git.Modified.String()); !strings.Contains(row, lipgloss.NewStyle().Foreground(gitColor.GetForeground()).Render("M")) {
		t.Errorf("the git badge keeps its git colour: %q", row)
	}
	if m.row(0, false) == plainFolder {
		t.Fatal("a folder holding a file with problems should be coloured")
	}
	if strings.Contains(ansi.Strip(m.row(0, false)), "1") {
		t.Fatal("folders show colour only, no count")
	}
}

func TestCountsOnTheSelectedRowKeepTheSelectionBehindThem(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.SetProblems(map[string]editor.ProblemCount{filepath.Join(dir, "src"): {}, filepath.Join(dir, "a.md"): {Errors: 1}})
	m.Key("down")
	if row := m.row(1, true); !strings.Contains(row, ui.Count(icons.UI().Errors, "1", theme.ErrorFg, theme.TreeSel)) {
		t.Fatalf("selected row %q", row)
	}
}

func TestSetFilterShowsOnlyMatchesAndAncestors(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetSize(30, 10)
	m.Key("enter") // expand src
	full := names(m)
	if !strings.Contains(full, "main.go") {
		t.Fatalf("src not expanded: %s", full)
	}

	m.SetFilter("main")
	if m.Filter() != "main" {
		t.Fatal("Filter() should return current filter")
	}
	got := names(m)
	if !strings.Contains(got, "main.go") {
		t.Fatalf("filtered tree missing match: %s", got)
	}
	if strings.Contains(got, "a.md") || strings.Contains(got, "b.go") {
		t.Fatalf("filtered tree shows non-matching files: %s", got)
	}
	if !strings.Contains(got, "src") {
		t.Fatalf("filtered tree missing ancestor dir: %s", got)
	}

	m.SetFilter("")
	if names(m) != full {
		t.Fatalf("clearing filter should restore full tree, got %s", names(m))
	}
}

func TestSetFilterCaseInsensitive(t *testing.T) {
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.Key("enter") // expand src
	m.SetFilter("MAIN")
	got := names(m)
	if !strings.Contains(got, "main.go") {
		t.Fatalf("filter should be case-insensitive: %s", got)
	}
}

func TestSetFilterUnderlineAppearsInView(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	dir := fixture(t)
	m := New(dir, false, config.Default().Keymap.Tree)
	m.SetSize(40, 10)
	m.Key("enter") // expand src
	m.SetFilter("md")
	v := m.View(false)
	// The match "md" in "a.md" should appear underlined.
	if !hasUnderline(v) {
		t.Fatalf("filter match should be underlined in view:\n%s", ansi.Strip(v))
	}
}

func hasUnderline(s string) bool {
	for _, match := range sgr.FindAllStringSubmatch(s, -1) {
		for _, p := range strings.Split(match[1], ";") {
			if p == "4" {
				return true
			}
		}
	}
	return false
}

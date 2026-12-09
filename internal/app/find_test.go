package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/icons"
)

// findKeyBudget is three frames; the first letter on a preview also gathers its text once.
var findKeyBudget = raceSlowdown * sharedMachineSlowdown() * 50 * time.Millisecond

// sharedMachineSlowdown allows for CI runners, which share their CPU and run several times slower.
func sharedMachineSlowdown() time.Duration {
	if os.Getenv("CI") != "" {
		return 3
	}
	return 1
}

func writeCoverageJSON(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(`{"result":[`)
	for i := 0; b.Len() < 1800<<10; i++ {
		fmt.Fprintf(&b, `{"scriptId":"%d","url":"file:///src/module%d.js","functions":[{"functionName":"fn%d","ranges":[{"startOffset":0,"endOffset":%d,"count":1}],"isBlockCoverage":true}]},`, i, i, i, i*7)
	}
	b.WriteString(`{}]}`)
	path := filepath.Join(dir, "coverage.json")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func timeKey(m *Model, msg tea.KeyMsg) time.Duration {
	start := time.Now()
	m.Update(msg)
	m.View()
	return time.Since(start)
}

func TestRegexFindAndCaptureReplacement(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "text.txt")
	if err := os.WriteFile(path, []byte("cat 1\nhat 2\ncat 3"), 0o644); err != nil {
		t.Fatal(err)
	}
	deliver(m, m.Open(path))
	m.setFocus(focusEditor)

	m.Update(key(tea.KeyCtrlF))
	typeInto(m, "cat")
	if bar := findBar(m); !strings.Contains(bar, "2 matches") {
		t.Fatalf("plain find lost its matches, bar %q", bar)
	}

	m.Update(key(tea.KeyEscape))
	m.Update(key(tea.KeyCtrlF))
	typeInto(m, "(c|h)at")
	if bar := findBar(m); !strings.Contains(bar, "3 matches") {
		t.Fatalf("regex find counts wrong, bar %q", bar)
	}

	m.Update(key(tea.KeyRunes, '(')) // "cat..." is gone; "(c|h)at(" cannot compile
	if bar := findBar(m); strings.Contains(bar, "matches") {
		t.Fatalf("a broken pattern still shows a count, bar %q", bar)
	}
	m.Update(key(tea.KeyBackspace)) // back to the regex, which counts again
	if bar := findBar(m); !strings.Contains(bar, "3 matches") {
		t.Fatalf("fixing the pattern lost the count, bar %q", bar)
	}

	m.Update(key(tea.KeyTab))
	typeInto(m, "R${1}T")
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyRunes, 'a'))

	want := "RcT 1\nRhT 2\nRcT 3"
	if got := bufferText(m); got != want {
		t.Errorf("capture replacement wrote\n%q\nwant\n%q", got, want)
	}
	if !strings.Contains(screenText(m), "3 replaced") {
		t.Errorf("no summary of the replacement:\n%s", screenText(m))
	}

	m.Update(key(tea.KeyCtrlZ))
	if got := bufferText(m); got != "cat 1\nhat 2\ncat 3" {
		t.Errorf("the replacement is not one undo step:\n%q", got)
	}
}

func TestReplacementWalkthroughYNAE(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "text.txt")
	if err := os.WriteFile(path, []byte("a1 a2 a3 a4"), 0o644); err != nil {
		t.Fatal(err)
	}
	deliver(m, m.Open(path))
	m.setFocus(focusEditor)

	m.Update(key(tea.KeyCtrlF))
	typeInto(m, `a(\d)`)
	m.Update(key(tea.KeyTab))
	typeInto(m, "a$1!")
	m.Update(key(tea.KeyEnter))

	view := screenText(m)
	if !strings.Contains(view, `a(\d) → a$1!`) {
		t.Errorf("the walk does not show what replaces what:\n%s", view)
	}
	if !strings.Contains(view, "1:1") {
		t.Errorf("the walk does not show where it stands:\n%s", view)
	}

	for _, r := range "yny" {
		m.Update(key(tea.KeyRunes, r))
	}
	m.Update(key(tea.KeyRunes, 'a'))

	if got := bufferText(m); got != "a1! a2 a3! a4!" {
		t.Errorf("the walk replaced the wrong matches:\n%q", got)
	}
	m.Update(key(tea.KeyCtrlZ))
	if got := bufferText(m); got != "a1 a2 a3 a4" {
		t.Errorf("the walk is not one undo step:\n%q", got)
	}

	m.Update(key(tea.KeyCtrlF))
	typeInto(m, `a(\d)`)
	m.Update(key(tea.KeyTab))
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyRunes, 'e'))
	if got := bufferText(m); got != "a1! a2 a3 a4" {
		t.Errorf("e replaced the wrong number of matches:\n%q", got)
	}
	typeInto(m, "2!")
	if got := bufferText(m); got != "a1!2! a2 a3 a4" {
		t.Errorf("typing after e did not go to the editor:\n%q", got)
	}
}

// bufferText is what the replacement works on; nothing is written back to disk.
func bufferText(m *Model) string {
	return m.activeEditor().Buf.String()
}

func TestReplaceAllReachesAdjacentMatches(t *testing.T) {
	m := walkSetup(t, "aXaa", "a", "b")
	m.Update(key(tea.KeyRunes, 'a'))
	if got := bufferText(m); got != "bXbb" {
		t.Errorf("replace-all skipped adjacent matches:\n%q", got)
	}
}

func TestDeleteAllRemovesEveryAdjacentMatch(t *testing.T) {
	m := walkSetup(t, "foo", "o", "")
	m.Update(key(tea.KeyRunes, 'a'))
	if got := bufferText(m); got != "f" {
		t.Errorf("delete-all skipped adjacent matches:\n%q", got)
	}
}

func TestReplaceOneWalkCoversAdjacentMatches(t *testing.T) {
	m := walkSetup(t, "aa", "a", "b")
	m.Update(key(tea.KeyRunes, 'y'))
	m.Update(key(tea.KeyRunes, 'y'))
	if got := bufferText(m); got != "bb" {
		t.Errorf("y twice skipped the adjacent match:\n%q", got)
	}
	if !strings.Contains(screenText(m), "2 replaced") {
		t.Errorf("the walk did not end after the last match:\n%s", screenText(m))
	}
}

func TestClickingTheEditorEndsTheWalk(t *testing.T) {
	m := walkSetup(t, "a1 a2", "a", "b")
	m.Update(click(m.editorX()+6, editorY(0)))
	if m.walk != nil {
		t.Fatal("a click in the editor left the walk running with its undo batch open")
	}
	typeInto(m, "Z")
	if !strings.Contains(bufferText(m), "Z") {
		t.Fatalf("typing after the click did not reach the editor:\n%q", bufferText(m))
	}
	m.Update(key(tea.KeyCtrlZ))
	if got := bufferText(m); got != "a1 a2" {
		t.Errorf("Ctrl-Z did not undo exactly the typed text:\n%q", got)
	}
}

// walkSetup opens text with a query→repl replacement walk standing on its first match.
func walkSetup(t *testing.T, text, query, repl string) *Model {
	t.Helper()
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "text.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	deliver(m, m.Open(path))
	m.setFocus(focusEditor)
	m.Update(key(tea.KeyCtrlF))
	typeInto(m, query)
	m.Update(key(tea.KeyTab))
	typeInto(m, repl)
	m.Update(key(tea.KeyEnter))
	return m
}

func TestFindKeepsUpWithTypingAndEnterInALargeFile(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	deliver(m, m.Open(writeCoverageJSON(t, dir)))
	m.setFocus(focusEditor)
	m.View()
	m.Update(key(tea.KeyCtrlF))
	for _, r := range "endOffset" {
		if took := timeKey(m, key(tea.KeyRunes, r)); took > findKeyBudget {
			t.Fatalf("typing %q took %v", r, took)
		}
	}
	for range 5 {
		if took := timeKey(m, key(tea.KeyEnter)); took > findKeyBudget {
			t.Fatalf("jumping to the next match took %v", took)
		}
	}
	if !strings.Contains(screenText(m), "Find: endOffset") {
		t.Fatalf("find bar:\n%s", screenText(m))
	}
}

func clickFindArrow(t *testing.T, m *Model, glyph string) {
	t.Helper()
	lines := screenLines(m)
	bar := lines[len(lines)-1]
	at := strings.Index(bar, glyph)
	if at < 0 {
		t.Fatalf("no %q in the find bar %q", glyph, bar)
	}
	m.Update(mouseAt(lipgloss.Width(bar[:at]), len(lines)-1, tea.MouseActionPress, tea.MouseButtonLeft))
}

func findBar(m *Model) string {
	lines := screenLines(m)
	return lines[len(lines)-1]
}

func TestFindInAPreviewStaysThereAndCountsWhichMatchIsShown(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	path := filepath.Join(dir, "data.json")
	os.WriteFile(path, []byte(`{"a":{"name":"haris"},"b":{"name":"Haris"}}`), 0o644)
	deliver(m, m.Open(path))
	m.setFocus(focusEditor)
	m.Update(key(tea.KeyCtrlF))
	typeInto(m, "haris")
	if bar := findBar(m); !strings.Contains(bar, "2 matches") {
		t.Fatalf("find bar %q", bar)
	}
	m.Update(key(tea.KeyEnter))
	if m.preview(m.activeEditor()) == nil || !strings.Contains(findBar(m), "1 of 2") {
		t.Fatalf("enter stays in the preview on the first match, bar %q", findBar(m))
	}
	clickFindArrow(t, m, icons.UI().FindNext)
	if !strings.Contains(findBar(m), "2 of 2") {
		t.Fatalf("the down arrow goes to the next match, bar %q", findBar(m))
	}
	clickFindArrow(t, m, icons.UI().FindPrevious)
	if !strings.Contains(findBar(m), "1 of 2") {
		t.Fatalf("the up arrow goes back, bar %q", findBar(m))
	}
}

func TestFindInCodeCountsWhichMatchIsSelected(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyCtrlF))
	typeInto(m, "o")
	m.Update(key(tea.KeyEnter))
	if bar := findBar(m); !strings.Contains(bar, "1 of 3") {
		t.Fatalf("find bar %q", bar)
	}
	typeInto(m, "zz")
	if bar := findBar(m); !strings.Contains(bar, "No matches") {
		t.Fatalf("find bar %q", bar)
	}
}

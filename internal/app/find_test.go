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

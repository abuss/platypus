package app

import (
	"platypus/internal/icons"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"platypus/internal/editor"
)

func statusLine(m *Model) string {
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	return lines[len(lines)-1]
}

func TestKeyDebugShowsRawKey(t *testing.T) {
	m, _, _ := setup(t)
	m.keyDebug = true
	m.Update(key(tea.KeyRunes, 'x'))
	if view := ansi.Strip(m.View()); !strings.Contains(view, "x") {
		t.Fatalf("missing raw key in view: %s", view)
	}
}

func TestStatusBarShowsMode(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	if view := ansi.Strip(m.View()); !strings.Contains(view, "EDIT") {
		t.Fatal("missing EDIT indicator")
	}
	m.Update(key(tea.KeyEsc))
	if view := ansi.Strip(m.View()); !strings.Contains(view, "ACTION") {
		t.Fatal("missing ACTION indicator")
	}
}

func clickStatus(t *testing.T, m *Model, text string) {
	t.Helper()
	line := statusLine(m)
	x := strings.Index(line, text)
	if x < 0 {
		t.Fatalf("status bar %q lacks %q", line, text)
	}
	m.Update(mouseAt(len([]rune(line[:x]))+1, m.h-1, tea.MouseActionPress, tea.MouseButtonLeft))
}

func TestStatusBarShowsFileFacts(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	line := statusLine(m)
	for _, want := range []string{"a.txt"} {
		if !strings.Contains(line, want) {
			t.Errorf("status bar %q lacks %q", line, want)
		}
	}
}

func TestClickingLineEndingConvertsToCRLF(t *testing.T) {
	m := openA(t)
	m.cfg.Settings.StatusBar.Right = append(m.cfg.Settings.StatusBar.Right, "lineEnding")
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	clickStatus(t, m, " LF ")
	if got := m.activeEditor().Buf.String(); got != "hello foo\r\n" {
		t.Fatalf("buffer %q", got)
	}
	if !strings.Contains(statusLine(m), "CRLF") || !m.activeEditor().Buf.Dirty {
		t.Fatal("status should show CRLF and the file is unsaved")
	}
	m.Update(key(tea.KeyCtrlZ))
	if m.activeEditor().Buf.String() != "hello foo\n" {
		t.Fatal("line ending change should be undoable")
	}
}

func TestClickingDiagnosticCountJumpsToNextProblem(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.activeEditor().Diags = []editor.Diag{{Row: 0, Start: 6, End: 9, Severity: editor.SevError, Message: "bad foo"}}
	clickStatus(t, m, icons.Label(icons.UI().Errors, "1"))
	if m.activeEditor().Buf.Cursor.Col != 6 {
		t.Fatalf("cursor %v", m.activeEditor().Buf.Cursor)
	}
}

func TestClickingTheWarningCountJumpsToTheNextWarning(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.activeEditor().Diags = []editor.Diag{
		{Row: 0, Start: 1, End: 2, Severity: editor.SevError, Message: "bad"},
		{Row: 0, Start: 6, End: 9, Severity: editor.SevWarning, Message: "meh"},
	}
	clickStatus(t, m, icons.Label(icons.UI().Warnings, "1"))
	if m.activeEditor().Buf.Cursor.Col != 6 {
		t.Fatalf("cursor %v", m.activeEditor().Buf.Cursor)
	}
}

func TestStatusBarLayoutComesFromSettings(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.cfg.Settings.StatusBar.Right = []string{"encoding"}
	line := statusLine(m)
	if !strings.Contains(line, "UTF-8") || strings.Contains(line, "plaintext") {
		t.Fatalf("status bar %q", line)
	}
}

func TestClickingTheFilePathCopiesItAndHoverUnderlinesIt(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, _, clip := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	line := statusLine(m)
	x := len([]rune(line[:strings.Index(line, "a.txt")]))
	m.Update(mouseAt(x, m.h-1, tea.MouseActionMotion, tea.MouseButtonNone))
	if footer := strings.Split(m.View(), "\n")[m.h-1]; !strings.Contains(footer, "\x1b[4") && !strings.Contains(footer, "\x1b[1;4") || !strings.Contains(footer, icons.UI().Copy) {
		t.Fatalf("hovering the path should underline it and show the copy icon: %q", footer)
	}
	m.Update(mouseAt(x, m.h-1, tea.MouseActionPress, tea.MouseButtonLeft))
	if clip.s != "a.txt" {
		t.Fatalf("clipboard %q", clip.s)
	}
	toast, col := toastAt(m, "Copied relative path")
	if toast != m.h-1-2 || col < x-6 || col > x {
		t.Fatalf("toast should sit right above the path (row %d, col ~%d), found row %d col %d:\n%s", m.h-3, x, toast, col, ansi.Strip(m.View()))
	}
}

func toastAt(m *Model, text string) (row, col int) {
	for y, line := range strings.Split(ansi.Strip(m.View()), "\n") {
		if i := strings.Index(line, text); i >= 0 {
			return y, len([]rune(line[:i]))
		}
	}
	return -1, -1
}

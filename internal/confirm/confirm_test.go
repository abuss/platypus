package confirm

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"platypus/config"
	"platypus/internal/theme"
)

var choices = []config.MenuItem{{Label: "Install", Action: "installServer"}, {Label: "Not now", Action: ""}}

func dialog() *Dialog {
	d := New("gopls isn't installed. Install it now?", "go install golang.org/x/tools/gopls@latest", choices)
	d.Place(100, 30)
	return d
}

func keyPress(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestKeysAnswerTheQuestion(t *testing.T) {
	cases := map[string]struct {
		action string
		done   bool
	}{
		"y": {"installServer", true}, "enter": {"installServer", true},
		"n": {"", true}, "esc": {"", true},
		"x": {"", false},
	}
	for key, want := range cases {
		if action, done := dialog().Key(keyPress(key)); action != want.action || done != want.done {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", key, action, done, want.action, want.done)
		}
	}
}

func TestViewShowsTheQuestionTheCommandAndBothButtons(t *testing.T) {
	view := ansi.Strip(dialog().View())
	for _, want := range []string{"gopls isn't installed. Install it now?", "go install golang.org/x/tools/gopls@latest", "Install", "Not now"} {
		if !strings.Contains(view, want) {
			t.Errorf("missing %q in\n%s", want, view)
		}
	}
}

func TestClickingAButtonAnswers(t *testing.T) {
	for label, want := range map[string]string{"Install": "installServer", "Not now": ""} {
		d := dialog()
		x, y := locate(t, d, label)
		if action, done := d.Mouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}); !done || action != want {
			t.Errorf("click %s: got (%q, %v)", label, action, done)
		}
	}
	if _, done := dialog().Mouse(tea.MouseMsg{X: 0, Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}); done {
		t.Error("a click outside the dialog should not answer it")
	}
}

func locate(t *testing.T, d *Dialog, label string) (x, y int) {
	t.Helper()
	dx, dy := d.Position()
	for row, line := range strings.Split(ansi.Strip(d.View()), "\n") {
		if i := strings.Index(line, label); i >= 0 && !strings.Contains(line, "?") {
			return dx + len([]rune(line[:i])), dy + row
		}
	}
	t.Fatalf("%q not in dialog", label)
	return 0, 0
}

func TestLongDetailsWrapAndButtonsStillWork(t *testing.T) {
	detail := strings.Repeat("The TypeScript of the workspace provides no tsserver.js. ", 4)
	d := New("typescript-language-server couldn't start. Try again?", detail, choices)
	d.Place(200, 40)
	for _, line := range strings.Split(ansi.Strip(d.View()), "\n") {
		if w := len([]rune(line)); w > maxTextWidth+8 {
			t.Fatalf("line is %d wide, should wrap near %d: %q", w, maxTextWidth, line)
		}
	}
	if !strings.Contains(strings.Join(strings.Fields(strings.ReplaceAll(ansi.Strip(d.View()), "│", "")), " "), strings.TrimSpace(detail)) {
		t.Fatal("wrapping must not lose any of the detail")
	}
	x, y := locate(t, d, "Not now")
	if _, done := d.Mouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}); !done {
		t.Fatal("buttons below a wrapped detail should still be clickable")
	}
}

func TestHoveringAButtonHighlightsItAndMarksItClickable(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	d := dialog()
	resting := d.View()
	x, y := locate(t, d, "Not now")
	if !d.HasButtonAt(x, y) || d.HasButtonAt(x, y-1) {
		t.Fatal("only buttons are clickable")
	}
	d.Mouse(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionMotion})
	highlighted := lipgloss.NewStyle().Foreground(theme.Muted).Background(theme.SelBg).Padding(0, 1).Render("Not now")
	if d.View() == resting || !strings.Contains(d.View(), highlighted) {
		t.Fatal("the hovered button should get the selection background")
	}
}

func TestADialogWithoutButtonsEndsAfterItsText(t *testing.T) {
	d := New("Installing platypus v1.2.3…", "The new version starts the next time you open platypus.", nil)
	lines := strings.Split(ansi.Strip(d.View()), "\n")
	if len(lines) != 6 || !strings.Contains(lines[3], "next time") {
		t.Fatalf("want border, padding, question, detail, padding, border; got %d lines:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}

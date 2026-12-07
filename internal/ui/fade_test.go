package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestRowsFadeOnlyOnTheHiddenSide(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	lines := make([]string, 10)
	for i := range lines {
		lines[i] = "line"
	}
	view := strings.Join(lines, "\n")
	faintest, _ := FadeColor(0, fadeRows)
	mark := lipgloss.NewStyle().Foreground(faintest).Render("line")
	got := strings.Split(FadeRows(view, true, false, NoRow), "\n")
	if got[0] != mark || got[len(got)-1] != "line" || got[fadeRows] != "line" {
		t.Fatalf("only the first %d rows fade, faintest first: %q", fadeRows, got)
	}
	got = strings.Split(FadeRows(view, false, true, NoRow), "\n")
	if got[0] != "line" || got[len(got)-1] != mark {
		t.Fatalf("bottom fade: %q", got)
	}
	if got = strings.Split(FadeRows(view, false, true, len(lines)-1), "\n"); got[len(got)-1] != "line" {
		t.Fatal("the kept row (the cursor's) never fades")
	}
	if FadeRows("a", true, true, NoRow) != "a" {
		t.Fatal("views too short to fade stay as they are")
	}
}

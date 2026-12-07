package menubar

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func drawn(b *Bar) string { return ansi.Strip(b.View()) }

func TestTitlesAreDrawnWithRoomAroundEach(t *testing.T) {
	b := New([]string{"File", "Edit"})
	if got, want := drawn(&b), " "+"  File  "+"  Edit  "; got != want {
		t.Fatalf("bar %q, want %q", got, want)
	}
	if b.Width() != len(drawn(&b)) {
		t.Fatalf("width %d, but the bar draws %d cells", b.Width(), len(drawn(&b)))
	}
}

func TestPointingAtATitleFindsIt(t *testing.T) {
	b := New([]string{"File", "Edit"})
	b.View()
	edit := strings.Index(drawn(&b), "Edit")
	if i, on := b.TitleAt(edit); !on || i != 1 {
		t.Fatalf("x %d gives title %d (on %v), want Edit", edit, i, on)
	}
	if b.Start(1) > edit {
		t.Fatalf("Edit starts at %d, after its text at %d", b.Start(1), edit)
	}
	if _, on := b.TitleAt(0); on {
		t.Fatal("the bar's left padding is not a title")
	}
}

func TestClosingForgetsTheOpenTitle(t *testing.T) {
	b := New([]string{"File"})
	b.Open = 0
	b.Close()
	if b.Open != none {
		t.Fatalf("open title %d after closing", b.Open)
	}
}

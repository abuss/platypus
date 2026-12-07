package settingsmodal

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/settings"
)

const headerHeight = 2

func window() Window { return Window{W: 160, H: 40, HeaderHeight: headerHeight} }

func panel() *settings.Panel { return settings.New(config.Default(), nil) }

func blank(w Window) string {
	return strings.TrimSuffix(strings.Repeat(strings.Repeat(" ", w.W)+"\n", w.H), "\n")
}

func TestTheWindowIsCentredWithAMarginAround(t *testing.T) {
	w := window()
	f := w.Frame()
	if left, right := f.X, w.W-f.X-f.W; left != right && left != right-1 || left < marginX {
		t.Fatalf("frame %+v is not centred with a margin on a %d wide screen", f, w.W)
	}
	if f.Y != marginY || f.Y+f.H != w.H-marginY {
		t.Fatalf("frame %+v does not leave a margin above and below", f)
	}
}

func TestTheSectionListStartsBelowAHeaderAsTallAsTheExplorers(t *testing.T) {
	w := window()
	if got := w.Sections().Y - w.Inner().Y; got != headerHeight {
		t.Fatalf("sections start %d rows below the header, want %d", got, headerHeight)
	}
}

func TestDrawingShowsTheHeaderAndSections(t *testing.T) {
	w := window()
	screen := strings.Split(ansi.Strip(w.Draw(blank(w), panel())), "\n")
	if !strings.Contains(screen[w.Inner().Y], title) {
		t.Fatalf("header row %q has no %q", screen[w.Inner().Y], title)
	}
	if !strings.Contains(screen[w.Sections().Y+1], "Editor") {
		t.Fatalf("second section row %q is not Editor", screen[w.Sections().Y+1])
	}
}

func TestPointingFindsTheBackButtonAndSections(t *testing.T) {
	w, p := window(), panel()
	in, sections := w.Inner(), w.Sections()
	if !w.OnBack(in.X, in.Y) || w.OnBack(in.X, in.Y+1) {
		t.Fatal("the back button is the header row only")
	}
	if row, on := w.SectionAt(p, sections.X, sections.Y+1); !on || row != 1 {
		t.Fatalf("second section row gives %d (on %v)", row, on)
	}
	if _, on := w.SectionAt(p, sections.X, sections.Y+p.SectionCount()); on {
		t.Fatal("the space below the last section is not a section")
	}
	if !w.ClickableAt(p, in.X, in.Y) || w.ClickableAt(p, 0, 0) {
		t.Fatal("the back button is clickable and the screen's corner is not")
	}
}

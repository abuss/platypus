package terminal

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	vt10x "github.com/hinshun/vt10x"
)

func TestPaneRunsCommandAndShowsOutput(t *testing.T) {
	p, err := New("cat", t.TempDir(), 80, 10)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.Write([]byte("hello\r\n")); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		p.Pump()
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(ansi.Strip(p.View(10)), "hello") {
		t.Fatalf("screen:\n%s", p.View(10))
	}
}

// TestPaneKeepsColours pins lazygit's theme survival: the emulator parses SGR
// colours into cells, and the view must re-emit them instead of dropping them.
func TestPaneKeepsColours(t *testing.T) {
	p, err := New("cat", t.TempDir(), 80, 10)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.Write([]byte("\x1b[38;5;196mR\x1b[0m\r\n")); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		p.Pump()
		time.Sleep(10 * time.Millisecond)
	}
	view := p.View(10)
	if !regexp.MustCompile(`\x1b\[[0-9;]*38;5;196m`).MatchString(view) {
		t.Fatalf("coloured cells should keep their SGR codes, got %q", view)
	}
}

// TestPaneNotifiesOnOutput pins the wake-up signal: after the pane writes
// output, Notify must unblock so the app repaints without waiting for the
// next user event.
func TestPaneNotifiesOnOutput(t *testing.T) {
	p, err := New("cat", t.TempDir(), 80, 10)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.Write([]byte("hi\r\n")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-p.Notify():
	case <-time.After(2 * time.Second):
		t.Fatal("no notification after the pane produced output")
	}
}

// TestViewDrawsTheShellCursor pins the pane's only cursor indication: the
// shell's cursor is a hardware block outside the text stream, so the view
// must paint it as a reverse-video cell at the emulator cursor.
func TestViewDrawsTheShellCursor(t *testing.T) {
	p := &Pane{emu: vt10x.New(vt10x.WithSize(10, 3))}
	if _, err := p.emu.Write([]byte("hi")); err != nil {
		t.Fatal(err)
	}
	if view := p.View(3); !strings.Contains(view, "\x1b[0;7m ") {
		t.Fatalf("no cursor block after the text: %q", view)
	}
	if _, err := p.emu.Write([]byte("\x1b[?25l")); err != nil {
		t.Fatal(err)
	}
	if view := p.View(3); strings.Contains(view, "\x1b[0;7m") {
		t.Fatalf("cursor block visible while the shell hid it: %q", view)
	}
}

func TestScrollbackIsCapped(t *testing.T) {
	p, err := New("sh", t.TempDir(), 80, 10)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	_ = p.Write([]byte(strings.Repeat("line\n", 2500)))
	for range 100 {
		p.Pump()
	}
	if p.Scrollback() > 2000 {
		t.Fatalf("scrollback %d", p.Scrollback())
	}
}

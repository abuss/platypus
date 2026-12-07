package terminal

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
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

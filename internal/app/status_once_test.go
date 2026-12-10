package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// The echo line already shows a transient message, so the status row must not
// repeat it.
func TestStatusMessageRendersOnce(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.status = "file saved"
	lines := screenLines(m)
	echo, status := ansi.Strip(lines[len(lines)-1]), ansi.Strip(lines[len(lines)-2])
	if !strings.Contains(echo, "file saved") {
		t.Fatalf("echo line = %q", echo)
	}
	if strings.Contains(status, "file saved") {
		t.Fatalf("status row repeats the echo line: %q", status)
	}
}

// With the prompt or find bar on the echo line, the status row is the only
// place a message can appear.
func TestStatusMessageKeptWhenEchoLineIsBusy(t *testing.T) {
	for _, open := range []func(m *Model){
		func(m *Model) { m.Update(key(tea.KeyRunes, ':')) },
		func(m *Model) { m.Update(key(tea.KeyRunes, '/')) },
	} {
		m, _, _ := setup(t)
		m.Update(key(tea.KeyEnter))
		m.Update(key(tea.KeyEsc))
		open(m)
		m.status = "no language server for this file"
		lines := screenLines(m)
		if got := ansi.Strip(lines[len(lines)-2]); !strings.Contains(got, "no language server") {
			t.Fatalf("status row = %q, want the message", got)
		}
	}
}

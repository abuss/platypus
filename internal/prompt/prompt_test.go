package prompt

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func typeText(p *Model, text string) {
	for _, r := range text {
		p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func TestEnterSubmitsTypedValue(t *testing.T) {
	p := New("New file", "")
	typeText(p, "main.go")
	value, submitted := p.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !submitted || value != "main.go" || !p.Done() {
		t.Fatalf("value %q submitted %v", value, submitted)
	}
}

func TestEscCancels(t *testing.T) {
	p := New("Rename", "old.go")
	if _, submitted := p.Update(tea.KeyMsg{Type: tea.KeyEsc}); submitted || !p.Done() {
		t.Fatal("esc should cancel")
	}
}

// REFERENCE: Ctrl-G, Ctrl-C and Ctrl-Q cancel a prompt just like Esc.
func TestCancelChordsCancels(t *testing.T) {
	for _, chord := range []tea.KeyType{tea.KeyCtrlG, tea.KeyCtrlC, tea.KeyCtrlQ} {
		p := New("Rename", "old.go")
		if _, submitted := p.Update(tea.KeyMsg{Type: chord}); submitted || !p.Done() {
			t.Errorf("%v should cancel, submitted %v done %v", chord, submitted, p.Done())
		}
	}
}

func TestInitialValueIsEditable(t *testing.T) {
	p := New("Rename", "old.go")
	p.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	p.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	typeText(p, "rs")
	value, _ := p.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if value != "old.rs" {
		t.Fatalf("value %q", value)
	}
	if view := ansi.Strip(p.View(40)); !strings.Contains(view, "Rename") {
		t.Fatalf("view %q", view)
	}
}

package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestEscDoesNotEnterActionMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, 'x'))
	if got := m.activeEditor().Buf.String(); !strings.Contains(got, "x") {
		t.Fatalf("Esc disabled normal edit typing: %q", got)
	}
}

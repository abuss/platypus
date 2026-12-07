package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/icons"
	"platypus/internal/langserver"
	"platypus/internal/lsp"
)

func lineWith(view, text string) int {
	for i, line := range strings.Split(ansi.Strip(view), "\n") {
		if strings.Contains(line, text) {
			return i
		}
	}
	return -1
}

func TestTheCallBeingTypedShowsItsSignatureAboveTheLine(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "a.go")
	os.WriteFile(path, []byte("\n\n\ngreet(\n"), 0o644)
	m.Open(path)
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Row: 3, Col: len("greet(")})
	label := "greet(name string, times int)"
	m.applyLSPEffect(langserver.Effect{Signature: &langserver.Signature{Path: e.Path, Help: &lsp.Signature{Label: label, Active: [2]int{19, 28}}}})
	view := m.View()
	if above, call := lineWith(view, label), lineWith(view, "4 "+icons.UI().GutterRule+" greet("); above < 0 || above >= call {
		t.Fatalf("signature above the line:\n%s", ansi.Strip(view))
	}
	m.Update(key(tea.KeyEsc))
	if lineWith(m.View(), label) >= 0 {
		t.Fatal("esc hides it")
	}
	m.applyLSPEffect(langserver.Effect{Signature: &langserver.Signature{Path: e.Path, Help: &lsp.Signature{Label: label}}})
	m.applyLSPEffect(langserver.Effect{Signature: &langserver.Signature{Path: e.Path}})
	if lineWith(m.View(), label) >= 0 {
		t.Fatal("leaving the call hides it")
	}
}

func TestGoplsShowsTheSignatureOnceTheCallOpens(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\t\n}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool { _, ok := msg.(langserver.DiagnosticsMsg); return ok })
	m.activeEditor().GoTo(buffer.Pos{Row: 5, Col: 1})
	for _, r := range "fmt.Println" {
		m.Update(key(tea.KeyRunes, r))
	}
	m.Update(key(tea.KeyEsc))
	_, cmd := m.Update(key(tea.KeyRunes, '('))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.SignatureMsg); return ok })
	if lineWith(m.View(), "Println(a ...any)") < 0 {
		t.Fatalf("no signature:\n%s", ansi.Strip(m.View()))
	}
}

func TestAcceptingAFunctionShowsItsSignature(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\t\n}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool { _, ok := msg.(langserver.DiagnosticsMsg); return ok })
	m.activeEditor().GoTo(buffer.Pos{Row: 5, Col: 1})
	for _, r := range "fmt.Printl" {
		m.Update(key(tea.KeyRunes, r))
	}
	_, cmd := m.Update(key(tea.KeyRunes, 'n'))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.CompletionMsg); return ok && m.completion != nil })
	_, cmd = m.Update(key(tea.KeyTab))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.SignatureMsg); return ok })
	if lineWith(m.View(), "Println(a ...any)") < 0 {
		t.Fatalf("no signature after accepting Println:\n%s", ansi.Strip(m.View()))
	}
}

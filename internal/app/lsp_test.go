package app

import (
	"platypus/config"
	"platypus/internal/icons"
	"platypus/internal/langserver"
	"platypus/internal/lsp"

	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func drive(t *testing.T, m *Model, cmd tea.Cmd, done func(tea.Msg) bool) {
	t.Helper()
	msgs := make(chan tea.Msg, 64)
	var run func(tea.Cmd)
	run = func(c tea.Cmd) {
		if c != nil {
			go func() { msgs <- c() }()
		}
	}
	run(cmd)
	deadline := time.After(20 * time.Second)
	for {
		select {
		case msg := <-msgs:
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, c := range batch {
					run(c)
				}
				continue
			}
			if msg == nil {
				continue
			}
			_, next := m.Update(msg)
			run(next)
			if done(msg) {
				return
			}
		case <-deadline:
			t.Fatalf("timed out waiting for message, status: %q", m.status)
		}
	}
}

func TestLSPWithGopls(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	src := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(undefinedVar)\n}\n"
	os.WriteFile(path, []byte(src), 0o644)

	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	drive(t, m, m.Open(path), func(msg tea.Msg) bool {
		_, ok := msg.(langserver.DiagnosticsMsg)
		return ok && len(m.activeEditor().Diags) > 0
	})
	if !strings.Contains(ansi.Strip(m.View()), "●") {
		t.Fatal("no diagnostic marker in view")
	}
	if row := treeRow(m, "main.go"); !strings.Contains(row, icons.UI().Errors+" 1") {
		t.Fatalf("tree row should count main.go's error: %q", row)
	}
	if footer := statusLine(m); !strings.Contains(footer, "LSP ●") || strings.Contains(footer, "gopls") {
		t.Fatalf("footer names the server before it is asked: %q", footer)
	}
	_, cmd := m.Update(tea.MouseMsg{X: m.editorX() + m.activeEditor().GutterWidth() + 4 + 5, Y: editorY(5), Action: tea.MouseActionMotion, Button: tea.MouseButtonNone})
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.HoverMsg); return ok })
	if !strings.Contains(ansi.Strip(m.View()), "a ...any") {
		t.Fatalf("no hover popup:\n%s", ansi.Strip(m.View()))
	}

	m.activeEditor().GoTo(m.lsp.HoverTarget())
	_, cmd = m.Update(key(tea.KeyCtrlCloseBracket))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(langserver.DefinitionMsg); return ok })
	if !strings.HasSuffix(m.activeEditor().Path, filepath.Join("fmt", "print.go")) {
		t.Fatalf("definition opened %s", m.activeEditor().Path)
	}
	if line := string(m.activeEditor().Buf.Lines[m.activeEditor().Buf.Cursor.Row]); !strings.Contains(line, "func Println") {
		t.Fatalf("cursor not on definition: %q", line)
	}
}

func fakeMissingServer(t *testing.T, dir string) (path, marker string) {
	marker = filepath.Join(dir, "ran-install")
	lsp.Configure(config.Languages{
		Servers:    map[string][]string{"fake": {"platypus-test-no-such-server"}},
		Install:    map[string][]string{"fake": {"touch", marker}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	})
	t.Cleanup(func() { lsp.Configure(config.Default().Languages) })
	path = filepath.Join(dir, "x.zz")
	os.WriteFile(path, []byte("x\n"), 0o644)
	return path, marker
}

func TestOpeningFileWithMissingServerAsksInADialog(t *testing.T) {
	m, dir, _ := setup(t)
	path, marker := fakeMissingServer(t, dir)
	drive(t, m, m.Open(path), func(tea.Msg) bool { return m.confirm != nil })
	view := ansi.Strip(m.View())
	unwrapped := strings.NewReplacer("│", "", " ", "", "\n", "").Replace(view)
	if !strings.Contains(view, "platypus-test-no-such-server isn't installed") || !strings.Contains(view, "touch") || !strings.Contains(unwrapped, "ran-install") {
		t.Fatalf("dialog should name the server and the command it runs:\n%s", view)
	}
	if strings.Contains(statusLine(m), "isn't installed") || strings.Contains(statusLine(m), "unavailable") {
		t.Fatalf("the footer should not spell it out: %q", statusLine(m))
	}
	_, cmd := m.Update(key(tea.KeyRunes, 'y'))
	drive(t, m, cmd, func(tea.Msg) bool { return strings.Contains(m.status, "isn't on your PATH") })
	if !exists(marker) || m.confirm != nil {
		t.Fatal("y should close the dialog and run the install command")
	}
}

func TestDismissedInstallCanBeReopenedFromTheFooter(t *testing.T) {
	m, dir, _ := setup(t)
	path, _ := fakeMissingServer(t, dir)
	drive(t, m, m.Open(path), func(tea.Msg) bool { return m.confirm != nil })
	m.Update(key(tea.KeyRunes, 'n'))
	if m.confirm != nil {
		t.Fatal("n should dismiss the dialog")
	}
	line := statusLine(m)
	x := len([]rune(line[:strings.Index(line, "LSP")]))
	m.Update(mouseAt(x, m.h-2, tea.MouseActionPress, tea.MouseButtonLeft))
	if m.confirm == nil {
		t.Fatal("clicking the missing server in the footer should offer the install again")
	}
}

func TestInstallDialogStaysCenteredWhenTheWindowResizes(t *testing.T) {
	m, dir, _ := setup(t)
	path, _ := fakeMissingServer(t, dir)
	drive(t, m, m.Open(path), func(tea.Msg) bool { return m.confirm != nil })
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	x, y := m.confirm.Position()
	box := m.confirm.View()
	if x != (160-lipgloss.Width(box))/2 || y != (40-lipgloss.Height(box))/2 {
		t.Fatalf("dialog at %d,%d is not centered in 160x40", x, y)
	}
}

func TestClickingAFailedServerExplainsWhyAndOffersARetry(t *testing.T) {
	m, dir, _ := setup(t)
	lsp.Configure(config.Languages{
		Servers:    map[string][]string{"fake": {"sh", "-c", "echo 'Could not find a valid TypeScript installation' >&2; exit 1"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	})
	t.Cleanup(func() { lsp.Configure(config.Default().Languages) })
	path := filepath.Join(dir, "x.zz")
	os.WriteFile(path, []byte("x\n"), 0o644)
	drive(t, m, m.Open(path), func(tea.Msg) bool { _, failed := m.lsp.Failure(m.activeEditor()); return failed })
	line := statusLine(m)
	x := len([]rune(line[:strings.Index(line, "LSP")]))
	m.Update(mouseAt(x, m.h-2, tea.MouseActionPress, tea.MouseButtonLeft))
	if m.confirm == nil || !strings.Contains(ansi.Strip(m.View()), "sh couldn't start") {
		t.Fatalf("clicking the red dot should explain the failure:\n%s", ansi.Strip(m.View()))
	}
	_, cmd := m.Update(key(tea.KeyRunes, 'y'))
	if cmd == nil || m.confirm != nil {
		t.Fatal("y should close the dialog and start the server again")
	}
	drive(t, m, cmd, func(tea.Msg) bool { _, failed := m.lsp.Failure(m.activeEditor()); return failed })
	if !strings.Contains(screenText(m), icons.UI().Errors+" Couldn't restart sh") {
		t.Fatalf("a retry that fails again should say so:\n%s", screenText(m))
	}
}

func treeRow(m *Model, name string) string {
	for _, line := range screenLines(m) {
		if sidebar, _, split := strings.Cut(line, "│"); split && strings.Contains(sidebar, name) {
			return sidebar
		}
	}
	return ""
}

func TestTypeScriptReportsErrorsWithoutTypeScriptInTheProject(t *testing.T) {
	if _, err := exec.LookPath("typescript-language-server"); err != nil || testing.Short() {
		t.Skip("typescript-language-server not installed")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("const x: number = \"s\";\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 12})
	drive(t, m, m.Open(path), func(msg tea.Msg) bool {
		_, ok := msg.(langserver.DiagnosticsMsg)
		return ok && len(m.activeEditor().Diags) > 0
	})
}

func runningGopls(t *testing.T) *Model {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte("package main\n\nfunc main() {}\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	drive(t, m, m.Open(path), func(tea.Msg) bool { return m.lsp.Running(m.activeEditor()) })
	return m
}

func clickText(t *testing.T, m *Model, text string) tea.Cmd {
	t.Helper()
	for y, line := range screenLines(m) {
		if i := strings.Index(line, text); i >= 0 {
			_, cmd := m.Update(mouseAt(len([]rune(line[:i])), y, tea.MouseActionPress, tea.MouseButtonLeft))
			return cmd
		}
	}
	t.Fatalf("%q is not on screen:\n%s", text, ansi.Strip(m.View()))
	return nil
}

func TestARunningServerIsRestartedFromAPopupAndSaysWhenItIsBack(t *testing.T) {
	m := runningGopls(t)
	clickText(t, m, "LSP")
	if !strings.Contains(screenText(m), icons.UI().Restart+" Restart gopls") {
		t.Fatalf("clicking LSP should offer a restart:\n%s", screenText(m))
	}
	cmd := clickText(t, m, "Restart gopls")
	if m.lsp.Running(m.activeEditor()) || !strings.Contains(screenText(m), "Restarting gopls") {
		t.Fatalf("restart should begin and say so:\n%s", screenText(m))
	}
	drive(t, m, cmd, func(tea.Msg) bool { return m.lsp.Running(m.activeEditor()) })
	if !strings.Contains(screenText(m), icons.UI().Check+" Restarted gopls") {
		t.Fatalf("the server is back, so platypus should say it restarted:\n%s", screenText(m))
	}
}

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
	"platypus/internal/git"
)

func repoWithModifiedFile(t *testing.T) (dir, path string) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir = t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	path = filepath.Join(dir, "a.txt")
	os.WriteFile(path, []byte("one\ntwo\n"), 0o644)
	run("init", "-q")
	run("add", ".")
	run("commit", "-qm", "init")
	os.WriteFile(path, []byte("one\nTWO\n"), 0o644)
	return dir, path
}

func TestGitStatusAndLineMarkersAppear(t *testing.T) {
	dir, path := repoWithModifiedFile(t)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m.OpenOnStart(path)
	drive(t, m, m.Init(), func(tea.Msg) bool {
		return m.activeEditor().GitLines[1] == git.LineModified && strings.Contains(ansi.Strip(m.View()), "M")
	})
}

func TestShowDiffOpensReadOnlyDiffTab(t *testing.T) {
	dir, path := repoWithModifiedFile(t)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m.Open(path)
	// Ctrl-G is now the ctrl+g prefix, so run showDiff like the palette does.
	cmd := m.runAction("showDiff")
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(diffMsg); return ok })
	diff := m.activeEditor()
	if filepath.Base(diff.Path) != "a.txt.diff" || !strings.Contains(diff.Buf.String(), "+TWO") {
		t.Fatalf("diff tab %s: %q", diff.Path, diff.Buf.String())
	}
	before := diff.Buf.String()
	m.Update(key(tea.KeyRunes, 'x'))
	m.Update(key(tea.KeyCtrlS))
	if diff.Buf.String() != before {
		t.Fatal("diff tab must be read-only")
	}
	if _, err := os.Stat(diff.Path); err == nil {
		t.Fatal("saving a diff tab must not create a file")
	}
}

func TestStatusBarShowsGitBranch(t *testing.T) {
	dir, path := repoWithModifiedFile(t)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m.OpenOnStart(path)
	drive(t, m, m.Init(), func(msg tea.Msg) bool { _, ok := msg.(gitStatusMsg); return ok })
	if m.gitBranch == "" || !strings.Contains(statusLine(m), m.gitBranch) {
		t.Fatalf("branch %q missing from %q", m.gitBranch, statusLine(m))
	}
}

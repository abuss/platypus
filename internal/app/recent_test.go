package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/recent"
)

func TestRecentListCappedAndNoArgOpensPicker(t *testing.T) {
	m, dir, _ := setup(t)
	store := filepath.Join(dir, "recent.json")
	m.TrackRecents(store)
	names := []string{
		"f01.go", "f02.go", "f03.go", "f04.go", "f05.go",
		"f06.go", "f07.go", "f08.go", "f09.go", "f10.go",
		"f11.go", "f12.go", "f13.go", "f14.go", "f15.go",
		"f16.go", "f17.go", "f18.go", "f19.go", "f20.go",
		"f21.go", "f22.go", "f23.go", "f24.go", "f25.go", "f26.go",
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package main\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		m.Update(key(tea.KeyCtrlP))
		typeInto(m, name)
		m.Update(key(tea.KeyEnter))
		if m.activeEditor() == nil || m.activeEditor().Path != filepath.Join(dir, name) {
			t.Fatalf("the palette did not open %s:\n%s", name, screenText(m))
		}
	}

	stored, err := recent.Load(store)
	if err != nil {
		t.Fatalf("the recent list is unreadable: %v", err)
	}
	if len(stored) != recent.Cap {
		t.Errorf("%d files are remembered, want %d", len(stored), recent.Cap)
	}
	if stored[0] != canonical(t, filepath.Join(dir, "f26.go")) {
		t.Errorf("the newest file is not first: %q, want %q", stored[0], canonical(t, filepath.Join(dir, "f26.go")))
	}
	if strings.Contains(strings.Join(stored, "\n"), "f01.go") {
		t.Errorf("the oldest file survived the cap:\n%s", strings.Join(stored, "\n"))
	}

	reloaded := New(dir, &fakeClip{}, config.Default())
	reloaded.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	reloaded.TrackRecents(store)
	reloaded.NoArgsStart()
	if !strings.Contains(screenText(reloaded), "f26.go") {
		t.Errorf("starting without arguments does not offer the recent files:\n%s", screenText(reloaded))
	}

	empty := New(t.TempDir(), &fakeClip{}, config.Default())
	empty.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	empty.TrackRecents(filepath.Join(t.TempDir(), "nothing", "recent.json"))
	empty.NoArgsStart()
	if empty.palette != nil {
		t.Errorf("starting without history opened a picker:\n%s", screenText(empty))
	}
}

// TestNoArgsStartLeavesTheTreeClosed pins REFERENCE's no-args startup: the
// recent-files picker when history exists, else the empty state — browsing a
// tree is what the <dir> argument is for, not the default view.
func TestNoArgsStartLeavesTheTreeClosed(t *testing.T) {
	m, _, _ := setup(t)
	if !m.sidebarVisible {
		t.Fatal("precondition: the tree starts open")
	}
	m.NoArgsStart()
	if m.sidebarVisible {
		t.Fatalf("no-args start left the tree open:\n%s", screenText(m))
	}
	if m.palette != nil {
		t.Fatal("no history should not open the picker")
	}
	_ = m.View()
}

func TestRecentFilesAreStoredOnceAndCanonically(t *testing.T) {
	m, dir, _ := setup(t)
	store := filepath.Join(dir, "recent.json")
	m.TrackRecents(store)
	target := filepath.Join(dir, "target.txt")
	link := filepath.Join(dir, "link.txt")
	if err := os.WriteFile(target, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	deliver(m, m.Open(target))
	deliver(m, m.Open(link))

	real := canonical(t, target)
	stored, err := recent.Load(store)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) != 1 || stored[0] != real {
		t.Errorf("a file opened directly and by its symlink stored %q, want one entry %q", stored, real)
	}
}

// Recents store canonical paths, so when the root is reached through a
// symlink the list must still show relative paths, not absolute ones.
func TestRecentsStayRelativeUnderASymlinkedRoot(t *testing.T) {
	real := t.TempDir()
	root := filepath.Join(t.TempDir(), "root")
	if err := os.Symlink(real, root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(real, "a.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(root, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	m.Open(filepath.Join(root, "a.txt"))
	shown := m.shownRecents()
	if len(shown) != 1 || shown[0] != "a.txt" {
		t.Fatalf("recents should show %q relative to the root, got %q", "a.txt", shown)
	}
}

// canonical is the path recents store: symlinks resolved, newest-first.
func canonical(t *testing.T, path string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

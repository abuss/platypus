package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"platypus/internal/watch"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// TestExternalChangeOffersKeepReloadCancel checks that when a watched file
// changes on disk and the buffer is dirty the app opens a KEEP MINE / RELOAD / CANCEL prompt.
func TestExternalChangeOffersKeepReloadCancel(t *testing.T) {
	m, dir, _ := setup(t)
	m.Open(filepath.Join(dir, "a.txt"))
	// Make buffer dirty so the conflict requires a choice.
	m.activeEditor().Buf.Insert("mine ")

	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed outside\n"), 0o644)
	m.Update(watch.ChangedMsg{})

	if m.confirm == nil {
		t.Fatal("external change on dirty buffer must open a confirmation dialog")
	}
	view := ansi.Strip(m.View())
	for _, label := range []string{"Keep Mine", "Reload", "Cancel"} {
		if !strings.Contains(view, label) {
			t.Errorf("missing button %q in:\n%s", label, view)
		}
	}
	if !strings.Contains(view, "a.txt") {
		t.Errorf("dialog should name the changed file:\n%s", view)
	}
}

// TestExternalChangeReloadReplacesBuf checks that choosing Reload replaces the
// buffer content with the on-disk version.
func TestExternalChangeReloadReplacesBuf(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "a.txt")
	m.Open(path)
	m.activeEditor().Buf.Insert("mine ")

	os.WriteFile(path, []byte("from disk\n"), 0o644)
	m.Update(watch.ChangedMsg{})

	if m.confirm == nil {
		t.Fatal("expected external-change dialog")
	}
	// Click Reload.
	for y, line := range screenLines(m) {
		if x := strings.Index(ansi.Strip(line), "Reload"); x >= 0 {
			m.Update(mouseAt(x+1, y, tea.MouseActionPress, tea.MouseButtonLeft))
			e := m.activeEditor()
			if e.Buf.String() != "from disk\n" {
				t.Fatalf("after reload buf has %q", e.Buf.String())
			}
			return
		}
	}
	t.Fatal("Reload button not found")
}

// TestExternalChangeKeepMinePreventsReload checks that choosing Keep Mine
// leaves the buffer unchanged.
func TestExternalChangeKeepMinePreventsReload(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "a.txt")
	m.Open(path)
	e := m.activeEditor()
	e.Buf.Insert("mine ")
	original := e.Buf.String()

	os.WriteFile(path, []byte("external edit\n"), 0o644)
	m.Update(watch.ChangedMsg{})

	if m.confirm == nil {
		t.Fatal("expected external-change dialog")
	}
	// Click Keep Mine.
	for y, line := range screenLines(m) {
		if x := strings.Index(ansi.Strip(line), "Keep Mine"); x >= 0 {
			m.Update(mouseAt(x+1, y, tea.MouseActionPress, tea.MouseButtonLeft))
			if e.Buf.String() != original {
				t.Fatalf("Keep Mine must not reload: buf has %q", e.Buf.String())
			}
			return
		}
	}
	t.Fatal("Keep Mine button not found")
}

// TestExternalChangeCleanAutoReloads checks that a clean (unmodified) buffer is
// still auto-reloaded without a prompt when there are no dirty conflicts.
func TestExternalChangeCleanAutoReloads(t *testing.T) {
	m, dir, _ := setup(t)
	m.Open(filepath.Join(dir, "a.txt"))

	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("auto reload\n"), 0o644)
	// Ensure buffer is clean.
	e := m.activeEditor()
	e.Buf.Dirty = false
	m.Update(watch.ChangedMsg{})

	if m.confirm != nil {
		t.Fatal("clean buffer external change must auto-reload without dialog")
	}
	if e.Buf.String() != "auto reload\n" {
		t.Fatalf("clean buf should reload, has %q", e.Buf.String())
	}
}

// TestExternalChangeDirtyDoesNotAutoReload checks that a dirty buffer is NOT
// silently reloaded — it must prompt instead.
func TestExternalChangeDirtyDoesNotAutoReload(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "a.txt")
	m.Open(path)
	e := m.activeEditor()
	e.Buf.Insert("mine ")
	original := e.Buf.String()

	os.WriteFile(path, []byte("external\n"), 0o644)
	m.Update(watch.ChangedMsg{})

	if m.confirm == nil {
		t.Fatal("dirty buffer + external change must open a dialog")
	}
	// Content must still be the user's edit.
	if e.Buf.String() != original {
		t.Fatalf("dirty buf must not be replaced before user chooses: has %q", e.Buf.String())
	}
}

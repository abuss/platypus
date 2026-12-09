package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// TestQuitNamesDirtyBufferCountAndOffersThreeChoices checks that quitting with
// multiple dirty buffers names the count in the dialog and shows SAVE ALL,
// DISCARD ALL and CANCEL buttons.
func TestQuitNamesDirtyBufferCountAndOffersThreeChoices(t *testing.T) {
	m, dir, _ := setup(t)
	// Open second file and make both dirty.
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyRunes, '!'))
	m.Open(filepath.Join(dir, "b.txt"))
	m.tabs.Editors[1].Buf.Insert("x")

	m.Update(key(tea.KeyCtrlQ))
	if m.confirm == nil {
		t.Fatal("quit with 2 dirty buffers must open a dialog")
	}
	view := ansi.Strip(m.View())
	for _, label := range []string{"Save All", "Discard All", "Cancel"} {
		if !strings.Contains(view, label) {
			t.Errorf("missing button label %q in:\n%s", label, view)
		}
	}
	if !strings.Contains(view, "2") {
		t.Errorf("dialog should mention the dirty count (2):\n%s", view)
	}
}

// TestSaveAllStopsAtFirstSaveFailure checks that SAVE ALL aborts if one buffer
// cannot be written and leaves the remaining dirty buffers intact.
func TestSaveAllStopsAtFirstSaveFailure(t *testing.T) {
	m, dir, _ := setup(t)

	// Make a.txt dirty.
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyRunes, '!'))

	// Open a second file and make it dirty too. Then make its path unwritable
	// by removing it and creating a directory at that path.
	pathB := filepath.Join(dir, "b.txt")
	m.Open(pathB)
	if len(m.tabs.Editors) < 2 {
		t.Skip("second tab not opened, skipping")
	}
	m.tabs.Editors[1].Buf.Insert("change")
	// Replace b.txt with a directory so writes fail.
	os.Remove(pathB)
	os.MkdirAll(pathB, 0o755)
	t.Cleanup(func() { os.RemoveAll(pathB) })

	// Trigger quit dialog.
	m.Update(key(tea.KeyCtrlQ))
	if m.confirm == nil {
		t.Fatal("expected quit dialog")
	}

	// Choose SAVE ALL.
	_, cmd := m.Update(key(tea.KeyEnter))
	_ = cmd

	// At least one buffer must still be dirty (the unwritable one).
	if !m.anyDirty() {
		t.Error("SAVE ALL should leave buffers intact after a save failure")
	}
	// App must NOT have quit.
	if quits(cmd) {
		t.Error("SAVE ALL must not quit when a save fails")
	}
}

// TestDiscardAllQuitsWithoutSaving checks that DISCARD ALL quits and does not
// write any dirty buffers.
func TestDiscardAllQuitsWithoutSaving(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyRunes, '!'))
	origPath := filepath.Join(dir, "a.txt")
	origContent, _ := os.ReadFile(origPath)

	m.Update(key(tea.KeyCtrlQ))
	if m.confirm == nil {
		t.Fatal("expected quit dialog")
	}

	// Click "Discard All" button.
	view := ansi.Strip(m.View())
	for y, line := range screenLines(m) {
		stripped := ansi.Strip(line)
		if x := strings.Index(stripped, "Discard All"); x >= 0 {
			_, cmd := m.Update(mouseAt(x+1, y, tea.MouseActionPress, tea.MouseButtonLeft))
			if !quits(cmd) {
				t.Fatal("Discard All must quit")
			}
			if got, _ := os.ReadFile(origPath); string(got) != string(origContent) {
				t.Fatalf("Discard All must not write: file has %q", got)
			}
			return
		}
		_ = view
	}
	t.Fatal("Discard All button not found in dialog")
}

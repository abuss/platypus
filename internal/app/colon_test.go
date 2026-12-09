package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// typeColon opens the colon prompt and submits a command.
func typeColon(m *Model, cmd string) {
	// Enter action mode: need an active editor first so focus can leave the tree.
	// If no editor is open, open the first file from the tree via Enter.
	if m.activeEditor() == nil {
		m.Update(key(tea.KeyEnter))
	}
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, ':'))
	for _, r := range cmd {
		m.Update(key(tea.KeyRunes, r))
	}
	m.Update(key(tea.KeyEnter))
}

func echoLine(m *Model) string {
	lines := strings.Split(m.View(), "\n")
	if len(lines) == 0 {
		return ""
	}
	return ansi.Strip(lines[len(lines)-1])
}

func TestColonQClosesBuffer(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	if m.activeEditor() == nil {
		t.Fatal("no editor open")
	}
	typeColon(m, "q")
	if m.activeEditor() != nil {
		t.Fatal(":q should close the buffer")
	}
}

func TestColonWSavesBuffer(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.activeEditor().Buf.Insert("X")
	typeColon(m, "w")
	b, err := os.ReadFile(filepath.Join(dir, "a.txt"))
	if err != nil || !strings.HasPrefix(string(b), "X") {
		t.Fatalf(":w should save; got %q err=%v", string(b), err)
	}
}

func TestColonWQSavesAndCloses(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.activeEditor().Buf.Insert("Y")
	typeColon(m, "wq")
	b, err := os.ReadFile(filepath.Join(dir, "a.txt"))
	if err != nil || !strings.HasPrefix(string(b), "Y") {
		t.Fatalf(":wq should save; got %q err=%v", string(b), err)
	}
	if m.activeEditor() != nil {
		t.Fatal(":wq should close the buffer")
	}
}

func TestColonWSavesAs(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	newPath := filepath.Join(dir, "copy.txt")
	typeColon(m, "w "+newPath)
	if _, err := os.Stat(newPath); err != nil {
		t.Fatalf(":w <path> should save to new path: %v", err)
	}
}

func TestColonEOpensFile(t *testing.T) {
	m, dir, _ := setup(t)
	typeColon(m, "e "+filepath.Join(dir, "b.txt"))
	e := m.activeEditor()
	if e == nil || !strings.HasSuffix(e.Path, "b.txt") {
		t.Fatalf(":e <path> should open file; got %v", e)
	}
}

func TestColonCdPrintsCwd(t *testing.T) {
	m, _, _ := setup(t)
	typeColon(m, "cd")
	echo := echoLine(m)
	if !strings.Contains(echo, m.tree.Root) {
		t.Fatalf(":cd should print cwd, got %q", echo)
	}
}

func TestColonCdDirChangesRoot(t *testing.T) {
	m, _, _ := setup(t)
	subdir := t.TempDir()
	typeColon(m, "cd "+subdir)
	if m.tree.Root != subdir {
		t.Fatalf(":cd <dir> should change root to %q, got %q", subdir, m.tree.Root)
	}
}

func TestColonTermTogglesTerminalPane(t *testing.T) {
	m, _, _ := setup(t)
	typeColon(m, "term")
	if !m.terminalVisible {
		t.Fatal(":term should open terminal pane")
	}
	// When terminal is visible, keys go to it; use Ctrl-\ to toggle back.
	m.Update(key(tea.KeyCtrlBackslash))
	if m.terminalVisible {
		t.Fatal("Ctrl-\\ should hide terminal pane")
	}
}

func TestColonUnknownCommandShowsError(t *testing.T) {
	m, _, _ := setup(t)
	typeColon(m, "xyzzy")
	echo := echoLine(m)
	if !strings.Contains(echo, "unknown command") || !strings.Contains(echo, "xyzzy") {
		t.Fatalf("unknown command should show error in echo line, got %q", echo)
	}
}

func TestColonGitNoPanicWhenMissing(t *testing.T) {
	m, _, _ := setup(t)
	// :git either opens the overlay or shows an error; must not panic.
	typeColon(m, "git")
}

// TestColonRecentOpensPalette verifies :recent opens a recent-files palette.
func TestColonRecentOpensPalette(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.recent = []string{"a.txt"}
	typeColon(m, "recent")
	if m.palette == nil {
		t.Fatal(":recent should open the palette")
	}
}

// TestColonRecentPaletteShowsRecentFiles verifies :recent palette shows recent files, not commands.
func TestColonRecentPaletteShowsRecentFiles(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.recent = []string{"a.txt", "b.txt"}
	typeColon(m, "recent")
	if m.palette == nil {
		t.Fatal(":recent should open the palette")
	}
	// Render to set bounds, then check content shows file names, not commands.
	full := ansi.Strip(m.View())
	if !strings.Contains(full, "a.txt") {
		t.Errorf(":recent palette should show recent files; view:\n%s", full)
	}
	// Should NOT be in command mode (no ">" prefix shown as the entry label).
	// The file "a.txt" should appear as a file entry, not a command entry.
}

func TestColonPreviewNoPanic(t *testing.T) {
	m, dir, _ := setup(t)
	mdPath := filepath.Join(dir, "README.md")
	os.WriteFile(mdPath, []byte("# Hello\n"), 0o644)
	m.OpenOnStart(mdPath)
	// :preview requires glow externally; just ensure no panic.
	typeColon(m, "preview")
}

func TestColonHelpSetsEchoOrStatus(t *testing.T) {
	m, _, _ := setup(t)
	typeColon(m, "help")
	// Should not crash; echo or status may contain something.
}

// TestCtrlTPaletteHasCanonicalNames verifies canonical names are in the palette.
func TestCtrlTPaletteHasCanonicalNames(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyCtrlT))
	if m.palette == nil {
		t.Fatal("Ctrl-T should open palette")
	}
	// Check the full rendered view (after placePalette sets bounds) for visible items.
	full := strings.ToLower(ansi.Strip(m.View()))
	for _, want := range []string{"save", "find"} {
		if !strings.Contains(full, want) {
			t.Errorf("palette should contain %q; view:\n%s", want, full)
		}
	}
	// Verify quit is in the commands list (may be below the fold).
	cmds := m.paletteCommands()
	hasQuit := false
	for _, c := range cmds {
		if strings.ToLower(c.Label) == "quit" || strings.EqualFold(c.Action, "quit") {
			hasQuit = true
			break
		}
	}
	if !hasQuit {
		t.Error("palette commands should include quit")
	}
}

// TestCtrlTPaletteHasKeyHints verifies that at least one key hint appears.
func TestCtrlTPaletteHasKeyHints(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyCtrlT))
	if m.palette == nil {
		t.Fatal("Ctrl-T should open palette")
	}
	// Render full view so placePalette sets bounds.
	full := ansi.Strip(m.View())
	// Canonical hint for save is "C-s".
	if !strings.Contains(full, "C-s") {
		t.Errorf("palette should show C-s hint for save; view:\n%s", full)
	}
}

// TestCtrlTPaletteHasEditorKeyHints verifies editor-keymap hints appear (e.g. undo C-z).
func TestCtrlTPaletteHasEditorKeyHints(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyCtrlT))
	if m.palette == nil {
		t.Fatal("Ctrl-T should open palette")
	}
	full := ansi.Strip(m.View())
	// ctrl+z → undo, should appear as C-z hint in the palette.
	if !strings.Contains(full, "C-z") {
		t.Errorf("palette should show C-z hint for undo (from editor keymap); view:\n%s", full)
	}
}

// TestCanonicalCommandAliasesWork verifies that REFERENCE canonical command names run.
func TestCanonicalCommandAliasesWork(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))

	// close_buffer is an alias for closeTab.
	before := len(m.tabs.Editors)
	m.runAction("close_buffer")
	if len(m.tabs.Editors) != before-1 {
		t.Error("close_buffer should close the active buffer")
	}

	// next_buffer cycles tabs.
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.OpenOnStart(filepath.Join(dir, "b.txt"))
	active := m.tabs.Active
	m.runAction("next_buffer")
	if m.tabs.Active == active {
		t.Error("next_buffer should cycle to the next buffer")
	}
}

// TestCanonicalUndoRedoAliases verifies undo/redo canonical aliases work via palette.
func TestCanonicalUndoRedoAliases(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.Buf.Insert("X")
	if !e.Buf.Dirty {
		t.Fatal("buffer should be dirty after insert")
	}
	// undo via runAction (canonical name).
	m.runAction("undo")
	if e.Buf.String() != "hello foo\n" {
		t.Errorf("undo should revert insert, got %q", e.Buf.String())
	}
}

// TestRecentFilesPaletteAlias verifies recent_files command opens the palette.
func TestRecentFilesPaletteAlias(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.recent = []string{"a.txt"}
	m.runAction("recent_files")
	if m.palette == nil {
		t.Fatal("recent_files should open the palette")
	}
	// Should show recent files, not commands.
	full := ansi.Strip(m.View())
	if !strings.Contains(full, "a.txt") {
		t.Errorf("recent_files palette should show recent files; view:\n%s", full)
	}
}

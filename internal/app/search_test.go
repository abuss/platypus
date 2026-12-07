package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
)

func typeAndFinishSearch(m *Model, text string) {
	var cmd tea.Cmd
	for _, r := range text {
		_, cmd = m.Update(key(tea.KeyRunes, r))
	}
	deliver(m, cmd)
}

func TestFindInFolderSearchesThatFolderAndOpensTheMatch(t *testing.T) {
	m, dir, _ := setup(t)
	lib := filepath.Join(dir, "lib", "x.go")
	os.MkdirAll(filepath.Dir(lib), 0o755)
	os.WriteFile(lib, []byte("package lib\n\nfunc Hello() {}\n"), 0o644)
	m.tree.Refresh()

	rightClick(m, 3, treeY(0))
	chooseMenuItem(t, m, m.cfg.Menus.ExplorerItem, "Find in Folder")
	if screen := screenText(m); !strings.Contains(screen, "Search text in lib/") {
		t.Fatalf("the search names its folder:\n%s", screen)
	}
	typeAndFinishSearch(m, "hello")
	screen := screenText(m)
	if !strings.Contains(screen, "lib/x.go:3  func Hello() {}") || strings.Contains(screen, "a.txt:1") {
		t.Fatalf("only the folder's matches show:\n%s", screen)
	}

	m.Update(key(tea.KeyEnter))
	if e := m.activeEditor(); e == nil || e.Path != lib || e.Buf.Cursor != (buffer.Pos{Row: 2, Col: 5}) {
		t.Fatalf("the match opens at its line and column, palette %v", m.palette != nil)
	}
}

func TestFindInFilesFromThePaletteSearchesTheProject(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyCtrlP))
	typeInto(m, ">find in files")
	m.Update(key(tea.KeyEnter))
	if screen := screenText(m); !strings.Contains(screen, "Search text in "+filepath.Base(dir)+"/") {
		t.Fatalf("the search names the project:\n%s", screen)
	}
	typeAndFinishSearch(m, "hello")
	if screen := screenText(m); !strings.Contains(screen, "a.txt:1  hello foo") {
		t.Fatalf("project matches show:\n%s", screen)
	}
}

func TestRightClickingTheProjectNameSearchesTheWholeProject(t *testing.T) {
	m, _, _ := setup(t)
	rightClick(m, 3, bodyTop)
	chooseMenuItem(t, m, m.cfg.Menus.ExplorerEmpty, "Find in Folder")
	typeAndFinishSearch(m, "hello")
	if !strings.Contains(screenText(m), "a.txt:1  hello foo") {
		t.Fatalf("project matches show:\n%s", screenText(m))
	}
}

func TestTypingAFileNameInThePaletteSearchesNoFiles(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyCtrlP))
	for _, r := range "a.txt" {
		if _, cmd := m.Update(key(tea.KeyRunes, r)); cmd != nil {
			t.Fatalf("typing %q in file mode started background work", r)
		}
	}
}

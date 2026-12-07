package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
)

func rightClick(m *Model, x, y int) {
	m.Update(mouseAt(x, y, tea.MouseActionPress, tea.MouseButtonRight))
}

func chooseMenuItem(t *testing.T, m *Model, items []config.MenuItem, label string) {
	t.Helper()
	if m.menu == nil {
		t.Fatal("no menu open")
	}
	i := slices.IndexFunc(items, func(item config.MenuItem) bool { return item.Label == label })
	x, y := m.menu.ItemPosition(i)
	m.Update(mouseAt(x, y, tea.MouseActionPress, tea.MouseButtonLeft))
}

func answerPrompt(t *testing.T, m *Model, text string) {
	t.Helper()
	if m.prompt == nil {
		t.Fatal("no prompt open")
	}
	m.Update(key(tea.KeyCtrlU))
	for _, r := range text {
		m.Update(key(tea.KeyRunes, r))
	}
	m.Update(key(tea.KeyEnter))
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestRightClickRenameFile(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(click(3, treeY(0)))
	rightClick(m, 3, treeY(0))
	chooseMenuItem(t, m, m.cfg.Menus.ExplorerItem, "Rename")
	answerPrompt(t, m, "c.txt")
	if exists(filepath.Join(dir, "a.txt")) || !exists(filepath.Join(dir, "c.txt")) {
		t.Fatal("file not renamed on disk")
	}
	if m.activeEditor().Path != filepath.Join(dir, "c.txt") {
		t.Fatalf("open tab not retargeted: %s", m.activeEditor().Path)
	}
}

func TestRightClickEmptySpaceCreatesFolderAndFile(t *testing.T) {
	m, dir, _ := setup(t)
	rightClick(m, 3, treeY(12))
	chooseMenuItem(t, m, m.cfg.Menus.ExplorerEmpty, "New Folder")
	answerPrompt(t, m, "lib")
	if !exists(filepath.Join(dir, "lib")) {
		t.Fatal("folder not created")
	}
	rightClick(m, 3, treeY(12))
	chooseMenuItem(t, m, m.cfg.Menus.ExplorerEmpty, "New File")
	answerPrompt(t, m, "lib/x.go")
	created := filepath.Join(dir, "lib", "x.go")
	if !exists(created) || m.activeEditor().Path != created {
		t.Fatal("new file should be created and opened")
	}
}

func TestDeleteAsksThenMovesToTrash(t *testing.T) {
	m, dir, _ := setup(t)
	m.trashDir = t.TempDir()
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyBackspace))
	if !exists(filepath.Join(dir, "b.txt")) {
		t.Fatal("delete must ask first")
	}
	chooseMenuItem(t, m, m.cfg.Menus.ConfirmDelete, "Move to Trash")
	if exists(filepath.Join(dir, "b.txt")) || !exists(filepath.Join(m.trashDir, "b.txt")) {
		t.Fatal("file should move to the trash")
	}
}

func TestCopyPathFromContextMenu(t *testing.T) {
	m, dir, clip := setup(t)
	rightClick(m, 3, treeY(1))
	chooseMenuItem(t, m, m.cfg.Menus.ExplorerItem, "Copy Relative Path")
	if clip.s != "b.txt" {
		t.Fatalf("clipboard %q", clip.s)
	}
	if row, _ := toastAt(m, "Copied relative path"); row != treeY(1)-2 {
		t.Fatalf("toast should sit right above b.txt's row, found at row %d", row)
	}
	rightClick(m, 3, treeY(1))
	chooseMenuItem(t, m, m.cfg.Menus.ExplorerItem, "Copy Full Path")
	if clip.s != filepath.Join(dir, "b.txt") {
		t.Fatalf("clipboard %q", clip.s)
	}
	if row, _ := toastAt(m, "Copied full path"); row != treeY(1)-2 {
		t.Fatalf("full path toast at row %d", row)
	}
}

func TestSuccessfulActionsStayQuiet(t *testing.T) {
	m, dir, _ := setup(t)
	m.trashDir = t.TempDir()
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyRunes, '!'))
	m.status = "save failed: disk full"
	m.Update(key(tea.KeyCtrlS))
	if m.status != "" {
		t.Fatalf("a successful save should clear the old message, got %q", m.status)
	}
	m.status = "earlier error"
	m.moveToTrash(filepath.Join(dir, "b.txt"))
	if m.status != "" {
		t.Fatalf("trashing should not leave a message, got %q", m.status)
	}
}

func TestEscClosesContextMenu(t *testing.T) {
	m, _, _ := setup(t)
	rightClick(m, 3, treeY(0))
	m.Update(key(tea.KeyEsc))
	if m.menu != nil {
		t.Fatal("esc should close the menu")
	}
}

func TestExplorerShowsFoldersCreatedOutsideTheIDE(t *testing.T) {
	dir := t.TempDir()
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	cmd := m.watcher.Wait()
	os.Mkdir(filepath.Join(dir, "made-elsewhere"), 0o755)
	drive(t, m, cmd, func(tea.Msg) bool { return strings.Contains(ansi.Strip(m.View()), "made-elsewhere") })
}

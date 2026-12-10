package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/icons"
)

func clickMenuTitle(t *testing.T, m *Model, title string) {
	t.Helper()
	x := strings.Index(ansi.Strip(m.menuBarView()), title)
	if x < 0 {
		t.Fatalf("no %q in menu bar", title)
	}
	m.Update(click(x+1, 0))
}

func TestMenuBarShowsTitlesOnTopRow(t *testing.T) {
	m, _, _ := setup(t)
	top := ansi.Strip(strings.Split(m.View(), "\n")[0])
	for _, title := range []string{"File", "Edit", "View", "Go"} {
		if !strings.Contains(top, title) {
			t.Errorf("top row %q lacks %s", top, title)
		}
	}
}

func TestMenuClicksStillWorkWhenSidebarIsHidden(t *testing.T) {
	m := openA(t)
	m.toggleTreeFocus()
	if m.sidebarVisible {
		t.Fatal("the sidebar should now be hidden")
	}
	clickMenuTitle(t, m, "Edit")
	if m.menu == nil {
		t.Fatalf("clicking Edit should open the menu, tabs left open: %d", len(m.tabs.Editors))
	}
}

func TestEditMenuSelectAll(t *testing.T) {
	m := openA(t)
	clickMenuTitle(t, m, "Edit")
	chooseMenuItem(t, m, m.cfg.Menus.MenuBar[1].Items, "Select All")
	if got := m.activeEditor().Buf.SelectedText(); got != "hello foo\n" {
		t.Fatalf("selected %q", got)
	}
}

func TestFileMenuNewFileAsksForName(t *testing.T) {
	m, _, _ := setup(t)
	clickMenuTitle(t, m, "File")
	chooseMenuItem(t, m, m.cfg.Menus.MenuBar[0].Items, "New File")
	if m.prompt == nil {
		t.Fatal("New File should prompt for a name")
	}
}

func TestClickingOpenTitleAgainClosesMenu(t *testing.T) {
	m, _, _ := setup(t)
	clickMenuTitle(t, m, "View")
	clickMenuTitle(t, m, "View")
	if m.menu != nil {
		t.Fatal("second click on the same title should close it")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
}

func TestToggleItemShowsACheckAndKeepsTheMenuOpen(t *testing.T) {
	m, _, _ := setup(t)
	before := m.cfg.Settings.ShowHiddenFiles
	clickMenuTitle(t, m, "View")
	hasCheck := func() bool { return strings.Contains(ansi.Strip(m.menu.View()), icons.UI().Check) }
	if hasCheck() != before {
		t.Fatal("the check should mirror the current setting")
	}
	chooseMenuItem(t, m, m.cfg.Menus.MenuBar[2].Items, "Hidden Files")
	if m.menu == nil || m.cfg.Settings.ShowHiddenFiles == before || hasCheck() == before {
		t.Fatal("toggling should flip the setting and its check while the menu stays open")
	}
}

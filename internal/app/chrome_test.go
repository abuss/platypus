package app

import (
	"platypus/config"
	"platypus/internal/icons"

	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func screenLines(m *Model) []string { return strings.Split(ansi.Strip(m.View()), "\n") }

func TestHoveringAMenuTitleHighlightsIt(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m, _, _ := setup(t)
	before := m.menuBarView()
	m.Update(mouseAt(2, 0, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.menuBarView() == before {
		t.Fatal("hovered title should be highlighted")
	}
}

func TestGapShowsAResizeHandleThatLightsUpOnHover(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	m := openA(t)
	handleX := m.sidebarWidth() + 1
	line := []rune(screenLines(m)[editorY(2)])
	if line[handleX] != '│' {
		t.Fatalf("no handle at column %d: %q", handleX, string(line))
	}
	before := m.View()
	m.Update(mouseAt(handleX, editorY(2), tea.MouseActionMotion, tea.MouseButtonNone))
	if m.View() == before {
		t.Fatal("hovering the handle should highlight it")
	}
}
func TestSidebarIsLabelledWithTheOpenedFolder(t *testing.T) {
	m, dir, _ := setup(t)
	lines := screenLines(m)
	if !strings.Contains(lines[bodyTop], filepath.Base(dir)+" ") || strings.Contains(lines[bodyTop], "Explorer") || strings.Contains(lines[bodyTop], "─") || strings.TrimSpace(lines[bodyTop+1]) != "│" {
		t.Fatalf("label row %q followed by %q", lines[bodyTop], lines[bodyTop+1])
	}
}

func TestFooterIsQuietText(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	line := statusLine(m)
	if !strings.Contains(line, "1:1") {
		t.Fatalf("the cursor position belongs on the right side: %q", line)
	}
	for _, clutter := range []string{"•", icons.UI().Settings, "UTF-8", "Palette", "plaintext"} {
		if strings.Contains(line, clutter) {
			t.Errorf("footer still shows %q", clutter)
		}
	}
}

func TestBarsHaveABlankRowBetweenThemAndTheBody(t *testing.T) {
	m := openA(t)
	lines := screenLines(m)
	for _, row := range []int{menuBarHeight, m.h - 3} {
		if strings.TrimSpace(strings.ReplaceAll(lines[row], icons.UI().Resize, "")) != "" {
			t.Errorf("row %d should be blank: %q", row, lines[row])
		}
	}
}

func TestTabsShareTheHeaderRowWithTheMenus(t *testing.T) {
	m := openTwoTabs(t)
	top := screenLines(m)[0]
	if !strings.HasPrefix(strings.TrimSpace(top), "File    Edit    View    Go") || !strings.Contains(top, "a.txt") || !strings.Contains(top, "b.txt") {
		t.Fatalf("header %q", top)
	}
	if bar := screenLines(m)[1]; strings.Contains(bar, "━") {
		t.Fatalf("no accent bar under tabs: %q", bar)
	}
}

func TestHidingTheMenuBarMovesTabsToTheLeft(t *testing.T) {
	shown := openTwoTabs(t)
	hidden := openTwoTabs(t)
	s := hidden.cfg.Settings
	s.MenuBar = false
	hidden.applySettings(s)
	before, after := screenLines(shown)[0], screenLines(hidden)[0]
	for _, title := range []string{"File", "Edit", "View", "Go"} {
		if strings.Contains(after, title) {
			t.Errorf("hidden header %q still shows %s", after, title)
		}
	}
	if !strings.Contains(after, "a.txt") || strings.Index(after, "a.txt") >= strings.Index(before, "a.txt") {
		t.Fatalf("tabs should start further left: %q then %q", after, before)
	}
}

func TestDraggingTheGapResizesTheSidebar(t *testing.T) {
	m := openA(t)
	m.cfg.Dir = t.TempDir()
	before := m.sidebarWidth()
	const dragStep = 4
	gap := before + 1
	m.Update(mouseAt(gap, editorY(3), tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(mouseAt(gap+dragStep, editorY(3), tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(mouseAt(gap+dragStep, editorY(3), tea.MouseActionRelease, tea.MouseButtonLeft))
	if m.sidebarWidth() != before+dragStep {
		t.Fatalf("width %d, want %d", m.sidebarWidth(), before+dragStep)
	}
	saved, _ := config.Load(m.cfg.Dir)
	if saved.Settings.SidebarWidth != before+dragStep {
		t.Fatalf("saved width %d", saved.Settings.SidebarWidth)
	}
}

func TestFileMenuShowsShortcuts(t *testing.T) {
	m := openA(t)
	clickMenuTitle(t, m, "File")
	for _, line := range screenLines(m) {
		if strings.Contains(line, "Save") && strings.Contains(line, "ctrl+s") {
			return
		}
	}
	t.Fatalf("Save row lacks ctrl+s:\n%s", strings.Join(screenLines(m), "\n"))
}

func TestOpeningAFileRevealsItInTheTree(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "pkg", "deep", "x.txt")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, []byte("x\n"), 0o644)
	m.Open(path)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	if m.tree.Active != path || m.tree.Nodes[m.tree.Cursor].Path != path {
		t.Fatalf("tree should reveal and mark %s", path)
	}
	if !strings.Contains(strings.Join(screenLines(m), "\n"), "x.txt") {
		t.Fatal("revealed file should be visible in the sidebar")
	}
}

func TestTabsScrollWithTheWheel(t *testing.T) {
	m, dir, _ := setup(t)
	for _, name := range []string{"one.txt", "two.txt", "three.txt", "four.txt", "five.txt", "six.txt"} {
		os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o644)
		m.Open(filepath.Join(dir, name))
	}
	m.View()
	if strings.Contains(screenLines(m)[0], "one.txt") {
		t.Skip("all tabs fit; widen the test")
	}
	for range 50 {
		m.Update(mouseAt(m.tabsX()+2, 0, tea.MouseActionPress, tea.MouseButtonWheelUp))
	}
	if !strings.Contains(screenLines(m)[0], "one.txt") {
		t.Fatalf("wheel up should scroll back to the first tab: %q", screenLines(m)[0])
	}
}

func TestResizeHandleRunsFromTheMenuRowWithAGrip(t *testing.T) {
	m := openA(t)
	m.cfg.Settings.SidebarWidth = m.menuBar.Width() + paneGap
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	column := ""
	for _, line := range screenLines(m)[:m.handleBottom()] {
		column += string([]rune(line)[m.handleX()])
	}
	resize, grip := icons.UI().Resize, icons.UI().Grip
	if !strings.HasPrefix(column, resize) || strings.Count(column, grip) != gripHeight {
		t.Fatalf("handle column %q", column)
	}
}

func TestPointerShapeFollowsWhatIsUnderTheMouse(t *testing.T) {
	m := openA(t)
	textX, textY := textCell(m, 0, 0)
	cases := []struct {
		x, y int
		want string
	}{
		{sidebarPadding + 1, treeY(0), pointerHand},
		{m.handleX(), editorY(2), pointerResize},
		{textX, textY, pointerText},
	}
	for _, c := range cases {
		m.Update(mouseAt(c.x, c.y, tea.MouseActionMotion, tea.MouseButtonNone))
		if m.pointer != c.want {
			t.Errorf("at %d,%d pointer %q, want %q", c.x, c.y, m.pointer, c.want)
		}
	}
}

func TestPaletteButtonInTheMenuRowOpensThePalette(t *testing.T) {
	m := openA(t)
	top := screenLines(m)[0]
	if !strings.Contains(top, "Go") || strings.Index(top, icons.UI().Palette) < strings.Index(top, "Go") {
		t.Fatalf("menu row %q should carry the palette button after the menus", top)
	}
	m.Update(click(m.paletteButtonX(), 0))
	if m.palette == nil {
		t.Fatal("clicking the button should open the palette")
	}
}

func TestSidebarCannotShrinkPastThePaletteButton(t *testing.T) {
	m := openA(t)
	m.cfg.Settings.SidebarWidth = 1
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	if m.paletteButtonX() < m.menuBar.Width()+paletteButtonGap {
		t.Fatalf("palette button at %d crowds the menus ending at %d", m.paletteButtonX(), m.menuBar.Width())
	}
}

func TestPaletteButtonFollowsTheSidebarEdge(t *testing.T) {
	m := openA(t)
	for _, width := range []int{m.minSidebarWidth(), m.minSidebarWidth() + 12} {
		m.cfg.Settings.SidebarWidth = width
		m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
		top, header := []rune(screenLines(m)[0]), []rune(screenLines(m)[bodyTop])
		if string(top[width-1-sidebarEdgeMargin]) != icons.UI().Palette || strings.TrimSpace(string(header[width-1-sidebarEdgeMargin:width])) != "" {
			t.Fatalf("width %d: the palette button sits at the sidebar edge, with nothing below it:\n%s\n%s", width, string(top), string(header))
		}
	}
}

func TestLongFolderNameIsCutToFitTheSidebar(t *testing.T) {
	dir := filepath.Join(t.TempDir(), strings.Repeat("a-very-long-project-name-", 4))
	os.MkdirAll(dir, 0o755)
	m := New(dir, &fakeClip{}, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	header, _, _ := strings.Cut(screenLines(m)[bodyTop], "│")
	if !strings.Contains(header, "…") {
		t.Fatalf("header %q", header)
	}
}

func TestITermIsAskedForPointersByTheX11NamesItKnows(t *testing.T) {
	m, _, _ := setup(t)
	m.UseX11PointerNames()
	m.Update(tea.MouseMsg{X: sidebarPadding + 1, Y: treeY(0), Action: tea.MouseActionMotion})
	if !strings.HasSuffix(m.View(), ansi.SetPointerShape("hand2")) {
		t.Fatal("a clickable row asks iTerm2 for hand2")
	}
}

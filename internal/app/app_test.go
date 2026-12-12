package app

import (
	"errors"
	"os/exec"
	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/update"
	"platypus/internal/watch"
	"slices"

	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type fakeClip struct{ s string }

func (f *fakeClip) ReadAll() (string, error) { return f.s, nil }
func (f *fakeClip) WriteAll(s string) error  { f.s = s; return nil }

const tabBarY = 0

func treeY(row int) int { return treeTop + row }

func editorY(row int) int { return editorTop + row }

func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }

func click(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
}

func setup(t *testing.T) (*Model, string, *fakeClip) {
	// macOS puts t.TempDir under /var/folders, whose long paths wrap the
	// 80-column views; keep temp paths short so layout stays predictable.
	t.Setenv("TMPDIR", "/tmp")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello foo\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("bbb\n"), 0o644)
	clip := &fakeClip{}
	m := New(dir, clip, config.Default())
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	return m, dir, clip
}

func TestCtrlEMovesToLineEndInEditMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Row: 0, Col: 0})
	m.Update(key(tea.KeyCtrlE))
	if e.Buf.Cursor != (buffer.Pos{Row: 0, Col: len(e.Buf.Lines[0])}) {
		t.Fatalf("Ctrl+E cursor got %v", e.Buf.Cursor)
	}
	if _, _, ok := e.Buf.Selection(); ok {
		t.Fatal("Ctrl+E should move, not select")
	}
}

func TestCtrlAMovesToLineStartInEditMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.GoTo(buffer.Pos{Row: 0, Col: 5})
	m.Update(key(tea.KeyCtrlA))
	if e.Buf.Cursor != (buffer.Pos{Row: 0, Col: 0}) {
		t.Fatalf("Ctrl+A cursor got %v", e.Buf.Cursor)
	}
	if _, _, ok := e.Buf.Selection(); ok {
		t.Fatal("Ctrl+A should move, not select all")
	}
}

func TestOpenEditSaveQuitGuard(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyRunes, '!'))
	if _, cmd := m.Update(key(tea.KeyCtrlQ)); cmd != nil {
		t.Fatal("quit with unsaved changes must ask first")
	}
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyCtrlS))
	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(b) != "!hello foo\n" {
		t.Fatalf("saved %q", b)
	}
	if _, cmd := m.Update(key(tea.KeyCtrlQ)); cmd == nil {
		t.Fatal("quit after save should exit")
	}
}

func keepFromTree(m *Model, row int) {
	m.Update(click(3, treeY(row)))
	m.Update(click(3, treeY(row)))
}

func TestMouseTreeAndTabs(t *testing.T) {
	m, _, _ := setup(t)
	keepFromTree(m, 0)
	keepFromTree(m, 1)
	if len(m.tabs.Editors) != 2 || m.tabs.Active != 1 {
		t.Fatalf("tabs %d active %d", len(m.tabs.Editors), m.tabs.Active)
	}
	m.View()
	first := m.tabs.Span(0)
	m.Update(click(m.editorX()+first.Start+1, tabBarY))
	if m.tabs.Active != 0 {
		t.Fatal("clicking a tab should activate it")
	}
	m.Update(key(tea.KeyRunes, 'x'))
	m.View()
	closeX := m.editorX() + m.tabs.Span(0).End - 2
	m.Update(click(closeX, tabBarY))
	if len(m.tabs.Editors) != 2 {
		t.Fatal("closing a dirty tab must ask first")
	}
	m.Update(click(closeX, tabBarY))
	if len(m.tabs.Editors) != 1 {
		t.Fatal("second click should close")
	}
}

func TestFindPrompt(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyCtrlF))
	m.Update(key(tea.KeyRunes, 'f', 'o', 'o'))
	m.Update(key(tea.KeyEnter))
	if got := m.activeEditor().Buf.SelectedText(); got != "foo" {
		t.Fatalf("find selected %q", got)
	}
	if !strings.Contains(m.View(), "1 of 1") {
		t.Fatal("prompt should show which match is selected")
	}
	m.Update(key(tea.KeyEsc))
	if m.focus != focusEditor || m.activeEditor().Query != "" {
		t.Fatal("esc should close find")
	}
}

func TestClipboard(t *testing.T) {
	m, _, clip := setup(t)
	m.Update(key(tea.KeyEnter))
	m.activeEditor().Buf.Select(buffer.Pos{}, m.activeEditor().Buf.End())
	m.Update(key(tea.KeyCtrlX))
	if clip.s != "hello foo\n" || m.activeEditor().Buf.String() != "" {
		t.Fatalf("cut: clip %q buf %q", clip.s, m.activeEditor().Buf.String())
	}
	m.Update(key(tea.KeyCtrlV))
	m.Update(key(tea.KeyCtrlV))
	if got := m.activeEditor().Buf.String(); got != "hello foo\nhello foo\n" {
		t.Fatalf("paste: %q", got)
	}
}

func TestViewFitsScreen(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	lines := strings.Split(m.View(), "\n")
	if len(lines) != 20 {
		t.Fatalf("height %d", len(lines))
	}
	for i, l := range lines {
		if w := lipgloss.Width(l); w != 80 {
			t.Fatalf("line %d width %d", i, w)
		}
	}
}

func TestManyTabsStayOnOneRow(t *testing.T) {
	m, dir, _ := setup(t)
	for i := 0; i < 15; i++ {
		p := filepath.Join(dir, strings.Repeat("x", 8)+string(rune('a'+i))+".txt")
		os.WriteFile(p, []byte("x"), 0o644)
		m.Open(p)
	}
	m.tabs.Active = 7
	lines := strings.Split(m.View(), "\n")
	if len(lines) != 20 {
		t.Fatalf("height %d, tab bar must not wrap", len(lines))
	}
	if !strings.Contains(lines[tabBarY], "xxxxxxxxh.txt") {
		t.Fatalf("active tab not visible in bar: %q", lines[tabBarY])
	}
	if !strings.Contains(lines[editorY(0)], "1 "+icons.UI().GutterRule+" x") {
		t.Fatalf("editor should start right below the tab bar: %q", lines[editorY(0)])
	}
}

func mouseAt(x, y int, action tea.MouseAction, button tea.MouseButton) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Action: action, Button: button}
}

func textCell(m *Model, col, row int) (x, y int) {
	return m.editorX() + m.activeEditor().GutterWidth() + col, editorY(row)
}

func openA(t *testing.T) *Model {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	return m
}

func TestCtrlClickWithoutLanguageServerExplains(t *testing.T) {
	m := openA(t)
	x, y := textCell(m, 6, 0)
	press := mouseAt(x, y, tea.MouseActionPress, tea.MouseButtonLeft)
	press.Ctrl = true
	m.Update(press)
	if m.status != "no language server for this file" {
		t.Fatalf("status %q", m.status)
	}
	if m.activeEditor().Buf.Cursor.Col != 6 {
		t.Fatal("ctrl+click should still move the cursor")
	}
}

func TestPointerRestingOnTextSchedulesHover(t *testing.T) {
	m := openA(t)
	x, y := textCell(m, 1, 0)
	_, cmd := m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))
	if cmd == nil || m.lsp.HoverTarget().Col != 1 {
		t.Fatal("motion over text should schedule a hover")
	}
	_, cmd = m.Update(mouseAt(m.editorX(), y, tea.MouseActionMotion, tea.MouseButtonNone))
	if cmd != nil {
		t.Fatal("motion over the gutter should not hover")
	}
}

func TestDragInEditorSelectsThroughApp(t *testing.T) {
	m := openA(t)
	x0, y := textCell(m, 0, 0)
	x1, _ := textCell(m, 5, 0)
	m.Update(mouseAt(x0, y, tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(mouseAt(x1, y, tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(mouseAt(x1, 30, tea.MouseActionRelease, tea.MouseButtonNone))
	if got := m.activeEditor().Buf.SelectedText(); got != "hello" {
		t.Fatalf("selected %q", got)
	}
}

func TestWheelOverTreeScrollsTree(t *testing.T) {
	m, dir, _ := setup(t)
	for i := 0; i < 30; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%02d.txt", i)), nil, 0o644)
	}
	m.tree.Refresh()
	m.Update(mouseAt(3, 5, tea.MouseActionPress, tea.MouseButtonWheelDown))
	if m.tree.FirstVisible != 3 {
		t.Fatalf("tree scrolled to %d", m.tree.FirstVisible)
	}
}

func TestClickOnStatusBarDoesNothing(t *testing.T) {
	m := openA(t)
	before := m.activeEditor().Buf.Cursor
	m.Update(mouseAt(40, 19, tea.MouseActionPress, tea.MouseButtonLeft))
	if m.activeEditor().Buf.Cursor != before || m.focus != focusEditor {
		t.Fatal("status bar click changed state")
	}
}

func TestApplyingSettingsUpdatesUIAndSavesFile(t *testing.T) {
	m := openA(t)
	m.cfg.Dir = t.TempDir()
	changed := m.cfg.Settings
	width := m.minSidebarWidth() + 5
	changed.SidebarWidth = width
	changed.ShowHiddenFiles = true
	m.applySettings(changed)
	if m.editorX() != width+paneGap || !m.tree.ShowHidden {
		t.Fatal("settings not applied to the UI")
	}
	saved, err := config.Load(m.cfg.Dir)
	if err != nil || saved.Settings.SidebarWidth != width {
		t.Fatalf("settings not saved: %v", err)
	}
}

func TestGlobalShortcutsComeFromKeymap(t *testing.T) {
	m := openA(t)
	m.cfg.Keymap.Global = map[string]string{"ctrl+t": "save"}
	m.Update(key(tea.KeyRunes, 'Z'))
	m.Update(key(tea.KeyCtrlT))
	if m.activeEditor().Buf.Dirty {
		t.Fatal("ctrl+t mapped to save should have saved")
	}
}

func openTwoTabs(t *testing.T) *Model {
	m, _, _ := setup(t)
	keepFromTree(m, 0)
	keepFromTree(m, 1)
	m.View()
	return m
}

func tabNames(m *Model) string {
	var names []string
	for _, e := range m.tabs.Editors {
		names = append(names, filepath.Base(e.Path))
	}
	return strings.Join(names, ",")
}

func tabCenter(m *Model, i int) int {
	return m.editorX() + (m.tabs.Span(i).Start+m.tabs.Span(i).End)/2 - 2
}

func TestDraggingATabReordersTabs(t *testing.T) {
	m := openTwoTabs(t)
	m.Update(mouseAt(tabCenter(m, 0), tabBarY, tea.MouseActionPress, tea.MouseButtonLeft))
	m.Update(mouseAt(tabCenter(m, 1), tabBarY, tea.MouseActionMotion, tea.MouseButtonLeft))
	m.Update(mouseAt(tabCenter(m, 1), tabBarY, tea.MouseActionRelease, tea.MouseButtonNone))
	if got := tabNames(m); got != "b.txt,a.txt" {
		t.Fatalf("order %s", got)
	}
	if filepath.Base(m.activeEditor().Path) != "a.txt" {
		t.Fatal("the dragged tab should stay active")
	}
}

func TestHoveringATabHighlightsItsCloseMark(t *testing.T) {
	m := openTwoTabs(t)
	before := m.tabs.Label(0)
	m.Update(mouseAt(tabCenter(m, 0), tabBarY, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.tabs.Hovered() != 0 || m.tabs.Label(0) == before {
		t.Fatal("hovered tab should render differently")
	}
	m.Update(mouseAt(tabCenter(m, 0), 5, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.tabs.Hovered() != -1 {
		t.Fatal("leaving the tab bar clears hover")
	}
}

func TestMiddleClickClosesTab(t *testing.T) {
	m := openTwoTabs(t)
	m.Update(mouseAt(tabCenter(m, 0), tabBarY, tea.MouseActionPress, tea.MouseButtonMiddle))
	if tabNames(m) != "b.txt" {
		t.Fatalf("tabs %s", tabNames(m))
	}
}

func TestUnsavedTabShowsItsMarkAndKeepsCloseButton(t *testing.T) {
	m := openA(t)
	m.Update(key(tea.KeyRunes, 'x'))
	label := ansi.Strip(m.tabs.Label(0))
	if !strings.Contains(label, "a.txt"+editor.UnsavedMark(true)) || !strings.Contains(label, "×") {
		t.Fatalf("label %q", label)
	}
	if !strings.Contains(ansi.Strip(m.View()), "a.txt"+editor.UnsavedMark(true)) {
		t.Fatal("status bar should mark the unsaved file too")
	}
}

func TestEmptyProjectJustSaysNothingHere(t *testing.T) {
	m, dir, _ := setup(t)
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Nothing here") || strings.Contains(view, "~~~~") {
		t.Fatalf("empty state:\n%s", view)
	}
	for _, line := range strings.Split(view, "\n") {
		if _, editorSide, split := strings.Cut(line, "│"); split && strings.Contains(strings.ToUpper(editorSide), strings.ToUpper(filepath.Base(dir))) {
			t.Fatalf("the empty editor area should not repeat the folder name: %q", editorSide)
		}
	}
}

func TestSidebarShrinksOnNarrowWindowsButNotPastItsMinimum(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 50, Height: 20})
	if m.sidebarWidth() != max(m.minSidebarWidth(), 50-paneGap-minEditorWidth) {
		t.Fatalf("sidebar %d at 50 columns", m.sidebarWidth())
	}
	for i, line := range strings.Split(m.View(), "\n") {
		if w := lipgloss.Width(line); w != 50 {
			t.Fatalf("line %d is %d wide", i, w)
		}
	}
	m.cfg.Settings.SidebarWidth = m.minSidebarWidth() + 10
	m.Update(tea.WindowSizeMsg{Width: 200, Height: 20})
	if m.sidebarWidth() != m.cfg.Settings.SidebarWidth {
		t.Fatal("wide windows use the configured width")
	}
}

func TestTabsShowTheFileIcon(t *testing.T) {
	m := openTwoTabs(t)
	label := ansi.Strip(m.tabs.Label(0))
	if strings.TrimSpace(label) != icons.For("a.txt", false, false).Glyph+" a.txt ×" {
		t.Fatalf("label %q", label)
	}
	if m.tabs.Label(1) == m.tabs.Label(0) {
		t.Fatal("active tab must look different")
	}
}

func TestSavedKeybindingsApplyToEditorTreeAndFile(t *testing.T) {
	m := openA(t)
	m.cfg.Dir = t.TempDir()
	k := m.cfg.Keymap
	k.Editor = map[string]string{"ctrl+j": "selectAll"}
	m.applyKeymap(k)
	m.Update(key(tea.KeyCtrlJ))
	if m.activeEditor().Buf.SelectedText() != "hello foo\n" {
		t.Fatal("editor should use the new binding")
	}
	saved, err := config.Load(m.cfg.Dir)
	if err != nil || saved.Keymap.Editor["ctrl+j"] != "selectAll" {
		t.Fatalf("keymap not saved: %v", err)
	}
}

func goFileOpen(t *testing.T) *Model {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nfunc Hello() {}\n"), 0o644)
	m.Open(path)
	m.View()
	return m
}

func moveWith(m *Model, x, y int, modifier string) {
	msg := mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone)
	msg.Ctrl, msg.Alt = modifier == "ctrl", modifier == "alt"
	m.Update(msg)
}

func TestHoldingCtrlOverAnIdentifierUnderlinesIt(t *testing.T) {
	m := goFileOpen(t)
	x, y := textCell(m, 7, 2)
	moveWith(m, x, y, "ctrl")
	if start, end, ok := m.activeEditor().Link(); !ok || start.Col != 5 || end.Col != 10 {
		t.Fatalf("link %v-%v %v, want Hello", start, end, ok)
	}
	moveWith(m, x, y, "")
	if _, _, ok := m.activeEditor().Link(); ok {
		t.Fatal("releasing ctrl should drop the underline")
	}
}

func TestDefinitionModifierIsAKeybinding(t *testing.T) {
	m := goFileOpen(t)
	delete(m.cfg.Keymap.Editor, "ctrl+click")
	m.cfg.Keymap.Editor["alt+click"] = "goToDefinition"
	x, y := textCell(m, 7, 2)
	moveWith(m, x, y, "ctrl")
	if _, _, ok := m.activeEditor().Link(); ok {
		t.Fatal("ctrl is no longer the modifier")
	}
	moveWith(m, x, y, "alt")
	if _, _, ok := m.activeEditor().Link(); !ok {
		t.Fatal("alt should now underline")
	}
}

func TestCtrlHoverOnAGoImportUnderlinesTheWholePath(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "x.go")
	os.WriteFile(path, []byte("package x\n\nimport (\n\t\"fmt\"\n\tstr \"github.com/a/b-c\"\n)\n"), 0o644)
	m.Open(path)
	m.View()
	x, y := textCell(m, 18, 4)
	moveWith(m, x, y, "ctrl")
	start, end, ok := m.activeEditor().Link()
	if !ok || start.Col != 6 || end.Col != 22 {
		t.Fatalf("link %v-%v %v, want the whole import path", start, end, ok)
	}
}

func TestSettingsDropdownOverlaysWithoutBreakingLines(t *testing.T) {
	m := openA(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}, Alt: true})
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyEnter))
	view := m.View()
	if _, _, _, open := m.settings.Dropdown(); !open {
		t.Fatal("enter on Syntax theme should open its dropdown")
	}
	lines := strings.Split(view, "\n")
	if len(lines) != 30 || !strings.Contains(ansi.Strip(view), "abap") {
		t.Fatalf("dropdown should overlay the screen:\n%s", ansi.Strip(view))
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w != 100 {
			t.Fatalf("line %d is %d wide", i, w)
		}
	}
}

func openSettingsModal(t *testing.T) *Model {
	t.Helper()
	m := openTwoTabs(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 34})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}, Alt: true})
	m.View()
	return m
}

func TestSettingsOpenAsAModalOverTheAppAndEscClosesIt(t *testing.T) {
	m := openSettingsModal(t)
	screen := screenText(m)
	for _, want := range []string{"File", "Settings", "Keybindings", "Syntax theme", "╭", "╰"} {
		if !strings.Contains(screen, want) {
			t.Errorf("missing %q:\n%s", want, screen)
		}
	}
	m.Update(key(tea.KeyEsc))
	if m.settings != nil || strings.Contains(screenText(m), "Keybindings") {
		t.Fatal("esc should close the modal")
	}
}

func TestClickingASectionInTheModalShowsIt(t *testing.T) {
	m := openSettingsModal(t)
	sections := m.settingsWindow().Sections()
	m.Update(click(sections.X, sections.Y+1))
	if !strings.Contains(screenText(m), "Tab width") {
		t.Fatal("clicking Editor should show its settings")
	}
	m.Update(click(sections.X, sections.Y+m.settings.SectionCount()+1))
	m.View()
	if m.settings == nil {
		t.Fatal("clicking empty space inside the modal keeps it open")
	}
}

func TestModalHeaderAndOutsideClicksClose(t *testing.T) {
	m := openSettingsModal(t)
	in := m.settingsWindow().Inner()
	if !strings.Contains(screenLines(m)[in.Y], icons.UI().Back+"  Settings") {
		t.Fatalf("header row %q", screenLines(m)[in.Y])
	}
	m.Update(click(in.X, in.Y))
	if m.settings != nil {
		t.Fatal("clicking the header should close settings")
	}
	m = openSettingsModal(t)
	active := m.tabs.Active
	m.Update(click(m.tabsX()+2, 0))
	if m.settings != nil || m.tabs.Active != active {
		t.Fatal("a click outside the modal closes it without reaching the tabs")
	}
}

func TestSettingsModalLocksTheTabs(t *testing.T) {
	m := openSettingsModal(t)
	active := m.tabs.Active
	m.Update(key(tea.KeyCtrlW))
	m.Update(key(tea.KeyCtrlCloseBracket))
	if len(m.tabs.Editors) != 2 || m.tabs.Active != active {
		t.Fatalf("tab keys reached the app behind the modal: %d tabs, active %d", len(m.tabs.Editors), m.tabs.Active)
	}
}

func TestSingleClicksInTheTreeShareOnePreviewTab(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(click(3, treeY(0)))
	m.Update(click(3, treeY(1)))
	if len(m.tabs.Editors) != 1 || !m.tabs.IsPreview(0) || filepath.Base(m.activeEditor().Path) != "b.txt" {
		t.Fatalf("tabs %s, preview %v", tabNames(m), m.tabs.IsPreview(0))
	}
	m.View()
	if !strings.Contains(screenLines(m)[0], icons.UI().PreviewTab) {
		t.Fatal("the preview tab shows its icon")
	}
}

func TestDoubleClickingAPreviewTabKeepsIt(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(click(3, treeY(0)))
	m.View()
	m.Update(click(tabCenter(m, 0), tabBarY))
	m.Update(click(tabCenter(m, 0), tabBarY))
	m.Update(click(3, treeY(1)))
	if len(m.tabs.Editors) != 2 {
		t.Fatalf("double-clicking the tab should keep it: %s", tabNames(m))
	}
}

func TestTypingKeepsThePreviewTab(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(click(3, treeY(0)))
	m.Update(click(textCell(m, 0, 0)))
	m.Update(key(tea.KeyRunes, 'x'))
	m.Update(click(3, treeY(1)))
	if len(m.tabs.Editors) != 2 || m.tabs.IsPreview(0) {
		t.Fatalf("an edited preview should become a normal tab: %s", tabNames(m))
	}
}

func dirtyQuitDialog(t *testing.T) (*Model, string) {
	t.Helper()
	m, dir, _ := setup(t)
	m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyRunes, '!'))
	m.Update(key(tea.KeyCtrlQ))
	if m.confirm == nil {
		t.Fatal("quitting with unsaved changes should open a dialog")
	}
	return m, filepath.Join(dir, "a.txt")
}

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestQuitWithUnsavedChangesAsksAndNamesTheFiles(t *testing.T) {
	m, _ := dirtyQuitDialog(t)
	view := ansi.Strip(m.View())
	for _, label := range []string{"Save All", "Discard All", "Cancel"} {
		if !strings.Contains(view, label) {
			t.Errorf("missing button label %q", label)
		}
	}
	if !strings.Contains(view, "1 unsaved") || !strings.Contains(view, "a.txt") {
		t.Fatalf("dialog should ask and name the file:\n%s", view)
	}
	if _, cmd := m.Update(key(tea.KeyCtrlQ)); quits(cmd) {
		t.Fatal("a second ctrl+q must not slip past the dialog")
	}
	m.Update(key(tea.KeyEsc))
	if m.confirm != nil || !m.activeEditor().Buf.Dirty {
		t.Fatal("esc cancels and keeps the edit")
	}
}

func TestEnterSavesEverythingThenQuits(t *testing.T) {
	m, path := dirtyQuitDialog(t)
	_, cmd := m.Update(key(tea.KeyEnter))
	if b, _ := os.ReadFile(path); string(b) != "!hello foo\n" || !quits(cmd) {
		t.Fatalf("saved %q, quit %v", b, quits(cmd))
	}
}

func TestQuitWithoutSavingLeavesTheFileAsItWas(t *testing.T) {
	m, path := dirtyQuitDialog(t)
	for y, line := range screenLines(m) {
		if x := strings.Index(line, "Discard"); x >= 0 {
			m.Update(mouseAt(len([]rune(line[:x]))+1, y, tea.MouseActionMotion, tea.MouseButtonNone))
			if m.pointer != pointerHand {
				t.Fatal("a dialog button should show the hand pointer")
			}
			_, cmd := m.Update(mouseAt(len([]rune(line[:x]))+1, y, tea.MouseActionPress, tea.MouseButtonLeft))
			if b, _ := os.ReadFile(path); string(b) != "hello foo\n" || !quits(cmd) {
				t.Fatalf("file %q, quit %v", b, quits(cmd))
			}
			return
		}
	}
	t.Fatal("no Discard button")
}

func TestOpenFilesFollowChangesMadeOutsideTie(t *testing.T) {
	m, dir, _ := setup(t)
	m.Open(filepath.Join(dir, "a.txt"))
	m.Open(filepath.Join(dir, "b.txt"))
	clean, dirty := m.tabs.Editors[0], m.tabs.Editors[1]
	dirty.Buf.Insert("mine ")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed outside\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("also changed\n"), 0o644)
	m.Update(watch.ChangedMsg{})
	if clean.Buf.String() != "changed outside\n" {
		t.Fatalf("clean tab should reload, has %q", clean.Buf.String())
	}
	if !strings.HasPrefix(dirty.Buf.String(), "mine ") {
		t.Fatalf("unsaved edits must win, has %q", dirty.Buf.String())
	}
}

func TestGitFolderIsWatchedSoOutsideCommitsShowUp(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".git", "refs", "heads"), 0o755)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	if !slices.Contains(m.watcher.Watching(), filepath.Join(dir, ".git")) {
		t.Fatalf("watching %v", m.watcher.Watching())
	}
}

func TestComingBackToTieRefreshesGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("one\n"), 0o644)
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-qm", "init"}} {
		exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).Run()
	}
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	os.WriteFile(file, []byte("changed elsewhere\n"), 0o644)
	_, cmd := m.Update(tea.FocusMsg{})
	drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(gitStatusMsg); return ok })
	if m.gitChanged != 1 {
		t.Fatalf("changed files %d after regaining focus", m.gitChanged)
	}
}

func TestUpdateDialogShowsInstallingUntilTheInstallFinishes(t *testing.T) {
	for _, finished := range []tea.Msg{update.InstalledMsg{Version: "v9.0.0"}, update.FailedMsg{Err: errors.New("offline")}} {
		m, _, _ := setup(t)
		m.Update(update.AvailableMsg{Release: update.Release{Version: "v9.0.0"}})
		if m.confirm == nil {
			t.Fatal("an available update should be offered")
		}
		m.Update(key(tea.KeyEnter))
		if m.confirm == nil || !strings.Contains(ansi.Strip(m.View()), "Installing platypus v9.0.0") {
			t.Fatalf("the dialog should stay open while installing:\n%s", ansi.Strip(m.View()))
		}
		for _, k := range []tea.KeyType{tea.KeyEnter, tea.KeyEsc} {
			m.Update(key(k))
		}
		if m.confirm == nil {
			t.Fatal("keys must not close the dialog mid-install")
		}
		m.Update(finished)
		if m.confirm != nil {
			t.Fatalf("the dialog should close once %T arrives", finished)
		}
	}
}

func TestCtrlSlashTogglesALineCommentForTheFileType(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "run.sh")
	os.WriteFile(path, []byte("echo hi\n"), 0o644)
	m.Open(path)
	m.Update(key(tea.KeyCtrlUnderscore))
	if got := m.activeEditor().Buf.String(); got != "# echo hi\n" {
		t.Fatalf("got %q", got)
	}
}

func TestWithoutNerdFontsTheScreenHasNoGlyphTheTerminalCannotDraw(t *testing.T) {
	m, _, _ := setup(t)
	m.UsePlainGlyphs()
	m.Update(key(tea.KeyEnter))
	if i := strings.IndexFunc(m.View(), func(r rune) bool { return r >= 0xe000 && r <= 0xf8ff || r >= 0xf0000 && r <= 0xfffff }); i >= 0 {
		t.Fatalf("nerd glyph left in the screen at byte %d", i)
	}
}

func TestUserIconsApply(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "icons.json"), []byte(`{"byExtension": {".txt": {"glyph": "T", "color": "#fff"}}}`), 0o644)
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer icons.Configure(config.Default().Icons)
	New(t.TempDir(), &fakeClip{}, cfg)
	if got := icons.For("a.txt", false, false).Glyph; got != "T" {
		t.Fatalf("glyph %q", got)
	}
}

type nothingHappened struct{}

func TestLargeFilesGetTheirColoursFromTheBackground(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "big.go")
	os.WriteFile(path, []byte("package main\n"+strings.Repeat("var x = 1 // filler\n", 5000)), 0o644)
	m.Open(path)
	uncoloured := m.View()

	_, work := m.Update(nothingHappened{})
	deliver(m, work)

	if m.View() == uncoloured {
		t.Fatal("the large file should be coloured once the background work is in")
	}
}

func TestATinyWindowDoesNotCrash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	os.WriteFile(path, []byte("hello\n"), 0o644)
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	deliver(m, m.Open(path))
	for height := range 6 {
		m.Update(tea.WindowSizeMsg{Width: 140, Height: height})
		m.View()
	}
}

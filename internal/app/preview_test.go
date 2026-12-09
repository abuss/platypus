package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
	"platypus/internal/icons"
)

func openMarkdown(t *testing.T, text string) *Model {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "README.md")
	os.WriteFile(path, []byte(text), 0o644)
	m.Open(path)
	m.View()
	return m
}

func screenText(m *Model) string { return strings.Join(screenLines(m), "\n") }

func TestMarkdownOpensRenderedAndTogglesToCode(t *testing.T) {
	m := openMarkdown(t, "# Title\n\nSome **bold** words.\n")
	if strings.Contains(screenText(m), "# Title") || strings.Contains(screenText(m), "**bold**") || !strings.Contains(screenText(m), "Title") {
		t.Fatalf("markdown should open rendered:\n%s", screenText(m))
	}
	m.togglePreview(m.activeEditor())
	if !strings.Contains(screenText(m), "# Title") {
		t.Fatal("toggling shows the code")
	}
	m.togglePreview(m.activeEditor())
	if strings.Contains(screenText(m), "# Title") {
		t.Fatal("toggling again returns to the preview")
	}
}

func TestMarkdownPreviewReplacesInPlace(t *testing.T) {
	m := openMarkdown(t, "# Title\n\nSome **bold** words.\n")
	e := m.activeEditor()
	if len(m.tabs.Editors) != 1 {
		t.Fatalf("previewing must not add a buffer: %d tabs", len(m.tabs.Editors))
	}
	m.togglePreview(e)
	if len(m.tabs.Editors) != 1 || m.activeEditor() != e {
		t.Fatal("toggling to code must reuse the same buffer, not stack a pane")
	}
	e.Buf.MoveTo(buffer.Pos{Row: 2, Col: len("Some **bold** words.")}, false)
	e.Buf.Insert(" More")
	m.togglePreview(e)
	if text := screenText(m); strings.Contains(text, "# Title") || !strings.Contains(text, "More") {
		t.Fatalf("the preview must re-render the edited buffer in place:\n%s", text)
	}
}

func TestJSONOpensPrettyPrinted(t *testing.T) {
	m, dir, _ := setup(t)
	path := filepath.Join(dir, "data.json")
	os.WriteFile(path, []byte(`{"name":"platypus","tags":["go"]}`), 0o644)
	m.Open(path)
	if text := screenText(m); strings.Contains(text, `{"name"`) || !strings.Contains(text, `"name": "platypus"`) {
		t.Fatalf("json should open as an indented preview:\n%s", text)
	}
}

func TestHeaderOffersCodeAndPreviewOnlyForMarkdown(t *testing.T) {
	m := openMarkdown(t, "# Title\n")
	header := screenLines(m)[0]
	x := strings.Index(header, icons.UI().Code)
	previewAt := strings.Index(header, icons.UI().Preview)
	if x < 0 || previewAt < 0 || previewAt > x || strings.Contains(header, "Code") {
		t.Fatalf("header should show preview then code as icons: %q", header)
	}
	m.Update(click(len([]rune(header[:x]))+1, 0))
	if !strings.Contains(screenText(m), "# Title") {
		t.Fatal("clicking Code should switch to the code")
	}
	m.Open(filepath.Join(m.tree.Root, "a.txt"))
	m.View()
	if strings.Contains(screenLines(m)[0], icons.UI().Preview) {
		t.Fatal("non-markdown files have no preview switch")
	}
}

func TestPreviewIsReadOnlyAndScrolls(t *testing.T) {
	m := openMarkdown(t, "# Top\n\n"+strings.Repeat("paragraph\n\n", 40))
	m.Update(key(tea.KeyRunes, 'x'))
	if strings.HasPrefix(m.activeEditor().Buf.String(), "x") {
		t.Fatal("typing must not edit the file in preview")
	}
	for range 5 {
		m.Update(key(tea.KeyPgDown))
	}
	if strings.Contains(bodyText(m), "Top") {
		t.Fatal("page down should scroll the preview")
	}
	m.Update(mouseAt(m.editorX()+5, editorY(2), tea.MouseActionPress, tea.MouseButtonWheelUp))
	for range 40 {
		m.Update(mouseAt(m.editorX()+5, editorY(2), tea.MouseActionPress, tea.MouseButtonWheelUp))
	}
	if !strings.Contains(bodyText(m), "Top") {
		t.Fatal("wheel up should scroll back to the top")
	}
}

// bodyText covers only the editor body rows, so footer segments cannot
// collide with text asserted from the preview itself.
func bodyText(m *Model) string {
	lines := screenLines(m)
	return strings.Join(lines[bodyTop:bodyTop+m.bodyHeight()], "\n")
}

func linkCell(t *testing.T, m *Model, text string) (int, int) {
	t.Helper()
	for y, line := range screenLines(m) {
		if x := strings.Index(line, text); x >= 0 && y > 0 {
			return len([]rune(line[:x])) + 1, y
		}
	}
	t.Fatalf("%q not on screen:\n%s", text, screenText(m))
	return 0, 0
}

func TestClickingAFileLinkInThePreviewOpensIt(t *testing.T) {
	m := openMarkdown(t, "Read [the guide](./guide.md) first.\n")
	os.WriteFile(filepath.Join(m.tree.Root, "guide.md"), []byte("# Guide\n"), 0o644)
	m.Update(click(linkCell(t, m, "the guide")))
	if filepath.Base(m.activeEditor().Path) != "guide.md" {
		t.Fatalf("opened %s", m.activeEditor().Path)
	}
}

func TestClickingAWebLinkOpensTheBrowser(t *testing.T) {
	m := openMarkdown(t, "Visit [the site](https://example.com/docs).\n")
	var opened string
	m.launch = func(target string) error { opened = target; return nil }
	x, y := linkCell(t, m, "the site")
	m.Update(mouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))
	if m.pointer != pointerHand {
		t.Fatalf("pointer over a link %q", m.pointer)
	}
	m.Update(click(x, y))
	if opened != "https://example.com/docs" {
		t.Fatalf("launched %q", opened)
	}
}

func TestPreviewSwitchSitsOneColumnFromTheEdge(t *testing.T) {
	m := openMarkdown(t, "# Hi\n")
	if top := screenLines(m)[0]; !strings.HasSuffix(top, icons.UI().Code+" ") {
		t.Fatalf("code icon should end one column from the edge: %q", top[max(0, len(top)-20):])
	}
}

func TestCopyButtonOnACodeBlockCopiesItsCode(t *testing.T) {
	m, dir, clip := setup(t)
	path := filepath.Join(dir, "notes.md")
	os.WriteFile(path, []byte("Intro.\n\n```sh\nmake install\n```\n"), 0o644)
	m.Open(path)
	for y, line := range screenLines(m) {
		if x := strings.Index(line, icons.UI().Copy); x >= 0 && strings.Contains(line, "╭") {
			m.Update(mouseAt(len([]rune(line[:x])), y, tea.MouseActionPress, tea.MouseButtonLeft))
			if strings.TrimSpace(clip.s) != "make install" {
				t.Fatalf("clipboard %q", clip.s)
			}
			return
		}
	}
	t.Fatalf("no copy button on screen:\n%s", strings.Join(screenLines(m), "\n"))
}

func TestCtrlCCopiesTextSelectedInThePreview(t *testing.T) {
	m, dir, clip := setup(t)
	path := filepath.Join(dir, "notes.md")
	os.WriteFile(path, []byte("Copy these words please.\n"), 0o644)
	m.Open(path)
	for y, line := range screenLines(m) {
		if x := strings.Index(line, "these"); x >= 0 {
			from := len([]rune(line[:x]))
			m.Update(mouseAt(from, y, tea.MouseActionPress, tea.MouseButtonLeft))
			m.Update(mouseAt(from+len("these words"), y, tea.MouseActionMotion, tea.MouseButtonLeft))
			m.Update(mouseAt(from+len("these words"), y, tea.MouseActionRelease, tea.MouseButtonLeft))
			m.Update(key(tea.KeyCtrlC))
			if clip.s != "these words" {
				t.Fatalf("clipboard %q", clip.s)
			}
			return
		}
	}
	t.Fatal("text not on screen")
}

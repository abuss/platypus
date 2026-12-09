package app

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func altKey(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}, Alt: true} }

func TestAltHLCycleBuffersWithWrap(t *testing.T) {
	m, _, _ := setup(t)
	keepFromTree(m, 0)
	keepFromTree(m, 1)
	if m.tabs.Active != 1 {
		t.Fatalf("second opened buffer should be active, got %d", m.tabs.Active)
	}
	m.Update(altKey('h'))
	if m.tabs.Active != 0 {
		t.Fatal("Alt-H should activate the previous buffer")
	}
	m.Update(altKey('h'))
	if m.tabs.Active != 1 {
		t.Fatal("Alt-H wraps from the first buffer to the last")
	}
	m.Update(altKey('l'))
	if m.tabs.Active != 0 {
		t.Fatal("Alt-L should activate the next buffer")
	}
	m.Update(altKey('l'))
	if m.tabs.Active != 1 {
		t.Fatal("Alt-L wraps from the last buffer to the first")
	}
}

func TestAltHLCycleWithSidebarFocused(t *testing.T) {
	m, _, _ := setup(t)
	keepFromTree(m, 0)
	keepFromTree(m, 1)
	m.setFocus(focusTree)
	if !m.sidebarVisible {
		t.Fatal("the sidebar should be open to start")
	}
	m.Update(altKey('h'))
	if m.tabs.Active != 0 {
		t.Fatal("Alt-H cycles buffers even with the sidebar focused")
	}
	m.Update(altKey('l'))
	if m.tabs.Active != 1 {
		t.Fatal("Alt-L cycles buffers even with the sidebar focused")
	}
}

func TestCtrlNAddsANewBufferToTheTabRow(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	before := len(m.tabs.Editors)
	m.Update(key(tea.KeyCtrlN))
	if len(m.tabs.Editors) != before+1 {
		t.Fatalf("Ctrl-N should add a buffer, tabs went %d to %d", before, len(m.tabs.Editors))
	}
	if m.tabs.Active != before {
		t.Fatalf("the new buffer should be active, got %d", m.tabs.Active)
	}
	m.View()
	if closeX := m.editorX() + m.tabs.Span(before).End - 2; closeX > 0 {
		m.Update(click(closeX, tabBarY))
	}
	if len(m.tabs.Editors) != before {
		t.Fatalf("clicking × should close the clean new buffer, tabs %d", len(m.tabs.Editors))
	}
}

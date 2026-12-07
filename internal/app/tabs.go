package app

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/tabs"
)

func (m *Model) tabBar() string {
	switcher := m.previewSwitch()
	return m.tabs.View(m.w-m.tabsX()-lipgloss.Width(switcher)) + switcher
}

func (m *Model) tabMouse(msg tea.MouseMsg, pending string) {
	if m.previewSwitchMouse(msg) {
		return
	}
	switch click, i := m.tabs.Mouse(msg, msg.X-m.tabsX()); click {
	case tabs.CloseRequested:
		m.closeTab(i, pending)
	case tabs.Selected:
		if m.tabClicks.Register(i, time.Now(), m.cfg.Settings.MultiClick()) {
			m.tabs.Pin(i)
		}
		m.setFocus(focusEditor)
	}
}

func (m *Model) dragTab(msg tea.MouseMsg) { m.tabs.Drag(msg, msg.X-m.tabsX()) }

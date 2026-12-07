package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/app/settingsmodal"
	"platypus/internal/ui"
)

func (m *Model) settingsWindow() settingsmodal.Window {
	return settingsmodal.Window{W: m.w, H: m.h, HeaderHeight: sidebarHeaderHeight, BackHover: m.settingsBackHover}
}

func (m *Model) withSettings(screen string) string {
	if m.settings == nil {
		return screen
	}
	return m.settingsWindow().Draw(screen, m.settings)
}

func (m *Model) settingsModalMouse(msg tea.MouseMsg) tea.Cmd {
	window := m.settingsWindow()
	m.settingsBackHover = window.OnBack(msg.X, msg.Y)
	page := window.Page()
	_, _, _, dropdownOpen := m.settings.Dropdown()
	section, onSection := window.SectionAt(m.settings, msg.X, msg.Y)
	switch {
	case dropdownOpen, page.Contains(msg.X, msg.Y):
		msg.X, msg.Y = msg.X-page.X, msg.Y-page.Y
		return m.updateSettings(msg)
	case !ui.IsLeftClick(msg):
	case m.settingsBackHover, !window.Frame().Contains(msg.X, msg.Y):
		m.settings = nil
	case onSection:
		m.settings.SelectSection(section)
	}
	return nil
}

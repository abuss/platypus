package app

import (
	"maps"
	"platypus/internal/app/menubar"
	"platypus/internal/ui"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/icons"
	"platypus/internal/theme"
)

const (
	menuBarHeight    = menubar.Height
	barPadding       = menubar.Padding
	menuTitlePadding = menubar.TitlePadding
)

func (m *Model) menuBarView() string {
	titles := m.menuBar.View()
	x := lipgloss.Width(titles)
	gap := strings.Repeat(" ", max(0, m.paletteButtonX()-x))
	x = m.paletteButtonX() + paletteButtonWidth
	return titles + gap + m.paletteButton() + strings.Repeat(" ", max(0, m.tabsX()-x)) + m.tabBar()
}

const (
	paletteButtonGap   = 4
	paletteButtonWidth = 1
)

func (m *Model) paletteButtonX() int {
	if !m.sidebarVisible {
		return m.tabsX() - paletteButtonWidth
	}
	return m.sidebarEdgeX()
}

func (m *Model) onPaletteButton(x, y int) bool {
	return y < menuBarHeight && x == m.paletteButtonX()
}

func (m *Model) paletteButton() string {
	color := theme.Muted
	if m.paletteButtonHover {
		color = theme.Accent
	}
	return lipgloss.NewStyle().Foreground(color).Render(icons.UI().Palette)
}

func (m *Model) minSidebarWidth() int {
	return m.menuBar.Width() + paletteButtonGap + paletteButtonWidth + sidebarEdgeMargin
}

func (m *Model) tabsX() int {
	return max(m.editorX(), m.menuBar.Width()+paletteButtonGap+paletteButtonWidth)
}

func (m *Model) menuBarMouse(msg tea.MouseMsg) tea.Cmd {
	if m.onPaletteButton(msg.X, msg.Y) {
		return m.paletteButtonMouse(msg)
	}
	i, onTitle := m.menuBar.TitleAt(msg.X)
	m.menuBar.Hover = i
	if onTitle && ui.IsLeftClick(msg) {
		m.openMenuBar(i)
	}
	return nil
}

func (m *Model) openMenuBar(i int) {
	m.openMenu(m.cfg.Menus.MenuBar[i].Items, m.shortcuts(m.cfg.Keymap.Global, m.cfg.Keymap.Editor), m.tree.CurrentPath(), m.menuBar.Start(i), menuBarHeight)
	m.menuBar.Open = i
}

func (m *Model) isMenuBarClick(msg tea.MouseMsg) bool {
	return msg.Y < menuBarHeight && ui.IsLeftClick(msg)
}

func (m *Model) switchMenuBar(msg tea.MouseMsg) {
	previous := m.menuBar.Open
	m.menu = nil
	m.menuBar.Close()
	if i, onTitle := m.menuBar.TitleAt(msg.X); onTitle && i != previous {
		m.openMenuBar(i)
	}
}

func (m *Model) shortcuts(keymaps ...map[string]string) map[string]string {
	shortcuts := map[string]string{}
	for i := len(keymaps) - 1; i >= 0; i-- {
		keys := slices.Sorted(maps.Keys(keymaps[i]))
		slices.Reverse(keys)
		for _, key := range keys {
			shortcuts[keymaps[i][key]] = key
		}
	}
	return shortcuts
}

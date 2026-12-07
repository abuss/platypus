package menu

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/config"
	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const (
	sidePadding    = 2
	minShortcutGap = 4
	checkWidth     = 2
)

type Model struct {
	items     []config.MenuItem
	shortcuts map[string]string
	checked   map[string]bool
	cursor    int
	top       int
	maxRows   int
	X, Y      int
}

func New(items []config.MenuItem, shortcuts map[string]string, x, y int) *Model {
	m := &Model{items: items, shortcuts: shortcuts, X: x, Y: y, cursor: -1}
	m.move(1)
	return m
}

func (m *Model) SetMaxRows(rows int) {
	if max(1, rows) == m.maxRows {
		return
	}
	m.maxRows = max(1, rows)
	m.reveal()
}

func (m *Model) Cursor() int { return m.cursor }

func (m *Model) SetCursor(i int) {
	if i >= 0 && i < len(m.items) {
		m.cursor = i
		m.reveal()
	}
}

func (m *Model) visibleRows() int {
	if m.maxRows == 0 {
		return len(m.items)
	}
	return min(m.maxRows, len(m.items))
}

func (m *Model) reveal() {
	m.top = max(0, min(m.top, m.cursor))
	m.top = max(m.top, m.cursor-m.visibleRows()+1)
}

func (m *Model) scroll(step int) {
	m.top = max(0, min(m.top+step, len(m.items)-m.visibleRows()))
}

func (m *Model) SetChecked(checked map[string]bool) { m.checked = checked }

func (m *Model) IsToggle(action string) bool {
	_, toggle := m.checked[action]
	return toggle
}

func (m *Model) hasToggles() bool {
	for _, item := range m.items {
		if m.IsToggle(item.Action) {
			return true
		}
	}
	return false
}

func (m *Model) checkColumn() int {
	if m.hasToggles() {
		return checkWidth
	}
	return 0
}

func (m *Model) innerWidth() int {
	width := 0
	for _, item := range m.items {
		width = max(width, lipgloss.Width(item.Label)+m.shortcutWidth(item))
	}
	return width + m.checkColumn() + 2*sidePadding
}

func (m *Model) Width() int  { return m.innerWidth() + 2 }
func (m *Model) Height() int { return m.visibleRows() + 2 }

func (m *Model) ItemPosition(i int) (x, y int) { return m.X + 1, m.Y + 1 + i - m.top }

func (m *Model) itemAt(x, y int) (int, bool) {
	row := y - m.Y - 1
	inside := x > m.X && x < m.X+m.Width()-1 && row >= 0 && row < m.visibleRows()
	return row + m.top, inside
}

func (m *Model) HasItemAt(x, y int) bool {
	i, inside := m.itemAt(x, y)
	return inside && !m.items[i].IsSeparator()
}

func (m *Model) move(step int) {
	for i := m.cursor + step; i >= 0 && i < len(m.items); i += step {
		if !m.items[i].IsSeparator() {
			m.cursor = i
			m.reveal()
			return
		}
	}
}

func (m *Model) chosen() (string, bool) { return m.items[m.cursor].Action, true }

func (m *Model) Key(msg tea.KeyMsg) (action string, done bool) {
	switch msg.Type {
	case tea.KeyUp:
		m.move(-1)
	case tea.KeyDown:
		m.move(1)
	case tea.KeyEnter:
		return m.chosen()
	case tea.KeyEsc:
		return "", true
	}
	return "", false
}

func (m *Model) Mouse(msg tea.MouseMsg) (action string, done bool) {
	if ui.IsWheel(msg) {
		m.scroll(ui.WheelStep(msg))
		return "", false
	}
	i, inside := m.itemAt(msg.X, msg.Y)
	isPress := msg.Action == tea.MouseActionPress
	switch {
	case !inside:
		return "", isPress
	case m.items[i].IsSeparator():
		return "", false
	case isPress:
		m.cursor = i
		return m.chosen()
	default:
		m.cursor = i
		return "", false
	}
}

func (m *Model) View() string {
	rows := make([]string, m.visibleRows())
	for k := range rows {
		rows[k] = m.row(m.top+k, m.items[m.top+k])
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Border).
		Background(theme.PanelBg).Render(strings.Join(rows, "\n"))
}

func (m *Model) row(i int, item config.MenuItem) string {
	width := m.innerWidth()
	if item.IsSeparator() {
		return theme.Gutter.Background(theme.PanelBg).Render(strings.Repeat("─", width))
	}
	style := lipgloss.NewStyle().Background(theme.PanelBg).Foreground(theme.Fg)
	if i == m.cursor {
		style = style.Background(theme.SelBg)
	}
	muted := style.Foreground(theme.Muted)
	shortcut := ui.KeyLabel(m.shortcuts[item.Action])
	padding := strings.Repeat(" ", sidePadding)
	gap := strings.Repeat(" ", max(1, width-2*sidePadding-m.checkColumn()-lipgloss.Width(item.Label)-lipgloss.Width(shortcut)))
	return style.Render(padding) + muted.Render(m.check(item)) + style.Render(item.Label+gap) + muted.Render(shortcut) + style.Render(padding)
}

func (m *Model) check(item config.MenuItem) string {
	if !m.hasToggles() {
		return ""
	}
	mark := ""
	switch checked, toggle := m.checked[item.Action]; {
	case checked:
		mark = icons.UI().Check
	case toggle:
		mark = icons.UI().Unchecked
	}
	return mark + strings.Repeat(" ", checkWidth-lipgloss.Width(mark))
}

func (m *Model) shortcutWidth(item config.MenuItem) int {
	if key := m.shortcuts[item.Action]; key != "" {
		return lipgloss.Width(ui.KeyLabel(key)) + minShortcutGap
	}
	return 0
}

package app

import (
	"path/filepath"
	"platypus/internal/ui"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/theme"
)

func (m *Model) View() string {
	if m.w == 0 {
		return ""
	}
	if m.lazygitVisible && m.lazygitPane != nil {
		return m.lazygitView()
	}
	bodyH := m.bodyHeight()
	sidebar := lipgloss.NewStyle().
		Width(m.sidebarWidth()).Height(bodyH).MaxHeight(bodyH).PaddingLeft(sidebarPadding).
		Render(m.sidebarView())
	main := lipgloss.NewStyle().Width(m.w - m.editorX()).Height(bodyH).MaxWidth(m.w - m.editorX()).MaxHeight(bodyH).
		Render(m.mainView(bodyH))
	gap := lipgloss.NewStyle().Width(paneGap).Height(bodyH).Render("")
	body := lipgloss.JoinHorizontal(lipgloss.Top, main)
	if m.sidebarVisible {
		body = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, gap, main)
	}
	screen := lipgloss.JoinVertical(lipgloss.Left, m.menuBarView(), "", body, "", m.statusBarView(), m.echoView())
	screen = m.withSettings(ui.Overlay(screen, m.resizeHandle(), m.handleX(), m.handleTop()))
	screen = m.withToast(m.withOverlay(screen))
	if m.plainGlyphs != nil {
		screen = m.plainGlyphs(screen)
	}
	return theme.PaintBackground(screen + ansi.SetPointerShape(m.pointerName()))
}

func (m *Model) withToast(screen string) string {
	if !m.toast.Visible() {
		return screen
	}
	box := m.toast.View()
	x, y := m.toast.Anchor()
	return ui.Overlay(screen, box, max(0, min(x, m.w-lipgloss.Width(box))), max(0, y-lipgloss.Height(box)))
}

func (m *Model) withOverlay(screen string) string {
	switch {
	case m.confirm != nil:
		x, y := m.confirm.Position()
		return ui.Overlay(screen, m.confirm.View(), x, y)
	case m.menu != nil:
		return ui.Overlay(screen, m.menu.View(), m.menu.X, m.menu.Y)
	case m.palette != nil:
		return m.placePalette(screen)
	case m.completion != nil:
		return m.placeCompletion(m.placeSignature(screen))
	case m.lsp.HasPopup():
		return m.lsp.PlacePopup(screen, m.w, menuBarHeight, m.h-1-footerGap-1)
	default:
		return m.placeSignature(screen)
	}
}

// lazygitView fills the entire window with the overlay, menu bar and status
// bar included: lazygit paints its own chrome.
func (m *Model) lazygitView() string {
	if m.lazygitCols != m.w || m.lazygitRows != m.h {
		m.lazygitPane.Resize(m.w, m.h)
		m.lazygitCols, m.lazygitRows = m.w, m.h
	}
	return m.lazygitPane.View(m.h)
}

func (m *Model) mainView(bodyH int) string {
	width := m.w - m.editorX()
	if m.terminalVisible && m.terminal != nil {
		height := max(3, min(m.terminalHeight, bodyH-3))
		if m.terminalCols != width || m.terminalRows != height {
			m.terminal.Resize(width, height)
			m.terminalCols, m.terminalRows = width, height
		}
		editorHeight := max(1, bodyH-height-1)
		e := m.activeEditor()
		editor := emptyState(width, editorHeight)
		if e != nil {
			editor = m.editorArea(e, width, editorHeight)
		}
		pane := lipgloss.NewStyle().Width(width).Height(height).MaxHeight(height).Render(m.terminal.View(height))
		return lipgloss.JoinVertical(lipgloss.Left, editor, "", pane)
	}
	e := m.activeEditor()
	if e == nil {
		return emptyState(width, bodyH)
	}
	return m.editorArea(e, width, bodyH)
}

func (m *Model) editorArea(e *editor.Model, width, height int) string {
	switch {
	case m.viewer(e) != nil:
		return m.viewer(e).View(width, height)
	case m.preview(e) != nil:
		p := m.preview(e)
		view := p.View(e, width, height)
		return ui.FadeRows(view, p.HiddenAbove(), p.HiddenBelow(height), ui.NoRow)
	}
	_, cursorRow := e.CursorScreen()
	e.Ghost = m.ghostText(e)
	return ui.FadeRows(e.View(m.focus != focusTree), e.HiddenAbove(), e.HiddenBelow(), cursorRow)
}

// echoView renders the last (echo) row.
// Precedence: prompt > find bar > transient status message > diagnostic under cursor.
func (m *Model) echoView() string {
	if m.prompt != nil {
		return m.prompt.View(m.w)
	}
	if m.focus == focusFind {
		return m.findPromptView()
	}
	if m.status != "" {
		return theme.Prompt.Width(m.w).MaxWidth(m.w).Render(" " + m.status)
	}
	if e := m.activeEditor(); e != nil {
		if d, ok := e.DiagAt(e.Buf.Cursor.Row); ok {
			return editor.SeverityStyle(d.Severity).Width(m.w).MaxWidth(m.w).Render(" " + d.Message)
		}
	}
	return lipgloss.NewStyle().Width(m.w).Render("")
}

func (m *Model) findPromptView() string {
	current, total := m.findPosition()
	return m.findBar.View(m.w, current, total)
}

func emptyState(width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, theme.Gutter.Render("Nothing here"))
}

func (m *Model) sidebarView() string {
	gap := strings.Repeat("\n", sidebarHeaderHeight)
	return m.sidebarHeader() + gap + m.tree.View(m.focus == focusTree)
}

const (
	sidebarEdgeMargin = 1
	folderNameOverrun = "…"
)

func (m *Model) sidebarEdgeX() int { return m.sidebarWidth() - 1 - sidebarEdgeMargin }

func (m *Model) sidebarHeader() string {
	glyph := icons.Leading(icons.UI().Files, lipgloss.NoColor{})
	room := m.sidebarEdgeX() - sidebarPadding - lipgloss.Width(glyph)
	return icons.SectionLabel(icons.UI().Files, ansi.Truncate(filepath.Base(m.tree.Root), max(0, room), folderNameOverrun))
}

const gripHeight = 3

func (m *Model) handleX() int { return m.sidebarWidth() + paneGap/2 }

func (m *Model) handleTop() int { return 0 }

func (m *Model) handleBottom() int { return bodyTop + m.bodyHeight() }

func (m *Model) resizeHandle() string {
	style := lipgloss.NewStyle().Foreground(theme.Border)
	if m.gapHover || m.sidebarDrag >= 0 {
		style = style.Foreground(theme.Accent)
	}
	rows := make([]string, m.handleBottom()-m.handleTop())
	gripTop := (len(rows) - gripHeight) / 2
	for y := range rows {
		glyph := icons.UI().Resize
		if y >= gripTop && y < gripTop+gripHeight {
			glyph = icons.UI().Grip
		}
		rows[y] = style.Render(glyph)
	}
	return strings.Join(rows, "\n")
}

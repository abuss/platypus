package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/editor"
	"platypus/internal/langserver"
	"platypus/internal/ui"
)

func (m *Model) askSignature(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	if !m.cfg.Settings.ArgumentHints || !langserver.IsCallKey(msg) {
		return nil
	}
	return m.lsp.SignatureHelp(e)
}

func (m *Model) showSignature(found *langserver.Signature) {
	e := m.activeEditor()
	if e == nil || e.Path != found.Path || found.Help == nil || !m.cfg.Settings.ArgumentHints {
		m.signature = nil
		return
	}
	m.signature = langserver.NewHint(found, e.Buf.Cursor.Row)
}

// placeSignature puts the signature above the cursor's line, or below when there is no room.
func (m *Model) placeSignature(screen string) string {
	e := m.activeEditor()
	if !m.signature.ShowsAt(e) {
		return screen
	}
	box := m.signature.Box(m.w)
	x, y := e.CursorScreen()
	top := editorTop + y - lipgloss.Height(box)
	if top < menuBarHeight {
		top = editorTop + y + 1
	}
	return ui.Overlay(screen, box, max(0, min(m.editorX()+x-m.signature.Centre(), m.w-lipgloss.Width(box))), top)
}

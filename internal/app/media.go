package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/media"
)

const playPauseKey = " "

func (m *Model) openMedia(path string, preview bool) tea.Cmd {
	viewer, cmd := media.Open(path, media.DefaultRenderer())
	m.openViewer(path, viewer, preview)
	return cmd
}

func (m *Model) openViewer(path string, viewer *media.Viewer, preview bool) {
	e := editor.New(path, "", m.cfg.ResolvedSettings(), m.cfg.Keymap.Editor)
	e.Buf.ReadOnly = true
	m.viewers[e] = viewer
	m.addTab(e, preview)
	m.resize()
	m.setFocus(focusEditor)
}

func (m *Model) viewer(e *editor.Model) *media.Viewer { return m.viewers[e] }

func (m *Model) updateMedia(msg tea.Msg) (tea.Cmd, bool) {
	for _, v := range m.viewers {
		if cmd, handled := v.Update(msg); handled {
			return cmd, true
		}
	}
	return nil, false
}

func (m *Model) showActiveViewer() tea.Cmd {
	var cmds []tea.Cmd
	for e, v := range m.viewers {
		cmds = append(cmds, v.SetVisible(e == m.activeEditor()))
	}
	return tea.Batch(cmds...)
}

func (m *Model) mediaKey(v *media.Viewer, msg tea.KeyMsg) tea.Cmd {
	if msg.String() == playPauseKey {
		return v.TogglePlay()
	}
	return nil
}

func (m *Model) forget(e *editor.Model) {
	m.lsp.Forget(e)
	m.previews.Forget(e)
	e.Close()
	if v := m.viewers[e]; v != nil {
		v.Close()
		delete(m.viewers, e)
		media.Forget(e.Path, media.DefaultRenderer())
	}
}

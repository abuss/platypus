package app

import (
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/preview"
	"platypus/internal/ui"
)

func (m *Model) togglePreview(e *editor.Model) tea.Cmd {
	m.previews.Toggle(e)
	return nil
}

func (m *Model) preview(e *editor.Model) *preview.Pane { return m.previews.For(e) }

func (m *Model) previewSwitch() string {
	return m.previews.Switch(m.activeEditor(), m.w)
}

func (m *Model) previewSwitchMouse(msg tea.MouseMsg) bool {
	return m.previews.SwitchMouse(msg, m.activeEditor())
}

func (m *Model) previewKey(p *preview.Pane, msg tea.KeyMsg) {
	p.Key(msg, m.activeEditor(), m.w-m.editorX(), m.bodyHeight())
}

func (m *Model) previewMouse(p *preview.Pane, msg tea.MouseMsg) tea.Cmd {
	local := msg
	local.X, local.Y = msg.X-m.editorX(), msg.Y-editorTop
	if code, ok := p.CodeAt(local.X, local.Y); ok && ui.IsLeftClick(msg) {
		return m.copyText(copiedCode, code, msg.X, msg.Y)
	}
	target := p.Mouse(local, m.activeEditor(), m.w-m.editorX(), m.bodyHeight())
	m.focusEditorOnClick(msg)
	return m.followLink(target)
}

func (m *Model) followLink(target string) tea.Cmd {
	switch {
	case target == "":
		return nil
	case preview.IsExternal(target):
		m.openExternal(target)
		return nil
	}
	return m.Open(preview.ResolvePath(target, m.activeEditor().Path))
}

func (m *Model) openExternal(target string) {
	if err := m.launch(target); err != nil {
		m.status = "could not open " + target + ": " + err.Error()
	}
}

var systemOpeners = map[string]string{"darwin": "open", "windows": "explorer"}

const fallbackOpener = "xdg-open"

func launchWithSystem(target string) error {
	opener, known := systemOpeners[runtime.GOOS]
	if !known {
		opener = fallbackOpener
	}
	return exec.Command(opener, target).Start()
}

func (m *Model) linkAt(x, y int) bool {
	p := m.preview(m.activeEditor())
	return p != nil && p.LinkAt(x-m.editorX(), y-editorTop) != ""
}

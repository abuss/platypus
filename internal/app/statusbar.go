package app

import (
	"platypus/internal/ui"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/statusbar"
)

func (m *Model) statusSources() map[string]statusbar.Source {
	active := m.activeEditor
	return map[string]statusbar.Source{
		"mode": func() statusbar.Segment {
			text := m.Mode.String()
			if m.pending != "" {
				text += " " + m.pending
			}
			return statusbar.Message(text)
		},
		"settings":  statusbar.Settings,
		"palette":   statusbar.Palette,
		"clock":     func() statusbar.Segment { return statusbar.Clock(m.now()) },
		"message":   func() statusbar.Segment { return statusbar.Message(m.statusMessage()) },
		"gitBranch": func() statusbar.Segment { return statusbar.Branch(m.gitBranch, m.gitAhead, m.gitBehind, m.gitChanged) },
		"lsp":       m.lspSegment,
		"file":      statusbar.ForEditor(active, func(e *editor.Model) statusbar.Segment { return statusbar.File(e, m.rel(e.Path)) }),
		"cursor":    statusbar.ForEditor(active, statusbar.Cursor),
		"position":  statusbar.ForEditor(active, statusbar.Position),
		"buffers":   func() statusbar.Segment { return statusbar.Buffers(len(m.tabs.Editors)) },
		"selection": statusbar.ForEditor(active, func(e *editor.Model) statusbar.Segment {
			return statusbar.Selected(len([]rune(e.Buf.SelectedText())))
		}),
		"symbol":      statusbar.ForEditor(active, statusbar.Symbol),
		"breadcrumb":  statusbar.ForEditor(active, func(e *editor.Model) statusbar.Segment { return statusbar.Breadcrumb(e, m.rel(e.Path)) }),
		"diagnostics": statusbar.ForEditor(active, statusbar.Diagnostics),
		"language":    statusbar.ForEditor(active, statusbar.Language),
		"lineEnding":  statusbar.ForEditor(active, statusbar.LineEnding),
		"encoding":    statusbar.ForEditor(active, statusbar.Encoding),
	}
}

func (m *Model) statusBarView() string {
	return m.statusBar.View(m.w, m.cfg.Settings.StatusBar, m.statusSources())
}

func (m *Model) statusBarMouse(msg tea.MouseMsg) tea.Cmd {
	if m.focus == focusFind {
		m.findBarMouse(msg)
		return nil
	}
	m.statusBar.Hover(msg.X)
	if action := m.statusBar.ActionAt(msg.X); ui.IsLeftClick(msg) && action != "" {
		return m.runAction(action)
	}
	return nil
}

func (m *Model) now() time.Time { return time.Now() }

// statusMessage is the status row's copy of a transient message. The echo line
// already renders it when nothing else owns that row, so the status row stays
// quiet to avoid showing the same text twice.
func (m *Model) statusMessage() string {
	if m.prompt == nil && m.focus != focusFind {
		return ""
	}
	return m.status
}

func (m *Model) lspSegment() statusbar.Segment {
	return statusbar.Server(m.lsp.State(m.activeEditor()))
}

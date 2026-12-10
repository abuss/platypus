package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/findbar"
)

// findStep moves to the next or previous match in whatever the tab shows: its preview or its code.
func (m *Model) findStep(back bool) {
	e := m.activeEditor()
	if p := m.preview(e); p != nil {
		p.Find(m.findBar.Query, back, e, m.w-m.editorX(), m.bodyHeight())
		return
	}
	e.FindNext(m.findBar.Query, back)
}

func (m *Model) findPosition() (current, total int) {
	e := m.activeEditor()
	if p := m.preview(e); p != nil {
		return p.MatchPosition(m.findBar.Query)
	}
	start, _, selected := e.Buf.Selection()
	if !selected {
		return 0, e.Buf.CountMatches(m.findBar.Query)
	}
	return e.Buf.MatchPosition(m.findBar.Query, start)
}

func (m *Model) findBarMouse(msg tea.MouseMsg) {
	m.runFindAction(m.findBar.Mouse(msg))
}

func (m *Model) findKey(msg tea.KeyMsg) {
	m.runFindAction(m.findBar.Key(msg))
}

func (m *Model) runFindAction(action findbar.Action) {
	e := m.activeEditor()
	switch action {
	case findbar.Close:
		m.endWalk()
		e.Query = ""
		m.setFocus(focusEditor)
	case findbar.Next, findbar.Previous:
		m.findStep(action == findbar.Previous)
	case findbar.Edited:
		if _, err := e.Buf.FindPattern(m.findBar.Query); err != nil {
			m.findBar.Error = err.Error()
		} else {
			m.findBar.Error = ""
			e.Query = m.findBar.Query
			if m.findBar.Query != "" {
				m.lastFind = m.findBar.Query
			}
		}
	case findbar.StartWalk:
		if m.findBar.Error == "" && m.findBar.Query != "" {
			m.findBar.StartWalk()
			m.startWalk()
		}
	case findbar.ReplaceOne:
		m.walkStep(true)
	case findbar.SkipMatch:
		m.walkStep(false)
	case findbar.ReplaceAll:
		m.walkRest()
	case findbar.ReplaceStop:
		m.walkStop()
	}
}

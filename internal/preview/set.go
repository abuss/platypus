package preview

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const buttonGap = " "

type Set struct {
	panes      map[*editor.Model]*Pane
	switchSpan ui.Span
}

func NewSet() *Set { return &Set{panes: map[*editor.Model]*Pane{}} }

func (s *Set) For(e *editor.Model) *Pane {
	if e == nil {
		return nil
	}
	return s.panes[e]
}

func (s *Set) Opened(e *editor.Model) {
	if Supports(e.Path) {
		s.panes[e] = &Pane{}
	}
}

func (s *Set) Forget(e *editor.Model) {
	if pane := s.panes[e]; pane != nil {
		releaseImages(pane.doc.Images, e.Path)
	}
	delete(s.panes, e)
}

func (s *Set) Toggle(e *editor.Model) {
	switch {
	case !Supports(e.Path):
	case s.panes[e] != nil:
		delete(s.panes, e)
	default:
		s.panes[e] = &Pane{}
	}
}

func (s *Set) Switch(e *editor.Model, right int) string {
	s.switchSpan = ui.Span{}
	if e == nil || !Supports(e.Path) {
		return ""
	}
	off, on := lipgloss.NewStyle().Foreground(theme.Muted), lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	rendered, code := off, on
	if s.For(e) != nil {
		rendered, code = on, off
	}
	switcher := rendered.Render(button(icons.UI().Preview)) + buttonGap + code.Render(button(icons.UI().Code))
	s.switchSpan = ui.Span{Start: right - lipgloss.Width(switcher), End: right}
	return switcher
}

func button(glyph string) string { return " " + glyph + " " }

func (s *Set) OnSwitch(x int) bool { return s.switchSpan.Width() > 0 && s.switchSpan.Contains(x) }

func (s *Set) SwitchMouse(msg tea.MouseMsg, e *editor.Model) bool {
	if !s.OnSwitch(msg.X) {
		return false
	}
	if ui.IsLeftClick(msg) {
		s.show(e, msg.X < s.switchSpan.Start+lipgloss.Width(button(icons.UI().Preview)+buttonGap))
	}
	return true
}

func (s *Set) show(e *editor.Model, preview bool) {
	if preview != (s.For(e) != nil) {
		s.Toggle(e)
	}
}

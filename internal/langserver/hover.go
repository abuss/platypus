package langserver

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/ui"
)

type hover struct {
	requestID int
	path      string
	pos       buffer.Pos
	x, y      int
	popup     string
	problems  []editor.Diag
}

type (
	hoverTickMsg struct{ requestID int }
	HoverMsg     struct {
		requestID int
		text      string
		err       error
	}
)

func (s *Session) ClearHover() {
	s.hover.requestID++
	s.hover.popup = ""
}

func (s *Session) HoverTarget() buffer.Pos { return s.hover.pos }

func (s *Session) HoverAt(e *editor.Model, p buffer.Pos, x, y int, delay time.Duration) tea.Cmd {
	if s.hover.popup != "" && s.hover.pos == p && s.hover.path == e.Path {
		return nil
	}
	s.ClearHover()
	s.hover.path, s.hover.pos, s.hover.x, s.hover.y = e.Path, p, x, y
	s.hover.problems = e.ProblemsAt(p)
	requestID := s.hover.requestID
	return tea.Tick(delay, func(time.Time) tea.Msg { return hoverTickMsg{requestID} })
}

func (s *Session) HoverNow(e *editor.Model, x, y int) tea.Cmd {
	s.HoverAt(e, e.Buf.Cursor, x, y, 0)
	return s.request(e)
}

func (s *Session) hoverTick(msg hoverTickMsg, active *editor.Model) tea.Cmd {
	if msg.requestID != s.hover.requestID {
		return nil
	}
	return s.request(active)
}

func (s *Session) request(e *editor.Model) tea.Cmd {
	if e == nil || e.Path != s.hover.path {
		return nil
	}
	c := s.client(e)
	if c == nil {
		return nil
	}
	requestID, path, pos := s.hover.requestID, e.Path, lspPos(e, s.hover.pos)
	return func() tea.Msg {
		text, err := c.Hover(path, pos)
		return HoverMsg{requestID, text, err}
	}
}

func (s *Session) gotHover(msg HoverMsg) Effect {
	if msg.requestID == s.hover.requestID && (msg.text != "" || len(s.hover.problems) > 0) {
		s.hover.popup = s.popupFor(s.hover.problems, msg.text)
	}
	if msg.err != nil {
		return Effect{Status: "hover: " + msg.err.Error()}
	}
	return Effect{}
}

func (s *Session) HasPopup() bool { return s.hover.popup != "" }

func (s *Session) PlacePopup(screen string, width, top, bottom int) string {
	return ui.PlaceNear(screen, s.hover.popup, s.hover.x, s.hover.y, width, top, bottom)
}

package preview

import (
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"

	"platypus/internal/markdown"
	"platypus/internal/theme"
)

type point struct{ row, col int }

func (a point) before(b point) bool { return a.row < b.row || a.row == b.row && a.col < b.col }

type selection struct {
	from, to point
	dragging bool
}

func (s selection) ordered() (point, point) {
	if s.to.before(s.from) {
		return s.to, s.from
	}
	return s.from, s.to
}

func (s selection) empty() bool { return s.from == s.to }

func (s selection) columns(row, width int) (int, int, bool) {
	a, z := s.ordered()
	if s.empty() || row < a.row || row > z.row {
		return 0, 0, false
	}
	start, end := 0, width
	if row == a.row {
		start = min(a.col, width)
	}
	if row == z.row {
		end = min(z.col, width)
	}
	return start, end, start < end
}

func (p *Pane) selectMouse(msg tea.MouseMsg) {
	at := point{p.top + msg.Y, max(0, msg.X)}
	switch msg.Action {
	case tea.MouseActionPress:
		p.selected = selection{from: at, to: at, dragging: true}
	case tea.MouseActionMotion:
		if p.selected.dragging {
			p.selected.to = at
		}
	case tea.MouseActionRelease:
		p.selected.dragging = false
	}
}

func (p *Pane) SelectedText() string {
	var lines []string
	a, z := p.selected.ordered()
	for row := a.row; row <= z.row && row < len(p.lines); row++ {
		text := []rune(readable(ansi.Strip(p.lines[row])))
		start, end, ok := p.selected.columns(row, len(text))
		if !ok {
			lines = append(lines, "")
			continue
		}
		part := string(text[start:end])
		if row > a.row {
			part = strings.TrimPrefix(part, strings.Repeat(" ", min(markdown.Margin, len(part)-len(strings.TrimLeft(part, " ")))))
		}
		lines = append(lines, strings.TrimRight(part, " "))
	}
	return strings.Join(lines, "\n")
}

// Image placeholders are a private-use rune plus combining marks; they are not text to copy.
func readable(line string) string {
	if !strings.ContainsRune(line, kitty.Placeholder) {
		return line
	}
	return strings.Map(func(r rune) rune {
		if r == kitty.Placeholder || unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, line)
}

func (p *Pane) highlight(row int, line string) string {
	width := lipgloss.Width(line)
	start, end, ok := p.selected.columns(row, width)
	if !ok {
		return line
	}
	marked := lipgloss.NewStyle().Background(theme.SelBg).Render(ansi.Strip(ansi.Cut(line, start, end)))
	return ansi.Cut(line, 0, start) + marked + ansi.Cut(line, end, width)
}

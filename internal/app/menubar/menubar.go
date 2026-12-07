package menubar

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"platypus/internal/theme"
	"platypus/internal/ui"
)

const (
	Height       = 1
	Padding      = 1
	TitlePadding = 2
	none         = -1
)

// Bar is the row of menu titles; Hover and Open are title indexes, or -1 for none.
type Bar struct {
	Titles      []string
	Hover, Open int
	areas       []ui.Span
}

func New(titles []string) Bar { return Bar{Titles: titles, Hover: none, Open: none} }

func (b *Bar) Close() { b.Open = none }

// View draws the titles after the bar's padding and records where each one sits.
func (b *Bar) View() string {
	var bar strings.Builder
	b.areas = make([]ui.Span, len(b.Titles))
	x := Padding
	bar.WriteString(strings.Repeat(" ", Padding))
	for i, title := range b.Titles {
		pad := strings.Repeat(" ", TitlePadding)
		label := b.style(i).Render(pad + title + pad)
		b.areas[i] = ui.Span{Start: x, End: x + lipgloss.Width(label)}
		bar.WriteString(label)
		x += lipgloss.Width(label)
	}
	return bar.String()
}

func (b *Bar) Width() int {
	width := Padding
	for _, title := range b.Titles {
		width += lipgloss.Width(title) + 2*TitlePadding
	}
	return width
}

func (b *Bar) style(i int) lipgloss.Style {
	switch i {
	case b.Open:
		return theme.TreeSel
	case b.Hover:
		return theme.Tab.Foreground(theme.Fg)
	}
	return theme.Tab
}

func (b *Bar) TitleAt(x int) (int, bool) {
	for i, area := range b.areas {
		if area.Contains(x) {
			return i, true
		}
	}
	return none, false
}

func (b *Bar) Start(i int) int { return b.areas[i].Start }

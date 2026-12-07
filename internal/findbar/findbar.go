package findbar

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const (
	gap       = "   "
	arrowGap  = "  "
	noMatches = "No matches"
)

type Action int

const (
	None Action = iota
	Edited
	Next
	Previous
	Close
)

// Bar is the find prompt: what is typed, how many matches, and arrows to step through them.
type Bar struct {
	Query          string
	previous, next ui.Span
}

func (b *Bar) Open(query string) { b.Query = query }

func (b *Bar) Key(msg tea.KeyMsg) Action {
	switch msg.Type {
	case tea.KeyEsc:
		b.Query = ""
		return Close
	case tea.KeyEnter, tea.KeyDown:
		return Next
	case tea.KeyUp:
		return Previous
	case tea.KeyBackspace:
		if r := []rune(b.Query); len(r) > 0 {
			b.Query = string(r[:len(r)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		b.Query += string(msg.Runes)
	}
	return Edited
}

func (b *Bar) Mouse(msg tea.MouseMsg) Action {
	if !ui.IsLeftClick(msg) {
		return None
	}
	return b.ArrowAt(msg.X)
}

func (b *Bar) ArrowAt(x int) Action {
	switch {
	case b.previous.Contains(x):
		return Previous
	case b.next.Contains(x):
		return Next
	}
	return None
}

func (b *Bar) View(width, current, total int) string {
	text := fmt.Sprintf(" Find: %s█%s%s%s", b.Query, gap, count(current, total), gap)
	previous, next := icons.UI().FindPrevious, icons.UI().FindNext
	start := lipgloss.Width(text)
	b.previous = ui.Span{Start: start, End: start + lipgloss.Width(previous)}
	b.next = ui.Span{Start: start + lipgloss.Width(previous+arrowGap), End: start + lipgloss.Width(previous+arrowGap+next)}
	return theme.Prompt.Width(width).MaxWidth(width).Render(text + previous + arrowGap + next)
}

func count(current, total int) string {
	switch {
	case total == 0:
		return noMatches
	case total == 1 && current == 0:
		return "1 match"
	case current == 0:
		return fmt.Sprintf("%d matches", total)
	}
	return fmt.Sprintf("%d of %d", current, total)
}

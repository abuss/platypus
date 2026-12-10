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
	gap        = "   "
	arrowGap   = "  "
	replaceGap = " → "
	locateGap  = " · "
	noMatches  = "No matches"
)

type Action int

const (
	None Action = iota
	Edited
	Next
	Previous
	Close
	StartWalk
	ReplaceOne
	SkipMatch
	ReplaceAll
	ReplaceStop
)

// Bar is the find prompt: what is typed, how many matches, and arrows to step through them.
// With a replacement it also walks through the matches asking what to replace.
type Bar struct {
	Query, Replacement, Error, Locate string
	field, walking                    bool
	previous, next                    ui.Span
}

const (
	findField = false
	replField = true
)

func (b *Bar) Open(query string) { b.Query, b.field, b.walking, b.Error = query, findField, false, "" }

// StartWalk and EndWalk switch between editing the query and stepping through matches.
func (b *Bar) StartWalk() { b.walking = true }
func (b *Bar) EndWalk()   { b.walking = false }

// cancelKeys close a prompt without submitting it: Esc plus the Ctrl chords
// REFERENCE lists, which must never copy or quit mid-prompt.
var cancelKeys = map[tea.KeyType]bool{
	tea.KeyEsc:   true,
	tea.KeyCtrlC: true,
	tea.KeyCtrlG: true,
	tea.KeyCtrlQ: true,
}

func (b *Bar) Key(msg tea.KeyMsg) Action {
	if cancelKeys[msg.Type] {
		b.reset()
		return Close
	}
	if b.walking {
		if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && !msg.Alt {
			switch msg.Runes[0] {
			case 'y':
				return ReplaceOne
			case 'n':
				return SkipMatch
			case 'a':
				return ReplaceAll
			case 'e':
				return ReplaceStop
			}
		}
		return None
	}
	switch msg.Type {
	case tea.KeyTab:
		b.field = replField
	case tea.KeyEnter:
		if b.field == replField {
			return StartWalk
		}
		return Next
	case tea.KeyDown:
		return Next
	case tea.KeyUp:
		return Previous
	case tea.KeyBackspace:
		target := &b.Query
		if b.field == replField {
			target = &b.Replacement
		}
		if r := []rune(*target); len(r) > 0 {
			*target = string(r[:len(r)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		if b.field == replField {
			b.Replacement += string(msg.Runes)
		} else {
			b.Query += string(msg.Runes)
		}
	}
	return Edited
}

func (b *Bar) reset() {
	b.Query, b.Replacement, b.Error, b.Locate, b.field, b.walking = "", "", "", "", findField, false
}

func (b *Bar) Mouse(msg tea.MouseMsg) Action {
	if !ui.IsLeftClick(msg) || b.walking {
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
	caret := icons.UI().Caret
	text := " Find: " + b.Query
	if b.field == findField && !b.walking {
		text += caret
	}
	if b.Replacement != "" {
		text += replaceGap + b.Replacement
		if b.field == replField && !b.walking {
			text += caret
		}
	}
	status := b.Error
	if status == "" {
		status = count(current, total)
	}
	text += gap + status + gap
	if b.walking && b.Locate != "" {
		text += locateGap + b.Locate + gap
	}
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

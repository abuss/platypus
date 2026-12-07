package tabs

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const (
	closeAreaWidth = 4
	none           = -1
	labelPadding   = "  "
	scrollColumns  = 4
	previewGap     = " "
	badgeGap       = " "
)

type Click int

const (
	NoClick Click = iota
	Selected
	CloseRequested
)

type Bar struct {
	Editors []*editor.Model
	Active  int
	hover   int
	dragged int
	preview int
	offset  int
	follow  bool
	width   int
	spans   []ui.Span
}

func New() *Bar { return &Bar{hover: none, dragged: none, preview: none, follow: true} }

func (b *Bar) Current() *editor.Model {
	if len(b.Editors) == 0 {
		return nil
	}
	return b.Editors[b.Active]
}

func (b *Bar) Add(e *editor.Model) {
	b.Editors = append(b.Editors, e)
	b.Active = len(b.Editors) - 1
}

func (b *Bar) AddPreview(e *editor.Model) (replaced *editor.Model) {
	if b.preview == none {
		b.Add(e)
		b.preview = b.Active
		return nil
	}
	replaced = b.Editors[b.preview]
	b.Editors[b.preview] = e
	b.Active = b.preview
	return replaced
}

func (b *Bar) IsPreview(i int) bool { return i == b.preview && i != none }

func (b *Bar) Pin(i int) {
	if b.IsPreview(i) {
		b.preview = none
	}
}

func (b *Bar) Find(path string) (int, bool) {
	i := slices.IndexFunc(b.Editors, func(e *editor.Model) bool { return e.Path == path })
	return i, i >= 0
}

func (b *Bar) Remove(i int) {
	b.Editors = slices.Delete(b.Editors, i, i+1)
	switch {
	case b.preview == i:
		b.preview = none
	case b.preview > i:
		b.preview--
	}
	if b.Active >= i {
		b.Active = max(0, b.Active-1)
	}
}

func (b *Bar) Next() { b.Active = (b.Active + 1) % len(b.Editors) }

func (b *Bar) FollowActive() { b.follow = true }

func (b *Bar) Hovered() int { return b.hover }

func (b *Bar) ClearHover() { b.hover = none }

func (b *Bar) Span(i int) ui.Span { return b.spans[i] }

func (b *Bar) Dragging() bool { return b.dragged != none }

func (b *Bar) StopDrag() { b.dragged = none }

func (b *Bar) View(width int) string {
	b.width = max(0, width)
	b.spans = make([]ui.Span, len(b.Editors))
	var strip strings.Builder
	x := 0
	for i := range b.Editors {
		label := b.Label(i)
		b.spans[i] = ui.Span{Start: x, End: x + lipgloss.Width(label)}
		strip.WriteString(label)
		x += lipgloss.Width(label)
	}
	b.keepInView(x)
	for i := range b.spans {
		b.spans[i].Start -= b.offset
		b.spans[i].End -= b.offset
	}
	visible := ansi.Cut(strip.String(), b.offset, b.offset+b.width)
	visible += strings.Repeat(" ", max(0, b.width-lipgloss.Width(visible)))
	return ui.FadeEdges(visible, b.width, b.offset > 0, b.offset+b.width < x)
}

func (b *Bar) keepInView(total int) {
	if b.follow && len(b.spans) > 0 {
		active := b.spans[b.Active]
		b.offset = min(b.offset, active.Start)
		b.offset = max(b.offset, active.End-b.width)
	}
	b.offset = max(0, min(b.offset, total-b.width))
}

func (b *Bar) Label(i int) string {
	e := b.Editors[i]
	style := b.style(i)
	name := style.Render(" "+filepath.Base(e.Path)+editor.UnsavedMark(e.Buf.Dirty)) + problems(e, style)
	if b.IsPreview(i) {
		name += lipgloss.NewStyle().Foreground(theme.Muted).Render(" "+icons.UI().PreviewTab) + previewGap
	}
	return " " + icons.For(e.Path, false, false).Render(style.GetBackground()) + name + " " + b.closeMark(i) + labelPadding
}

func (b *Bar) style(i int) lipgloss.Style {
	switch i {
	case b.Active:
		return theme.TabActive
	case b.hover:
		return theme.TabHover
	default:
		return theme.Tab
	}
}

func (b *Bar) closeMark(i int) string {
	if i == b.hover {
		return lipgloss.NewStyle().Foreground(theme.ErrorFg).Bold(true).Render(icons.UI().Close)
	}
	return theme.Tab.Render(icons.UI().TabClose)
}

func (b *Bar) at(x int) (int, bool) {
	if x < 0 || x >= b.width {
		return none, false
	}
	for i, span := range b.spans {
		if span.Contains(x) {
			return i, true
		}
	}
	return none, false
}

func (b *Bar) Mouse(msg tea.MouseMsg, x int) (Click, int) {
	if step, isWheel := wheelStep(msg); isWheel {
		b.scroll(step)
		return NoClick, none
	}
	i, onTab := b.at(x)
	b.hover = i
	if !onTab || msg.Action != tea.MouseActionPress {
		return NoClick, none
	}
	switch {
	case msg.Button == tea.MouseButtonMiddle, x >= b.spans[i].End-closeAreaWidth:
		return CloseRequested, i
	case msg.Button == tea.MouseButtonLeft:
		b.Active, b.dragged, b.follow = i, i, true
		return Selected, i
	}
	return NoClick, none
}

func (b *Bar) Drag(msg tea.MouseMsg, x int) {
	if msg.Action == tea.MouseActionRelease {
		b.dragged = none
		return
	}
	if target, onTab := b.at(x); onTab && target != b.dragged {
		b.move(b.dragged, target)
	}
}

func (b *Bar) move(from, to int) {
	if b.preview == from {
		b.preview = to
	} else if b.preview != none {
		b.preview = slices.Index(slices.Insert(slices.Delete(slices.Clone(b.Editors), from, from+1), to, b.Editors[from]), b.Editors[b.preview])
	}
	e := b.Editors[from]
	b.Editors = slices.Insert(slices.Delete(b.Editors, from, from+1), to, e)
	b.Active, b.dragged, b.follow = to, to, true
}

func wheelStep(msg tea.MouseMsg) (int, bool) {
	switch msg.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelLeft:
		return -1, true
	case tea.MouseButtonWheelDown, tea.MouseButtonWheelRight:
		return 1, true
	}
	return 0, false
}

func (b *Bar) scroll(step int) {
	b.follow = false
	b.offset += step * scrollColumns
}

func problems(e *editor.Model, style lipgloss.Style) string {
	count := e.ProblemCount()
	var badge strings.Builder
	for _, severity := range editor.Problems {
		if n := count.Of(severity); n > 0 {
			badge.WriteString(style.Foreground(severity.Color()).Render(" " + icons.Label(severity.Glyph(), fmt.Sprint(n))))
		}
	}
	if badge.Len() == 0 {
		return ""
	}
	return badge.String() + style.Render(badgeGap)
}

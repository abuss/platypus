package statusbar

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"platypus/config"
	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const padding = 1

type Segment struct {
	Text      string
	Action    string
	Style     lipgloss.Style
	HoverIcon string
	Parts     []Part
	Shrink    func(overflow int) Segment
}

type Part struct {
	Text      string
	Color     lipgloss.TerminalColor
	HoverText string
	Link      bool
	Bold      bool
	Action    string
}

type Source func() Segment

type clickable struct {
	span   ui.Span
	action string
}

const noHover = -1

type Bar struct {
	clickables []clickable
	hover      int
	hovering   bool
}

func (b *Bar) Hover(x int) { b.hover, b.hovering = x, true }

func (b *Bar) ClearHover() { b.hovering = false }

func dim() lipgloss.Style { return theme.StatusMuted.Foreground(theme.Muted) }

func Plain(text string) Segment {
	return Segment{Text: text, Style: dim()}
}

func Clickable(text, action string, style lipgloss.Style) Segment {
	return Segment{Text: text, Action: action, Style: style}
}

func (b *Bar) View(width int, layout config.StatusBar, sources map[string]Source) string {
	hover := noHover
	if b.hovering {
		hover = b.hover
	}
	segments := fit(resolve(layout, sources), layout, width)
	leftWidth := padding + lipgloss.Width(rendered(layout.Left, segments))
	rightWidth := lipgloss.Width(rendered(layout.Right, segments))
	centerWidth := lipgloss.Width(rendered(layout.Center, segments))
	centerX := min(max((width-centerWidth)/2, leftWidth), max(width-rightWidth-centerWidth, 0))
	rightX := max(width-rightWidth, leftWidth)

	left, leftClickables := render(layout.Left, segments, padding, hover)
	left = theme.StatusMuted.Render(strings.Repeat(" ", padding)) + left
	center, centerClickables := render(layout.Center, segments, centerX, hover)
	right, rightClickables := render(layout.Right, segments, rightX, hover)
	gapBefore := max(0, centerX-lipgloss.Width(left))
	gapAfter := max(0, rightX-lipgloss.Width(left)-gapBefore-lipgloss.Width(center))
	b.clickables = append(leftClickables, append(centerClickables, rightClickables...)...)
	return lipgloss.NewStyle().MaxWidth(width).Render(
		left + theme.StatusMuted.Render(strings.Repeat(" ", gapBefore)) + center +
			theme.StatusMuted.Render(strings.Repeat(" ", gapAfter)) + right)
}

func (b *Bar) SpanOf(action string) (ui.Span, bool) {
	for _, c := range b.clickables {
		if c.action == action {
			return c.span, true
		}
	}
	return ui.Span{}, false
}

func (b *Bar) ActionAt(x int) string {
	for _, c := range b.clickables {
		if c.span.Contains(x) {
			return c.action
		}
	}
	return ""
}

func resolve(layout config.StatusBar, sources map[string]Source) map[string]Segment {
	segments := map[string]Segment{}
	for _, name := range append(append(slices.Clone(layout.Left), layout.Center...), layout.Right...) {
		if source, known := sources[name]; known {
			segments[name] = source()
		}
	}
	return segments
}

func rendered(names []string, segments map[string]Segment) string {
	out, _ := render(names, segments, 0, noHover)
	return out
}

func (s Segment) clickable() bool {
	return s.Action != "" || slices.ContainsFunc(s.Parts, func(p Part) bool { return p.Action != "" })
}

func (s Segment) render(x, hover int) string {
	width := lipgloss.Width(s.Style.Render(" " + s.Text + " "))
	hovered := s.clickable() && hover >= x && hover < x+width
	rendered := s.Style.Render(" ") + s.body(x+padding, hover, hovered) + s.Style.Render(" ")
	if hovered && s.HoverIcon != "" {
		rendered += dim().Render(s.HoverIcon + " ")
	}
	return rendered
}

func (s Segment) body(x, hover int, hovered bool) string {
	if len(s.Parts) == 0 {
		return s.Style.Underline(hovered).Render(s.Text)
	}
	underlineAll := !slices.ContainsFunc(s.Parts, func(p Part) bool { return p.Link || p.Action != "" })
	var out strings.Builder
	for _, p := range s.Parts {
		width := lipgloss.Width(p.Text)
		onPart := hover >= x && hover < x+width
		underline := hovered && (underlineAll || p.Link) || p.Action != "" && onPart
		style := s.Style.Underline(underline).Bold(p.Bold)
		if p.Color != nil {
			style = style.Foreground(p.Color)
		}
		text := p.Text
		if hovered && p.HoverText != "" {
			text = p.HoverText
		}
		out.WriteString(style.Render(text))
		x += width
	}
	return out.String()
}

func (s Segment) clickables(x, width int) []clickable {
	if s.Action != "" {
		return []clickable{{ui.Span{Start: x, End: x + width}, s.Action}}
	}
	var found []clickable
	x += padding
	for _, p := range s.Parts {
		partWidth := lipgloss.Width(p.Text)
		if p.Action != "" {
			found = append(found, clickable{ui.Span{Start: x, End: x + partWidth}, p.Action})
		}
		x += partWidth
	}
	return found
}

func render(names []string, segments map[string]Segment, x, hover int) (string, []clickable) {
	var out strings.Builder
	var clickables []clickable
	for _, name := range names {
		segment := segments[name]
		if segment.Text == "" {
			continue
		}
		if out.Len() > 0 {
			separator := dim().Render(icons.UI().Separator)
			out.WriteString(separator)
			x += lipgloss.Width(separator)
		}
		rendered := segment.render(x, hover)
		width := lipgloss.Width(rendered)
		clickables = append(clickables, segment.clickables(x, width)...)
		out.WriteString(rendered)
		x += width
	}
	return out.String(), clickables
}

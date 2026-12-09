package statusbar

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
)

const (
	groupGap        = 2
	minSqueezeWidth = 8
	ellipsis        = "…"
)

func fit(segments map[string]Segment, layout config.StatusBar, width int) map[string]Segment {
	for _, name := range layout.Drop {
		for over := overflow(segments, layout, width); over > 0 && segments[name].Text != ""; over = overflow(segments, layout, width) {
			smaller := segments[name].shrunk(over)
			if smaller.Text == segments[name].Text {
				break
			}
			segments[name] = smaller
		}
	}
	return segments
}

func overflow(segments map[string]Segment, layout config.StatusBar, width int) int {
	left, _ := render(layout.Left, segments, padding, noHover)
	center, _ := render(layout.Center, segments, 0, noHover)
	right, _ := render(layout.Right, segments, 0, noHover)
	total := padding + lipgloss.Width(left) + groupGap + lipgloss.Width(right)
	if center != "" {
		total += lipgloss.Width(center) + groupGap
	}
	return total - width
}

func (s Segment) shrunk(overflow int) Segment {
	if s.Shrink == nil {
		return Segment{}
	}
	return s.Shrink(overflow)
}

func squeeze(text string, overflow int) (string, bool) {
	keep := lipgloss.Width(text) - overflow
	if keep < minSqueezeWidth {
		return "", false
	}
	return ansi.Truncate(text, keep, ellipsis), true
}

func Message(text string) Segment {
	segment := Plain(text)
	segment.Shrink = func(overflow int) Segment {
		if squeezed, ok := squeeze(text, overflow); ok {
			return Message(squeezed)
		}
		return Segment{}
	}
	return segment
}

func shorterPath(path string) string {
	first, rest, nested := strings.Cut(path, "/")
	if nested && strings.Contains(rest, "/") && !strings.HasPrefix(rest, ellipsis+"/") {
		return first + "/" + ellipsis + "/" + filepath.Base(path)
	}
	return filepath.Base(path)
}

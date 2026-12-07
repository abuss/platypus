package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/lucasb-eyer/go-colorful"

	"platypus/internal/theme"
)

const (
	FadeWidth = 4
	fadeRows  = 1
)

func fadeTarget() lipgloss.Color {
	if theme.Bg != "" {
		return theme.Bg
	}
	return theme.Border
}

func FadeColor(step, steps int) (lipgloss.Color, bool) {
	from, errFrom := colorful.Hex(string(theme.Muted))
	to, errTo := colorful.Hex(string(fadeTarget()))
	if errFrom != nil || errTo != nil {
		return "", false
	}
	nearness := float64(step+1) / float64(steps+1)
	return lipgloss.Color(to.BlendRgb(from, nearness).Hex()), true
}

func fadedCells(s string, from, to int, stepAt func(cell int) int) string {
	var out strings.Builder
	for cell := from; cell < to; cell++ {
		char := ansi.Strip(ansi.Cut(s, cell, cell+1))
		color, ok := FadeColor(stepAt(cell), FadeWidth)
		if !ok {
			return ansi.Cut(s, from, to)
		}
		out.WriteString(lipgloss.NewStyle().Foreground(color).Render(char))
	}
	return out.String()
}

func FadeEdges(s string, width int, left, right bool) string {
	if width < 2*FadeWidth {
		return s
	}
	return fadeLeft(fadeRight(s, width, right), width, left)
}

func fadeLeft(s string, width int, fade bool) string {
	if !fade {
		return s
	}
	return fadedCells(s, 0, FadeWidth, func(cell int) int { return cell }) + ansi.Cut(s, FadeWidth, width)
}

func fadeRight(s string, width int, fade bool) string {
	if !fade {
		return s
	}
	return ansi.Cut(s, 0, width-FadeWidth) + fadedCells(s, width-FadeWidth, width, func(cell int) int { return width - 1 - cell })
}

const NoRow = -1

func FadeRows(view string, top, bottom bool, keep int) string {
	lines := strings.Split(view, "\n")
	if len(lines) < 2*fadeRows {
		return view
	}
	for k := range fadeRows {
		fadeRow(lines, k, k, top && k != keep)
		fadeRow(lines, len(lines)-1-k, k, bottom && len(lines)-1-k != keep)
	}
	return strings.Join(lines, "\n")
}

func fadeRow(lines []string, row, step int, fade bool) {
	if color, ok := FadeColor(step, fadeRows); ok && fade {
		lines[row] = lipgloss.NewStyle().Foreground(color).Render(ansi.Strip(lines[row]))
	}
}

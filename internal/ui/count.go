package ui

import (
	"github.com/charmbracelet/lipgloss"
)

func Count(glyph, text string, color lipgloss.Color, around lipgloss.Style) string {
	return around.Foreground(color).Render(glyph + " " + text)
}

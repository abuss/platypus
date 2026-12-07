package icons

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"platypus/config"
	"platypus/internal/theme"
)

type Icon struct {
	Glyph string
	Color lipgloss.Color
}

var table config.Icons

func init() { Configure(config.Builtin().Icons) }

func Configure(icons config.Icons) { table = icons }

func For(path string, isDir, open bool) Icon {
	return fromConfig(lookup(strings.ToLower(filepath.Base(path)), isDir, open))
}

func lookup(name string, isDir, open bool) config.Icon {
	switch {
	case isDir && open:
		return table.FolderOpen
	case isDir:
		return table.Folder
	}
	if icon, ok := table.ByName[name]; ok {
		return icon
	}
	if icon, ok := table.ByExtension[filepath.Ext(name)]; ok {
		return icon
	}
	return table.File
}

func UI() config.UIIcons { return table.UI }

func Label(glyph, text string) string { return strings.TrimSpace(glyph + " " + text) }

const (
	glyphWidth   = 1
	leadingGap   = 2
	LeadingWidth = glyphWidth + leadingGap
)

// SectionLabel is a muted glyph and title, as section headers show them.
func SectionLabel(glyph, title string) string {
	return Leading(glyph, lipgloss.NoColor{}) + lipgloss.NewStyle().Foreground(theme.Muted).Render(title)
}

func Leading(glyph string, bg lipgloss.TerminalColor) string {
	return lipgloss.NewStyle().Foreground(theme.Muted).Background(bg).Width(LeadingWidth).Render(glyph)
}

func fromConfig(i config.Icon) Icon { return Icon{i.Glyph, lipgloss.Color(i.Color)} }

func (i Icon) Render(bg lipgloss.TerminalColor) string {
	return lipgloss.NewStyle().Foreground(i.Color).Background(bg).Render(i.Glyph)
}

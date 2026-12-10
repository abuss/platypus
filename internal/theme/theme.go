package theme

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"platypus/config"
)

var (
	Bg, PanelBg, Border, Fg, Muted, Accent lipgloss.Color
	Success, ModalBorder                   lipgloss.Color
	SelBg, MatchBg, CursorRow, HoverBg     lipgloss.Color
	ErrorFg, WarnFg                        lipgloss.Color
	Gutter, GutterActive                   lipgloss.Style
	TreeSel, TreeHover                     lipgloss.Style
	TabBar, Tab, TabActive, TabHover       lipgloss.Style
	Status, StatusMuted, Prompt            lipgloss.Style
)

var Generation int

var syntax map[string]string

var styleName string

func init() { Apply(config.Builtin().Theme) }

func Apply(t config.Theme) {
	Generation++
	syntax, styleName = t.Syntax, t.SyntaxTheme
	Bg, PanelBg, Border = lipgloss.Color(t.Background), lipgloss.Color(t.PanelBackground), lipgloss.Color(t.Border)
	Fg, Muted, Accent = lipgloss.Color(t.Foreground), lipgloss.Color(t.Muted), lipgloss.Color(t.Accent)
	Success, ModalBorder = orAccent(t.Success), orAccent(t.ModalBorder)
	SelBg, MatchBg, CursorRow = lipgloss.Color(t.Selection), lipgloss.Color(t.SearchMatch), lipgloss.Color(t.CursorLine)
	ErrorFg, WarnFg = lipgloss.Color(t.Error), lipgloss.Color(t.Warning)
	bright, dark, statusBg := lipgloss.Color(t.BrightText), lipgloss.Color(t.DarkText), lipgloss.Color(t.StatusBar)

	Gutter = lipgloss.NewStyle().Foreground(Muted)
	GutterActive = lipgloss.NewStyle().Foreground(Fg)
	TreeSel = lipgloss.NewStyle().Background(SelBg).Foreground(bright)
	HoverBg = CursorRow
	if t.CursorLine == "" {
		HoverBg = Border
	}
	TreeHover = lipgloss.NewStyle().Background(HoverBg)
	TabBar = lipgloss.NewStyle().Background(PanelBg)
	Tab = lipgloss.NewStyle().Foreground(Muted)
	TabActive = lipgloss.NewStyle().Foreground(bright).Bold(true)
	TabHover = lipgloss.NewStyle().Foreground(Fg)
	Status = lipgloss.NewStyle().Background(Accent).Foreground(dark)
	StatusMuted = lipgloss.NewStyle().Background(statusBg).Foreground(Fg)
	Prompt = lipgloss.NewStyle().Background(statusBg).Foreground(bright)
	git, onGitChange = t.Git, dark
}

var (
	git         map[string]config.Marker
	onGitChange lipgloss.Color
)

func GitStatus(name string) (lipgloss.Style, string) {
	marker := git[name]
	return lipgloss.NewStyle().Foreground(lipgloss.Color(marker.Color)), marker.Badge
}

// GitLineNumber colours a changed line's number like the footer shows that change.
func GitLineNumber(change string, number lipgloss.Style) lipgloss.Style {
	marker, ok := git[change]
	if !ok {
		return number
	}
	return number.Background(lipgloss.Color(marker.Color)).Foreground(onGitChange)
}

const reset = "\x1b[0m"

func PaintBackground(screen string) string {
	if Bg == "" {
		return screen
	}
	sequence := lipgloss.ColorProfile().Color(string(Bg)).Sequence(true)
	if sequence == "" {
		return screen
	}
	background := "\x1b[" + sequence + "m"
	return background + strings.ReplaceAll(screen, reset, reset+background) + reset
}

func orAccent(color string) lipgloss.Color {
	if color == "" {
		return Accent
	}
	return lipgloss.Color(color)
}

// styleName picks the palette's fallback style for the "auto" syntax theme.
func StyleName() string { return styleName }

// SyntaxColor finds the color for a tree-sitter scope by longest-prefix match.
func SyntaxColor(scope string) lipgloss.Color {
	best, bestLen := "", -1
	for name, color := range syntax {
		if (name == scope || strings.HasPrefix(scope, name+".")) && len(name) > bestLen {
			best, bestLen = color, len(name)
		}
	}
	return lipgloss.Color(best)
}

func Modal() lipgloss.Style {
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ModalBorder)
}

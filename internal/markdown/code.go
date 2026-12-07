package markdown

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/icons"
	"platypus/internal/theme"
)

const (
	boxPadding  = 1
	minBoxInner = 4
	// colouredCodeChars is about 40 ms of lexing; larger code is shown plain so it opens at once.
	colouredCodeChars = 64 << 10
)

func highlight(code, language, syntaxTheme string) []string {
	code = strings.TrimSuffix(code, "\n")
	if len(code) > colouredCodeChars {
		return strings.Split(code, "\n")
	}
	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(nil, code)
	if err != nil {
		return strings.Split(code, "\n")
	}
	palette := styles.Get(syntaxTheme)
	lines := []string{""}
	for token := tokens(); token != chroma.EOF; token = tokens() {
		for i, part := range strings.Split(token.Value, "\n") {
			if i > 0 {
				lines = append(lines, "")
			}
			if part != "" {
				lines[len(lines)-1] += tokenStyle(palette, token.Type).Render(part)
			}
		}
	}
	return lines
}

func tokenStyle(palette *chroma.Style, kind chroma.TokenType) lipgloss.Style {
	entry := palette.Get(kind)
	st := lipgloss.NewStyle().Bold(entry.Bold == chroma.Yes).Italic(entry.Italic == chroma.Yes)
	if entry.Colour.IsSet() {
		st = st.Foreground(lipgloss.Color(entry.Colour.String()))
	}
	return st
}

func (d *document) codeBox(code, language string, width int) []line {
	inner := max(minBoxInner, width-2-2*boxPadding)
	var body []line
	for _, l := range highlight(code, language, d.opts.SyntaxTheme) {
		body = append(body, line{text: l})
	}
	body = hardWrap(body, inner)
	border := lipgloss.NewStyle().Foreground(theme.Border)
	button := " " + icons.UI().Copy + " "
	fill := inner + 2*boxPadding - lipgloss.Width(button)
	top := line{
		text:  border.Render("╭"+strings.Repeat("─", fill)) + lipgloss.NewStyle().Foreground(theme.Muted).Render(button) + border.Render("╮"),
		spots: []spot{{from: 1 + fill, to: 1 + fill + lipgloss.Width(button), target: strings.TrimSuffix(code, "\n"), copy: true}},
	}
	out := []line{top}
	pad := strings.Repeat(" ", boxPadding)
	for _, l := range body {
		out = append(out, line{text: border.Render("│") + pad + l.text + strings.Repeat(" ", max(0, inner-l.width())) + pad + border.Render("│")})
	}
	return append(out, line{text: border.Render("╰" + strings.Repeat("─", inner+2*boxPadding) + "╯")})
}

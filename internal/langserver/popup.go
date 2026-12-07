package langserver

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/glamour"
	glamouransi "github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/editor"
	"platypus/internal/theme"
)

const (
	popupW          = 72
	popupLines      = 16
	popupWrapInset  = 6
	popupFrameInset = 4
)

func popupBox() lipgloss.Style { return theme.Modal().Padding(0, 1) }

func (s *Session) renderPopup(md string) string { return s.popupFor(nil, md) }

func (s *Session) popupFor(problems []editor.Diag, md string) string {
	var lines []string
	for _, d := range problems {
		for _, line := range strings.Split(ansi.Wordwrap(d.Message, popupW-popupWrapInset, ""), "\n") {
			lines = append(lines, editor.SeverityStyle(d.Severity).Render(line))
		}
	}
	if md != "" && len(lines) > 0 {
		lines = append(lines, "")
	}
	if md != "" {
		lines = append(lines, strings.Split(s.markdown(md), "\n")...)
	}
	return popupBox().Render(strings.Join(fitPopup(lines), "\n"))
}

var markdownLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

func (s *Session) markdown(md string) string { return s.markdownAt(md, popupW) }

func (s *Session) markdownAt(md string, width int) string {
	md = markdownLink.ReplaceAllString(md, "$1")
	renderer, err := s.markdownRenderer(width - popupWrapInset)
	if err != nil {
		return md
	}
	rendered, err := renderer.Render(md)
	if err != nil {
		return md
	}
	return strings.Trim(rendered, "\n")
}

func (s *Session) markdownRenderer(wrap int) (*glamour.TermRenderer, error) {
	if renderer, made := s.md[wrap]; made {
		return renderer, nil
	}
	renderer, err := glamour.NewTermRenderer(glamour.WithStyles(compactMarkdownStyle()), glamour.WithWordWrap(wrap), glamour.WithColorProfile(lipgloss.ColorProfile()))
	if err == nil {
		s.md[wrap] = renderer
	}
	return renderer, err
}

func fitPopup(lines []string) []string { return fitPopupTo(lines, popupW) }

func fitPopupTo(lines []string, width int) []string {
	lines = trimBlankEdges(lines)
	if len(lines) > popupLines {
		lines = append(lines[:popupLines-1], theme.Gutter.Render("…"))
	}
	fitted := make([]string, len(lines))
	for i, l := range lines {
		fitted[i] = ansi.Truncate(trimTrailingSpace(l), width-popupFrameInset, "…")
	}
	return fitted
}

func compactMarkdownStyle() glamouransi.StyleConfig {
	style := styles.DarkStyleConfig
	noMargin := uint(0)
	style.Document.BlockPrefix, style.Document.BlockSuffix, style.Document.Margin = "", "", &noMargin
	style.CodeBlock.Margin = &noMargin
	style.HorizontalRule.Format = ""
	for _, heading := range []*glamouransi.StyleBlock{&style.H2, &style.H3, &style.H4, &style.H5, &style.H6} {
		heading.Prefix = ""
	}
	return style
}

func isBlank(line string) bool { return strings.TrimSpace(ansi.Strip(line)) == "" }

func trimBlankEdges(lines []string) []string {
	for len(lines) > 0 && isBlank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 0 && isBlank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func trimTrailingSpace(line string) string {
	visible := ansi.StringWidth(strings.TrimRight(ansi.Strip(line), " "))
	return ansi.Truncate(line, visible, "")
}

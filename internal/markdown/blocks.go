package markdown

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"

	"platypus/internal/icons"
	"platypus/internal/theme"
)

const (
	ruleGlyph    = "─"
	quoteBar     = "│ "
	alertBar     = "▎"
	markerGap    = 1
	sectionLevel = 2
)

var (
	bullets     = []string{"•", "◦", "▪"}
	alertStart  = regexp.MustCompile(`(?i)^\[!(note|tip|important|warning|caution)\]\s*$`)
	alertColors = map[string]string{"note": "#4493f8", "tip": "#3fb950", "important": "#ab7df8", "warning": "#d29922", "caution": "#f85149"}
)

type document struct {
	*renderer
	source []byte
}

func (d *document) blocks(parent ast.Node, width int, tight bool) []line {
	var out []line
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		block := d.block(child, width)
		if len(block) == 0 {
			continue
		}
		if len(out) > 0 && !tight {
			out = append(out, line{})
		}
		out = append(out, block...)
	}
	return out
}

func (d *document) block(n ast.Node, width int) []line {
	switch n := n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		if images := d.imageBlock(n, width); images != nil {
			return images
		}
		return wrap(d.inline(n, style{}), width)
	case *ast.Heading:
		return d.heading(n, width)
	case *ast.ThematicBreak:
		return []line{rule(width)}
	case *ast.FencedCodeBlock:
		return d.codeBox(d.lines(n), string(n.Language(d.source)), width)
	case *ast.CodeBlock:
		return d.codeBox(d.lines(n), "", width)
	case *ast.Blockquote:
		return d.quote(n, width)
	case *ast.List:
		return d.list(n, width)
	case *ast.HTMLBlock:
		raw := d.lines(n)
		if n.HasClosure() {
			raw += string(n.ClosureLine.Value(d.source))
		}
		return d.html(raw, width)
	case *east.Table:
		return d.table(n, width)
	}
	return d.blocks(n, width, false)
}

func (d *document) lines(n ast.Node) string {
	var text strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		segment := n.Lines().At(i)
		text.Write(segment.Value(d.source))
	}
	return text.String()
}

func rule(width int) line {
	return line{text: lipgloss.NewStyle().Foreground(theme.Border).Render(strings.Repeat(ruleGlyph, width))}
}

func (d *document) heading(n *ast.Heading, width int) []line {
	s := style{bold: true, color: theme.Fg}
	switch {
	case n.Level == 1:
		s.color = theme.Accent
	case n.Level > 4:
		s.color = theme.Muted
	}
	out := wrap(d.inline(n, s), width)
	if n.Level <= sectionLevel {
		out = append(out, rule(width))
	}
	return out
}

func (d *document) list(n *ast.List, width int) []line {
	markerWidth := lipgloss.Width(bullets[0])
	if n.IsOrdered() {
		markerWidth = len(fmt.Sprint(n.Start+n.ChildCount()-1)) + 1
	}
	var out []line
	number := n.Start
	for item := n.FirstChild(); item != nil; item = item.NextSibling() {
		marker := bullets[d.depth%len(bullets)]
		if n.IsOrdered() {
			marker = fmt.Sprintf("%*d.", markerWidth-1, number)
			number++
		}
		d.depth++
		body := d.blocks(item, width-markerWidth-markerGap, n.IsTight)
		d.depth--
		if len(body) == 0 {
			body = []line{{}}
		}
		if len(out) > 0 && !n.IsTight {
			out = append(out, line{})
		}
		lead := lipgloss.NewStyle().Foreground(theme.Muted).Render(marker) + strings.Repeat(" ", markerGap)
		out = append(out, prefix(body, lead, strings.Repeat(" ", markerWidth+markerGap))...)
	}
	return out
}

func (d *document) quote(n *ast.Blockquote, width int) []line {
	if kind, ok := d.takeAlertTitle(n); ok {
		color := lipgloss.NewStyle().Foreground(lipgloss.Color(alertColors[kind]))
		bar := color.Render(alertBar) + " "
		title := line{text: bar + color.Bold(true).Render(icons.UI().Alerts[kind]+" "+strings.ToUpper(kind[:1])+kind[1:])}
		return append([]line{title}, prefix(d.blocks(n, width-lipgloss.Width(bar), false), bar, bar)...)
	}
	bar := lipgloss.NewStyle().Foreground(theme.Border).Render(quoteBar)
	return prefix(d.blocks(n, width-lipgloss.Width(bar), false), bar, bar)
}

// takeAlertTitle removes GitHub's [!NOTE]-style first line from a quote and says which alert it was.
func (d *document) takeAlertTitle(n *ast.Blockquote) (string, bool) {
	first, ok := n.FirstChild().(*ast.Paragraph)
	if !ok || first.Lines().Len() == 0 {
		return "", false
	}
	segment := first.Lines().At(0)
	match := alertStart.FindStringSubmatch(strings.TrimSpace(string(segment.Value(d.source))))
	if match == nil {
		return "", false
	}
	for child := first.FirstChild(); child != nil; {
		next := child.NextSibling()
		first.RemoveChild(first, child)
		if t, ok := child.(*ast.Text); ok && (t.SoftLineBreak() || t.HardLineBreak()) {
			break
		}
		child = next
	}
	if first.FirstChild() == nil {
		n.RemoveChild(n, first)
	}
	return strings.ToLower(match[1]), true
}

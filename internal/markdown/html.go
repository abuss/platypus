package markdown

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"golang.org/x/net/html"
	htmlatom "golang.org/x/net/html/atom"
)

var (
	blockTags         = map[string]bool{"p": true, "div": true, "center": true, "section": true, "table": true, "picture": true, "ul": true, "ol": true, "details": true, "hr": true, "pre": true, "blockquote": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true}
	darkScheme        = regexp.MustCompile(`prefers-color-scheme:\s*dark`)
	markdownSpecial   = strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "`", "\\`", "<", `\<`, "#", `\#`)
	collapsibleSpaces = regexp.MustCompile(`\s+`)
)

// html draws an HTML block: block elements are laid out here, and runs of inline content
// become Markdown again so they wrap, link and style like the rest of the page.
func (d *document) html(raw string, width int) []line {
	nodes, err := html.ParseFragment(strings.NewReader(raw), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: htmlatom.Body})
	if err != nil {
		return nil
	}
	return d.htmlNodes(nodes, width)
}

func (d *document) htmlNodes(nodes []*html.Node, width int) []line {
	var blocks [][]line
	var inline strings.Builder
	flush := func() {
		if strings.TrimSpace(inline.String()) != "" {
			blocks = append(blocks, d.markdown(inline.String(), width))
		}
		inline.Reset()
	}
	for _, n := range nodes {
		if n.Type == html.ElementNode && blockTags[n.Data] {
			flush()
			blocks = append(blocks, d.htmlBlock(n, width))
			continue
		}
		inline.WriteString(inlineMarkdown(n))
	}
	flush()
	return joinBlocks(blocks...)
}

func children(n *html.Node) []*html.Node {
	var out []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = append(out, c)
	}
	return out
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, name) {
			return a.Val
		}
	}
	return ""
}

func (d *document) htmlBlock(n *html.Node, width int) []line {
	switch n.Data {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return d.markdown(strings.Repeat("#", int(n.Data[1]-'0'))+" "+inlineMarkdown(n), width)
	case "table":
		return d.htmlTable(n, width)
	case "picture":
		return d.picture(n, width)
	case "hr":
		return []line{rule(width)}
	case "pre":
		return d.codeBox(textOf(n), "", width)
	case "ul", "ol":
		return d.markdown(htmlList(n), width)
	case "details":
		return d.details(n, width)
	}
	inner := d.htmlNodes(children(n), width)
	if n.Data == "center" || strings.EqualFold(attr(n, "align"), "center") {
		return centered(inner, width)
	}
	return inner
}

func (d *document) details(n *html.Node, width int) []line {
	var rest []*html.Node
	var summary string
	for _, c := range children(n) {
		if c.Type == html.ElementNode && c.Data == "summary" {
			summary = "**" + strings.TrimSpace(inlineMarkdown(c)) + "**"
			continue
		}
		rest = append(rest, c)
	}
	return joinBlocks(d.markdown(summary, width), d.htmlNodes(rest, width))
}

// picture shows the dark-scheme source, as the preview is dark, and falls back to its <img>.
func (d *document) picture(n *html.Node, width int) []line {
	var target, alt string
	for _, c := range children(n) {
		switch {
		case c.Data == "source" && darkScheme.MatchString(attr(c, "media")):
			if sources := strings.Fields(attr(c, "srcset")); len(sources) > 0 {
				target = sources[0]
			}
		case c.Data == "img":
			alt = attr(c, "alt")
			if target == "" {
				target = attr(c, "src")
			}
		}
	}
	if picture, ok := d.drawImage(target, width); ok {
		return picture
	}
	return d.markdown(fmt.Sprintf("![%s](<%s>)", alt, target), width)
}

func (d *document) htmlTable(n *html.Node, width int) []line {
	var rows [][]*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for _, c := range children(n) {
			if c.Type != html.ElementNode {
				continue
			}
			if c.Data == "tr" {
				var cells []*html.Node
				for _, td := range children(c) {
					if td.Data == "td" || td.Data == "th" {
						cells = append(cells, td)
					}
				}
				rows = append(rows, cells)
				continue
			}
			walk(c)
		}
	}
	walk(n)
	if len(rows) == 0 || len(rows[0]) == 0 {
		return nil
	}
	columns := len(rows[0])
	cellWidth := max(1, (width-(columns+1)-2*cellPadding*columns)/columns)
	widths := make([]int, columns)
	for i := range widths {
		widths[i] = cellWidth
	}
	laidOut := make([][]cell, len(rows))
	for r, cells := range rows {
		for _, td := range cells {
			laidOut[r] = append(laidOut[r], cell{lines: d.htmlNodes(children(td), cellWidth)})
		}
	}
	return grid(laidOut, widths, func(int) bool { return true })
}

func htmlList(n *html.Node) string {
	var items strings.Builder
	number := 1
	for _, li := range children(n) {
		if li.Data != "li" {
			continue
		}
		marker := "-"
		if n.Data == "ol" {
			marker = fmt.Sprintf("%d.", number)
			number++
		}
		fmt.Fprintf(&items, "%s %s\n", marker, strings.TrimSpace(inlineMarkdown(li)))
	}
	return items.String()
}

func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var text strings.Builder
	for _, c := range children(n) {
		text.WriteString(textOf(c))
	}
	return text.String()
}

func inlineMarkdown(n *html.Node) string {
	if n.Type == html.TextNode {
		return markdownSpecial.Replace(collapsibleSpaces.ReplaceAllString(n.Data, " "))
	}
	if n.Type != html.ElementNode {
		return ""
	}
	var inner strings.Builder
	for _, c := range children(n) {
		inner.WriteString(inlineMarkdown(c))
	}
	content := inner.String()
	switch n.Data {
	case "a":
		if strings.TrimSpace(content) == "" {
			return ""
		}
		return "[" + content + "](<" + attr(n, "href") + ">)"
	case "img":
		return "![" + markdownSpecial.Replace(attr(n, "alt")) + "](<" + attr(n, "src") + ">)"
	case "kbd", "code":
		return "`" + textOf(n) + "`"
	case "b", "strong":
		return wrapNonEmpty("**", content)
	case "i", "em":
		return wrapNonEmpty("*", content)
	case "s", "del", "strike":
		return wrapNonEmpty("~~", content)
	case "br":
		return "\\\n"
	case "source":
		return ""
	}
	return content
}

func wrapNonEmpty(mark, content string) string {
	if strings.TrimSpace(content) == "" {
		return content
	}
	return mark + strings.TrimSpace(content) + mark
}

// imageBlock draws a paragraph made only of local images, each on its own rows.
func (d *document) imageBlock(n ast.Node, width int) []line {
	var targets []string
	var collect func(ast.Node) bool
	collect = func(parent ast.Node) bool {
		for c := parent.FirstChild(); c != nil; c = c.NextSibling() {
			switch c := c.(type) {
			case *ast.Image:
				targets = append(targets, string(c.Destination))
			case *ast.Link:
				if !collect(c) {
					return false
				}
			case *ast.Text:
				if strings.TrimSpace(string(c.Segment.Value(d.source))) != "" {
					return false
				}
			default:
				return false
			}
		}
		return true
	}
	if !collect(n) || len(targets) == 0 {
		return nil
	}
	var blocks [][]line
	for _, target := range targets {
		picture, ok := d.drawImage(target, width)
		if !ok {
			return nil
		}
		blocks = append(blocks, picture)
	}
	return joinBlocks(blocks...)
}

func (d *document) drawImage(target string, width int) ([]line, bool) {
	if d.opts.Image == nil || target == "" {
		return nil, false
	}
	rows, ok := d.opts.Image(target, width)
	if !ok {
		return nil, false
	}
	*d.images = append(*d.images, target)
	out := make([]line, len(rows))
	for i, row := range rows {
		out[i] = line{text: row}
	}
	return out, true
}

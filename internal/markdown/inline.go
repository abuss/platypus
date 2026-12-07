package markdown

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	emojiast "github.com/yuin/goldmark-emoji/ast"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"

	"platypus/internal/theme"
)

const (
	overflow = "…"
	taskDone = "[✓] "
	taskOpen = "[ ] "
)

var (
	htmlTag  = regexp.MustCompile(`(?is)^<(/?)([a-z][a-z0-9]*)\b([^>]*?)/?>$`)
	htmlAttr = regexp.MustCompile(`(?is)\b([a-z-]+)\s*=\s*"([^"]*)"`)
)

type style struct {
	bold, italic, strike, code bool
	color                      lipgloss.TerminalColor
	link                       string
}

func (s style) render(text string) string {
	st := lipgloss.NewStyle().Bold(s.bold).Italic(s.italic).Strikethrough(s.strike)
	if s.color != nil {
		st = st.Foreground(s.color)
	}
	if s.code {
		st = st.Foreground(theme.Fg).Background(theme.Border)
	}
	if s.link != "" {
		st = st.Foreground(theme.Accent).Underline(true)
	}
	return st.Render(text)
}

// atom is a word, a space or a break; styled is set when it is drawn whole, like a badge.
type atom struct {
	text, styled string
	style        style
	space, brk   bool
}

func (a atom) width() int {
	if a.styled != "" {
		return lipgloss.Width(a.styled)
	}
	return lipgloss.Width(a.text)
}

func (a atom) draw() string {
	if a.styled != "" {
		return a.styled
	}
	return a.style.render(a.text)
}

func words(text string, s style) []atom {
	var out []atom
	for i, word := range strings.Split(text, " ") {
		if i > 0 {
			out = append(out, atom{text: " ", style: s, space: true})
		}
		if word != "" {
			out = append(out, atom{text: word, style: s})
		}
	}
	return out
}

func (d *document) inline(n ast.Node, s style) []atom {
	var out []atom
	var open []style
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		switch c := child.(type) {
		case *ast.Text:
			out = append(out, words(string(c.Segment.Value(d.source)), s)...)
			switch {
			case c.HardLineBreak():
				out = append(out, atom{brk: true})
			case c.SoftLineBreak():
				out = append(out, atom{text: " ", style: s, space: true})
			}
		case *ast.String:
			out = append(out, words(string(c.Value), s)...)
		case *ast.CodeSpan:
			code := s
			code.code = true
			out = append(out, words(d.plainText(c), code)...)
		case *ast.Emphasis:
			inner := s
			inner.italic, inner.bold = s.italic || c.Level == 1, s.bold || c.Level > 1
			out = append(out, d.inline(c, inner)...)
		case *east.Strikethrough:
			inner := s
			inner.strike = true
			out = append(out, d.inline(c, inner)...)
		case *ast.Link:
			inner := s
			inner.link = string(c.Destination)
			out = append(out, d.inline(c, inner)...)
		case *ast.AutoLink:
			inner, url := s, string(c.URL(d.source))
			if c.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(url, "mailto:") {
				url = "mailto:" + url
			}
			inner.link = url
			out = append(out, words(string(c.Label(d.source)), inner)...)
		case *ast.Image:
			out = append(out, imageAtom(string(c.Destination), d.plainText(c), s))
		case *ast.RawHTML:
			s, open, out = d.rawHTML(c, s, open, out)
		case *east.TaskCheckBox:
			box := taskOpen
			if c.IsChecked {
				box = taskDone
			}
			out = append(out, words(box, style{color: theme.Muted})...)
		case *emojiast.Emoji:
			out = append(out, atom{text: string(c.Value.Unicode), style: s})
		default:
			out = append(out, d.inline(c, s)...)
		}
	}
	return out
}

func (d *document) plainText(n ast.Node) string {
	var text strings.Builder
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		switch c := child.(type) {
		case *ast.Text:
			text.Write(c.Segment.Value(d.source))
		case *ast.String:
			text.Write(c.Value)
		default:
			text.WriteString(d.plainText(c))
		}
	}
	return text.String()
}

// rawHTML applies inline tags such as <kbd>, <b> or <a> to the text that follows them.
func (d *document) rawHTML(n *ast.RawHTML, s style, open []style, out []atom) (style, []style, []atom) {
	var raw strings.Builder
	for i := 0; i < n.Segments.Len(); i++ {
		segment := n.Segments.At(i)
		raw.Write(segment.Value(d.source))
	}
	match := htmlTag.FindStringSubmatch(strings.TrimSpace(raw.String()))
	if match == nil {
		return s, open, out
	}
	closing, name, attrs := match[1] == "/", strings.ToLower(match[2]), attributes(match[3])
	switch {
	case name == "br":
		return s, open, append(out, atom{brk: true})
	case name == "img":
		return s, open, append(out, imageAtom(attrs["src"], attrs["alt"], s))
	case closing:
		if len(open) > 0 {
			return open[len(open)-1], open[:len(open)-1], out
		}
		return s, open, out
	}
	inner := s
	switch name {
	case "b", "strong":
		inner.bold = true
	case "i", "em":
		inner.italic = true
	case "s", "del", "strike":
		inner.strike = true
	case "kbd", "code":
		inner.code = true
	case "a":
		inner.link = attrs["href"]
	}
	return inner, append(open, s), out
}

func attributes(raw string) map[string]string {
	attrs := map[string]string{}
	for _, m := range htmlAttr.FindAllStringSubmatch(raw, -1) {
		attrs[strings.ToLower(m[1])] = m[2]
	}
	return attrs
}

func imageAtom(src, alt string, s style) atom {
	return atom{text: alt, styled: badge(src, alt), style: s}
}

// wrap fills lines word by word up to width, keeping where each link lands.
func wrap(atoms []atom, width int) []line {
	width = max(1, width)
	var out []line
	var current []atom
	used := 0
	flush := func() {
		for len(current) > 0 && current[len(current)-1].space {
			current = current[:len(current)-1]
		}
		out = append(out, drawLine(current))
		current, used = nil, 0
	}
	for _, a := range atoms {
		switch {
		case a.brk:
			flush()
			continue
		case a.space && used == 0:
			continue
		case used > 0 && used+a.width() > width:
			flush()
			if a.space {
				continue
			}
		}
		if a.styled != "" && a.width() > width {
			a.styled = ansi.Truncate(a.styled, width, overflow)
		}
		for a.styled == "" && a.width() > width {
			head := ansi.Truncate(a.text, width-used, "")
			if head == "" {
				head = string([]rune(a.text)[:1])
			}
			current = append(current, atom{text: head, style: a.style})
			flush()
			a.text = strings.TrimPrefix(a.text, head)
		}
		current = append(current, a)
		used += a.width()
	}
	if len(current) > 0 {
		flush()
	}
	return out
}

func drawLine(atoms []atom) line {
	var l line
	var text strings.Builder
	x := 0
	for _, a := range atoms {
		w := a.width()
		text.WriteString(a.draw())
		if target := a.style.link; target != "" {
			if last := len(l.spots) - 1; last >= 0 && l.spots[last].target == target && l.spots[last].to == x {
				l.spots[last].to += w
			} else {
				l.spots = append(l.spots, spot{from: x, to: x + w, target: target})
			}
		}
		x += w
	}
	l.text = text.String()
	return l
}

func hardWrap(lines []line, width int) []line {
	var out []line
	for _, l := range lines {
		for _, part := range strings.Split(ansi.Hardwrap(l.text, width, true), "\n") {
			out = append(out, line{text: part})
		}
	}
	return out
}

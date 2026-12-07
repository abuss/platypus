// Package markdown draws Markdown for the terminal from goldmark's parsed document,
// and records where its links and copy buttons land so clicks can find them.
package markdown

import (
	"strings"

	"github.com/yuin/goldmark"
	emoji "github.com/yuin/goldmark-emoji"
	"github.com/yuin/goldmark/extension"
	gtext "github.com/yuin/goldmark/text"

	"github.com/charmbracelet/lipgloss"
)

const Margin = 2

type Hotspot struct {
	Row, From, To int
	Target        string
}

type Doc struct {
	Lines  []string
	Links  []Hotspot
	Copies []Hotspot
	Images []string
}

type Options struct {
	Width       int
	SyntaxTheme string
	Image       func(target string, width int) ([]string, bool)
}

var parser = goldmark.New(goldmark.WithExtensions(extension.GFM, emoji.Emoji)).Parser()

func Render(source string, o Options) Doc {
	r := &renderer{opts: o, images: &[]string{}}
	lines := shift(r.markdown(source, max(1, o.Width-2*Margin)), Margin)
	return collect(lines, *r.images)
}

// Code draws highlighted code without a box, for files shown whole such as JSON.
func Code(code, language, syntaxTheme string, width int) []string {
	var lines []line
	for _, l := range highlight(code, language, syntaxTheme) {
		lines = append(lines, line{text: l})
	}
	return collect(shift(hardWrap(lines, max(1, width-2*Margin)), Margin), nil).Lines
}

type spot struct {
	from, to int
	target   string
	copy     bool
}

type line struct {
	text  string
	spots []spot
}

func (l line) width() int { return lipgloss.Width(l.text) }

type renderer struct {
	opts   Options
	images *[]string
	depth  int
}

func (r *renderer) markdown(source string, width int) []line {
	src := []byte(source)
	sub := &renderer{opts: r.opts, images: r.images, depth: r.depth}
	return (&document{renderer: sub, source: src}).blocks(parser.Parse(gtext.NewReader(src)), width, false)
}

func collect(lines []line, images []string) Doc {
	doc := Doc{Images: images}
	for row, l := range lines {
		doc.Lines = append(doc.Lines, l.text)
		for _, s := range l.spots {
			hotspot := Hotspot{Row: row, From: s.from, To: s.to, Target: s.target}
			if s.copy {
				doc.Copies = append(doc.Copies, hotspot)
			} else {
				doc.Links = append(doc.Links, hotspot)
			}
		}
	}
	return doc
}

func shift(lines []line, by int) []line {
	return prefix(lines, strings.Repeat(" ", by), strings.Repeat(" ", by))
}

// prefix puts first before the first line and rest before the others, moving their hotspots along.
func prefix(lines []line, first, rest string) []line {
	out := make([]line, len(lines))
	for i, l := range lines {
		lead := rest
		if i == 0 {
			lead = first
		}
		if l.text == "" && strings.TrimSpace(lead) == "" {
			continue
		}
		out[i] = line{text: lead + l.text, spots: moved(l.spots, lipgloss.Width(lead))}
	}
	return out
}

func moved(spots []spot, by int) []spot {
	out := make([]spot, len(spots))
	for i, s := range spots {
		out[i] = spot{from: s.from + by, to: s.to + by, target: s.target, copy: s.copy}
	}
	return out
}

func centered(lines []line, width int) []line {
	out := make([]line, len(lines))
	for i, l := range lines {
		out[i] = prefix([]line{l}, strings.Repeat(" ", max(0, (width-l.width())/2)), "")[0]
	}
	return out
}

func joinBlocks(blocks ...[]line) []line {
	var out []line
	for _, b := range blocks {
		if len(b) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, line{})
		}
		out = append(out, b...)
	}
	return out
}

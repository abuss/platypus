package preview

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"platypus/internal/editor"
)

const findMargin = 3

type found struct {
	plain    []string
	query    string
	matches  []point
	searched bool
}

// plainLines is the rendered text without colours, lowered for case-insensitive finding.
func (p *Pane) plainLines() []string {
	if p.found.plain == nil {
		p.found.plain = make([]string, len(p.lines))
		for row, line := range p.lines {
			p.found.plain[row] = strings.ToLower(readable(ansi.Strip(line)))
		}
	}
	return p.found.plain
}

// matchesOf finds query in the rendered text, ignoring case, once per rendering.
func (p *Pane) matchesOf(query string) []point {
	if query == "" {
		return nil
	}
	if p.found.searched && p.found.query == query {
		return p.found.matches
	}
	needle := strings.ToLower(query)
	var matches []point
	for row, text := range p.plainLines() {
		for offset := 0; ; {
			at := strings.Index(text[offset:], needle)
			if at < 0 {
				break
			}
			at += offset
			matches = append(matches, point{row, utf8.RuneCountInString(text[:at])})
			offset = at + len(needle)
		}
	}
	p.found = found{p.found.plain, query, matches, true}
	return matches
}

// MatchPosition says which match is selected, counting from 1 (0 when none is), and how many there are.
func (p *Pane) MatchPosition(query string) (current, total int) {
	matches := p.matchesOf(query)
	start, end := p.selected.ordered()
	if i := slices.Index(matches, start); i >= 0 && end == past(start, query) {
		return i + 1, len(matches)
	}
	return 0, len(matches)
}

func past(start point, query string) point {
	return point{start.row, start.col + utf8.RuneCountInString(query)}
}

// Find selects the next match after the selection, or the one before it, and scrolls it into view.
func (p *Pane) Find(query string, back bool, e *editor.Model, width, height int) bool {
	p.render(e, width)
	matches := p.matchesOf(query)
	if len(matches) == 0 {
		return false
	}
	match := neighbour(matches, p.findFrom(), back)
	p.selected = selection{from: match, to: past(match, query)}
	if match.row < p.top || match.row >= p.top+height {
		p.top = match.row - findMargin
	}
	p.scroll(0, height)
	return true
}

func (p *Pane) findFrom() point {
	if p.selected.empty() {
		return point{p.top, -1}
	}
	start, _ := p.selected.ordered()
	return start
}

func neighbour(matches []point, from point, back bool) point {
	if back {
		for i := len(matches) - 1; i >= 0; i-- {
			if matches[i].before(from) {
				return matches[i]
			}
		}
		return matches[len(matches)-1]
	}
	for _, match := range matches {
		if from.before(match) {
			return match
		}
	}
	return matches[0]
}

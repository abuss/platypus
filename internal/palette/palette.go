package palette

import (
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"

	"platypus/internal/icons"
	"platypus/internal/theme"
)

type Entry struct {
	Label   string
	Hint    string
	Path    string
	Action  string
	Buffer  string
	Line    int
	Col     int
	Setting string
	Value   any
	Toggle  bool
	Checked bool
}

type Sources struct {
	Files    []string
	Recent   []string
	Commands []Entry
	Buffers  []string
	Symbols  []Entry
	// SearchScope names the folder a text search looks in.
	SearchScope string
}

const (
	recentHint             = "recent"
	hintSpacing            = "   "
	SearchPrefix           = "%"
	workspaceSymbolsPrefix = "@"
	searchHint             = "Search text in "
	searching              = "Searching"
	noMatches              = "No matches"
)

type Model struct {
	sources    Sources
	input      textinput.Model
	matches    []Entry
	cursor     int
	x, y, w, h int
	rowsTop    int
	found      []Entry
	foundFor   string
}

func New(sources Sources, prefix string) *Model {
	input := textinput.New()
	input.Prompt = ""
	input.SetValue(prefix)
	input.CursorEnd()
	input.Focus()
	p := &Model{sources: sources, input: input}
	p.filter()
	return p
}

func (p *Model) SetBounds(x, y, w, h int) { p.x, p.y, p.w, p.h = x, y, w, h }

type mode struct {
	prefix      string
	description string
	entries     func(s Sources) []Entry
}

const lineModePrefix = ":"

var modes = []mode{
	{">", "commands", func(s Sources) []Entry { return s.Commands }},
	{"#", "open tabs", func(s Sources) []Entry { return labeled(s.Buffers, func(e *Entry, b string) { e.Buffer = b }) }},
	{workspaceSymbolsPrefix, "symbols", func(s Sources) []Entry { return s.Symbols }},
	{"", "files", files},
}

func files(s Sources) []Entry {
	recent := labeled(s.Recent, func(e *Entry, f string) { e.Path, e.Hint = f, recentHint })
	rest := labeled(slices.DeleteFunc(slices.Clone(s.Files), func(f string) bool { return slices.Contains(s.Recent, f) }), func(e *Entry, f string) { e.Path = f })
	return append(recent, rest...)
}

func hints() string {
	parts := []string{lineModePrefix + " go to line"}
	for _, m := range modes {
		if m.prefix != "" {
			parts = append(parts, m.prefix+" "+m.description)
		}
	}
	return strings.Join(append(parts, SearchPrefix+" search"), hintSpacing)
}

func (p *Model) SetSymbols(symbols []Entry) {
	p.sources.Symbols = symbols
	p.filter()
}

// SymbolsQuery is the text typed after "@", when the palette is in symbols mode.
func (p *Model) SymbolsQuery() (string, bool) {
	query, ok := strings.CutPrefix(p.input.Value(), workspaceSymbolsPrefix)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(query), true
}

// SetWorkspaceSymbols adds the server's answer to the "@" list, unless the
// text has changed since the search started.
func (p *Model) SetWorkspaceSymbols(query string, entries []Entry) {
	current, ok := p.SymbolsQuery()
	if !ok || current != query {
		return
	}
	p.SetSymbols(entries)
}

func labeled(items []string, set func(*Entry, string)) []Entry {
	entries := make([]Entry, len(items))
	for i, item := range items {
		entries[i].Label = item
		set(&entries[i], item)
	}
	return entries
}

func (p *Model) filter() {
	p.cursor = 0
	text := p.input.Value()
	if line, isLine := strings.CutPrefix(text, lineModePrefix); isLine {
		p.matches = goToLine(line)
		return
	}
	if query, ok := p.SearchQuery(); ok {
		p.matches = nil
		if query == p.foundFor {
			p.matches = p.found
		}
		return
	}
	for _, m := range modes {
		if query, ok := strings.CutPrefix(text, m.prefix); ok {
			p.matches = fuzzyMatch(m.entries(p.sources), strings.TrimSpace(query))
			return
		}
	}
}

// SearchQuery is the text to search files for, when the palette is in search mode.
func (p *Model) SearchQuery() (string, bool) {
	query, ok := strings.CutPrefix(p.input.Value(), SearchPrefix)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(query), true
}

// SetFound shows a search's results, unless the text has changed since it started.
func (p *Model) SetFound(query string, entries []Entry) {
	if current, ok := p.SearchQuery(); !ok || current != query {
		return
	}
	p.found, p.foundFor = entries, query
	p.filter()
}

func (p *Model) emptyMessage() string {
	query, ok := p.SearchQuery()
	switch {
	case ok && query == "":
		return searchHint + p.sources.SearchScope
	case ok && query != p.foundFor:
		return searching
	}
	return noMatches
}

func goToLine(text string) []Entry {
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || n < 1 {
		return nil
	}
	return []Entry{{Label: "Go to line " + strconv.Itoa(n), Line: n}}
}

type labels []Entry

func (l labels) String(i int) string { return l[i].Label }
func (l labels) Len() int            { return len(l) }

func fuzzyMatch(entries []Entry, query string) []Entry {
	if query == "" {
		return entries
	}
	found := fuzzy.FindFrom(query, labels(entries))
	matches := make([]Entry, len(found))
	for i, f := range found {
		matches[i] = entries[f.Index]
	}
	return matches
}

func (p *Model) Update(msg tea.Msg) (Entry, bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return p.key(msg)
	case tea.MouseMsg:
		return p.mouse(msg)
	}
	return Entry{}, false
}

func (p *Model) key(msg tea.KeyMsg) (Entry, bool) {
	switch msg.Type {
	case tea.KeyEsc:
		return Entry{}, true
	case tea.KeyEnter:
		return p.chosen()
	case tea.KeyUp:
		p.cursor = max(0, p.cursor-1)
	case tea.KeyDown:
		p.cursor = min(len(p.matches)-1, p.cursor+1)
	default:
		p.input, _ = p.input.Update(msg)
		p.filter()
	}
	return Entry{}, false
}

func (p *Model) chosen() (Entry, bool) {
	if p.cursor < 0 || p.cursor >= len(p.matches) {
		return Entry{}, false
	}
	return p.matches[p.cursor], true
}

func (p *Model) mouse(msg tea.MouseMsg) (Entry, bool) {
	row := msg.Y - p.rowsTop
	inside := msg.X >= p.x && msg.X < p.x+p.w && msg.Y >= p.y && msg.Y < p.y+p.h
	isPress := msg.Action == tea.MouseActionPress
	switch {
	case !inside:
		return Entry{}, isPress
	case row < 0 || row >= p.visibleCount():
		return Entry{}, false
	case isPress:
		p.cursor = p.firstVisible() + row
		return p.chosen()
	default:
		p.cursor = p.firstVisible() + row
		return Entry{}, false
	}
}

const checkWidth = 2

func (p *Model) checkColumn(entry Entry) string {
	if !slices.ContainsFunc(p.matches, func(e Entry) bool { return e.Toggle }) {
		return ""
	}
	mark := ""
	switch {
	case entry.Toggle && entry.Checked:
		mark = icons.UI().Check
	case entry.Toggle:
		mark = icons.UI().Unchecked
	}
	return mark + strings.Repeat(" ", checkWidth-lipgloss.Width(mark))
}

func (p *Model) listHeight() int { return max(1, p.h-4-p.hintRows()) }

func (p *Model) hintRows() int {
	if p.input.Value() == "" {
		return 1
	}
	return 0
}

func (p *Model) firstVisible() int { return max(0, p.cursor-p.listHeight()+1) }

func (p *Model) visibleCount() int { return min(p.listHeight(), len(p.matches)-p.firstVisible()) }

func (p *Model) View() string {
	width := max(10, p.w-2)
	rows := []string{theme.Prompt.Width(width).Render(" " + p.input.View())}
	if p.input.Value() == "" {
		rows = append(rows, theme.Gutter.Render(" "+ansi.Truncate(hints(), width-2, "…")))
	}
	p.rowsTop = p.y + 1 + len(rows)
	start := p.firstVisible()
	for i := start; i < start+p.visibleCount(); i++ {
		rows = append(rows, p.row(i, width))
	}
	if len(p.matches) == 0 {
		rows = append(rows, theme.Gutter.Render(" "+p.emptyMessage()))
	}
	frame := theme.Modal().Width(width)
	return frame.Render(strings.Join(rows, "\n"))
}

func (p *Model) row(i, width int) string {
	style := lipgloss.NewStyle().Foreground(theme.Fg)
	if i == p.cursor {
		style = style.Background(theme.SelBg)
	}
	entry := p.matches[i]
	muted := style.Foreground(theme.Muted)
	check := muted.Render(p.checkColumn(entry))
	hint := muted.Render(entry.Hint + " ")
	label := ansi.Truncate(" "+entry.Label, width-lipgloss.Width(hint)-lipgloss.Width(check)-1, "…")
	gap := strings.Repeat(" ", max(1, width-lipgloss.Width(check)-lipgloss.Width(label)-lipgloss.Width(hint)))
	return style.Render(" ") + check + style.Render(strings.TrimPrefix(label, " ")+gap) + hint
}

package completion

import (
	"cmp"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"

	"platypus/internal/icons"
	"platypus/internal/lsp"
	"platypus/internal/theme"
)

const (
	maxRows      = 10
	maxLabel     = 40
	maxDetail    = 30
	columnGap    = "  "
	iconGap      = " "
	labelOverrun = "…"
)

type Outcome int

const (
	Ignored Outcome = iota
	Moved
	Accepted
	Dismissed
	ToggleDetails
)

type entry struct {
	lsp.CompletionItem
	matched []int
}

type Model struct {
	all    []lsp.CompletionItem
	shown  []entry
	cursor int
	top    int
}

func New(items []lsp.CompletionItem, prefix string) *Model {
	m := &Model{all: items}
	if !m.Filter(prefix) {
		return nil
	}
	return m
}

// Filter keeps the items that hold the typed letters in order: an exact label
// first, then labels starting with them, then the rest by how well they match.
func (m *Model) Filter(prefix string) bool {
	var exact, starts, loose []entry
	for _, match := range fuzzy.FindFrom(prefix, labelsOf(m.all)) {
		e := entry{m.all[match.Index], match.MatchedIndexes}
		switch label := strings.ToLower(e.Label); {
		case label == strings.ToLower(prefix):
			exact = append(exact, e)
		case strings.HasPrefix(label, strings.ToLower(prefix)):
			starts = append(starts, e)
		default:
			loose = append(loose, e)
		}
	}
	slices.SortStableFunc(starts, func(x, y entry) int { return cmp.Compare(m.indexOf(x), m.indexOf(y)) })
	m.shown, m.cursor, m.top = slices.Concat(exact, starts, loose), 0, 0
	if prefix == "" {
		m.shown = make([]entry, len(m.all))
		for i, item := range m.all {
			m.shown[i] = entry{CompletionItem: item}
		}
	}
	return len(m.shown) > 0
}

type labelsOf []lsp.CompletionItem

func (l labelsOf) String(i int) string { return l[i].Label }
func (l labelsOf) Len() int            { return len(l) }

func (m *Model) indexOf(e entry) int {
	return slices.IndexFunc(m.all, func(item lsp.CompletionItem) bool { return item.Label == e.Label && item.Kind == e.Kind })
}

func (m *Model) Chosen() lsp.CompletionItem { return m.shown[m.cursor].CompletionItem }

func (m *Model) Describe(described lsp.CompletionItem) {
	same := func(item lsp.CompletionItem) bool {
		return item.Label == described.Label && item.Kind == described.Kind
	}
	for i := range m.all {
		if same(m.all[i]) {
			m.all[i] = described
		}
	}
	for i := range m.shown {
		if same(m.shown[i].CompletionItem) {
			m.shown[i].CompletionItem = described
		}
	}
}

func (m *Model) Key(msg tea.KeyMsg) Outcome {
	switch msg.String() {
	case "up":
		m.move(-1)
		return Moved
	case "down":
		m.move(1)
		return Moved
	case "tab", "enter":
		return Accepted
	case "shift+tab":
		m.move(-1)
		return Moved
	case "esc":
		return Dismissed
	case "ctrl+@":
		return ToggleDetails
	}
	return Ignored
}

func (m *Model) move(step int) {
	m.cursor = (m.cursor + step + len(m.shown)) % len(m.shown)
	m.top = min(m.top, m.cursor)
	m.top = max(m.top, m.cursor-maxRows+1)
}

// LabelInset is how far right of the list's left edge its labels start: the
// border, the padding, the kind icon and the gap after it.
const LabelInset = 4

func (m *Model) View() string { return m.list() }

const (
	minDocsWidth = 24
	docsFrame    = 4
)

// Docs boxes text, wrapped to fit width; nothing when there is nothing to say
// or too little room to read it.
func Docs(text string, width int) string {
	if text == "" || width < minDocsWidth {
		return ""
	}
	return box().Width(min(lipgloss.Width(text)+docsFrame, width) - 2).Render(text)
}

// RowSaysItAll is true when an item's row already shows everything its docs would.
func RowSaysItAll(item lsp.CompletionItem) bool {
	return item.Documentation == "" && !strings.Contains(item.Detail, "\n") && lipgloss.Width(item.Detail) <= maxDetail
}

func box() lipgloss.Style { return theme.Modal().Padding(0, 1) }

func (m *Model) list() string {
	visible := m.shown[m.top:min(len(m.shown), m.top+maxRows)]
	labelWidth, detailWidth := 0, 0
	for _, e := range visible {
		labelWidth = max(labelWidth, min(maxLabel, lipgloss.Width(e.Label)))
		detailWidth = max(detailWidth, min(maxDetail, lipgloss.Width(detailOf(e.CompletionItem))))
	}
	thumb := scrollThumb(len(m.shown), m.top)
	rows := make([]string, len(visible))
	for i, e := range visible {
		row := lipgloss.NewStyle()
		if m.top+i == m.cursor {
			row = row.Background(theme.SelBg)
		}
		icon := kindIcon(e.Kind)
		cells := []string{
			row.Foreground(icon.Color).Render(icon.Glyph) + row.Render(iconGap),
			row.Width(labelWidth).Render(highlight(ansi.Truncate(e.Label, maxLabel, labelOverrun), e.matched, row)),
			row.Render(columnGap),
			row.Foreground(theme.Muted).Width(detailWidth).Render(ansi.Truncate(detailOf(e.CompletionItem), maxDetail, labelOverrun)),
		}
		if thumb != nil {
			cells = append(cells, " "+thumb(i))
		}
		rows[i] = strings.Join(cells, "")
	}
	return box().Render(strings.Join(rows, "\n"))
}

// scrollThumb marks the rows of a long list's scrollbar; nil when it all fits.
func scrollThumb(total, top int) func(row int) string {
	if total <= maxRows {
		return nil
	}
	size := max(1, maxRows*maxRows/total)
	start := min(maxRows-size, top*maxRows/total)
	return func(row int) string {
		if row >= start && row < start+size {
			return lipgloss.NewStyle().Foreground(theme.Muted).Render(icons.UI().Grip)
		}
		return " "
	}
}

func detailOf(item lsp.CompletionItem) string {
	if detail, _, _ := strings.Cut(item.Detail, "\n"); detail != "" {
		return detail
	}
	return item.Kind
}

func kindIcon(kind string) icons.Icon {
	if icon, known := icons.UI().Kinds[kind]; known {
		return icons.Icon{Glyph: icon.Glyph, Color: lipgloss.Color(icon.Color)}
	}
	return icons.Icon{Glyph: icons.UI().Symbol, Color: theme.Muted}
}

func highlight(label string, matched []int, row lipgloss.Style) string {
	hit := row.Foreground(theme.Accent).Bold(true)
	var out strings.Builder
	for i, r := range []rune(label) {
		if slices.Contains(matched, i) {
			out.WriteString(hit.Render(string(r)))
		} else {
			out.WriteString(row.Render(string(r)))
		}
	}
	return out.String()
}

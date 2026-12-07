package markdown

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	east "github.com/yuin/goldmark/extension/ast"

	"platypus/internal/theme"
)

const cellPadding = 1

type cell struct {
	lines []line
	align east.Alignment
}

func (d *document) table(n *east.Table, width int) []line {
	var contents [][][]atom
	var natural []int
	for row := n.FirstChild(); row != nil; row = row.NextSibling() {
		_, header := row.(*east.TableHeader)
		var cells [][]atom
		for c := row.FirstChild(); c != nil; c = c.NextSibling() {
			atoms := d.inline(c, style{bold: header})
			if len(cells) >= len(natural) {
				natural = append(natural, 0)
			}
			natural[len(cells)] = max(natural[len(cells)], unwrappedWidth(atoms))
			cells = append(cells, atoms)
		}
		contents = append(contents, cells)
	}
	widths := fitColumns(natural, width)
	rows := make([][]cell, len(contents))
	for r, cells := range contents {
		for column, atoms := range cells {
			align := east.AlignLeft
			if column < len(n.Alignments) {
				align = n.Alignments[column]
			}
			rows[r] = append(rows[r], cell{lines: wrap(atoms, widths[column]), align: align})
		}
	}
	return grid(rows, widths, func(row int) bool { return row == 0 })
}

func unwrappedWidth(atoms []atom) int {
	width := 0
	for _, a := range atoms {
		width += a.width()
	}
	return width
}

// fitColumns keeps each column at its natural width when the table fits,
// and otherwise shares the room out, so narrow columns stay whole and wide ones wrap.
func fitColumns(natural []int, width int) []int {
	room := width - (len(natural) + 1) - 2*cellPadding*len(natural)
	widths := make([]int, len(natural))
	left, open := room, len(natural)
	for open > 0 {
		share, settled := max(1, left/open), false
		for i, w := range natural {
			if widths[i] == 0 && max(1, w) <= share {
				widths[i], left, open, settled = max(1, w), left-max(1, w), open-1, true
			}
		}
		if !settled {
			for i := range widths {
				if widths[i] == 0 {
					widths[i] = share
				}
			}
			break
		}
	}
	return widths
}

func grid(rows [][]cell, widths []int, ruleAfter func(row int) bool) []line {
	border := lipgloss.NewStyle().Foreground(theme.Border)
	edge := func(left, middle, right string) line {
		parts := make([]string, len(widths))
		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2*cellPadding)
		}
		return line{text: border.Render(left + strings.Join(parts, middle) + right)}
	}
	bar, pad := border.Render("│"), strings.Repeat(" ", cellPadding)
	out := []line{edge("╭", "┬", "╮")}
	for r, row := range rows {
		height := 0
		for _, c := range row {
			height = max(height, len(c.lines))
		}
		for y := range height {
			var l line
			text := bar
			for i, w := range widths {
				var part line
				if i < len(row) && y < len(row[i].lines) {
					part = row[i].lines[y]
				}
				align := east.AlignLeft
				if i < len(row) {
					align = row[i].align
				}
				left, right := alignGap(align, w-part.width())
				x := lipgloss.Width(text) + cellPadding + left
				l.spots = append(l.spots, moved(part.spots, x)...)
				text += pad + strings.Repeat(" ", left) + part.text + strings.Repeat(" ", right) + pad + bar
			}
			l.text = text
			out = append(out, l)
		}
		if r < len(rows)-1 && ruleAfter(r) {
			out = append(out, edge("├", "┼", "┤"))
		}
	}
	return append(out, edge("╰", "┴", "╯"))
}

func alignGap(align east.Alignment, gap int) (left, right int) {
	gap = max(0, gap)
	switch align {
	case east.AlignRight:
		return gap, 0
	case east.AlignCenter:
		return gap / 2, gap - gap/2
	}
	return 0, gap
}

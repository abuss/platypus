package buffer

import (
	"strings"
	"unicode"
)

func (b *Buffer) ToggleComment(prefix string) {
	rows := b.codeRows()
	if b.ReadOnly || len(rows) == 0 {
		return
	}
	indent := len(b.Lines[rows[0]])
	commented := true
	for _, row := range rows {
		indent = min(indent, b.indentOf(row))
		commented = commented && strings.HasPrefix(string(b.Lines[row][b.indentOf(row):]), prefix)
	}
	ops := make([]op, 0, len(rows))
	for _, row := range rows {
		if commented {
			ops = append(ops, b.uncomment(row, prefix))
		} else {
			ops = append(ops, b.comment(Pos{row, indent}, prefix+" "))
		}
	}
	b.recordGroup(ops...)
}

func (b *Buffer) codeRows() []int {
	first, last := b.Cursor.Row, b.Cursor.Row
	if a, z, ok := b.Selection(); ok {
		first, last = a.Row, z.Row
		if z.Col == 0 && z.Row > a.Row {
			last--
		}
	}
	var rows []int
	for row := first; row <= last; row++ {
		if strings.TrimSpace(string(b.Lines[row])) != "" {
			rows = append(rows, row)
		}
	}
	return rows
}

func (b *Buffer) indentOf(row int) int {
	n := 0
	for n < len(b.Lines[row]) && unicode.IsSpace(b.Lines[row][n]) {
		n++
	}
	return n
}

func (b *Buffer) comment(at Pos, mark string) op {
	b.insertAt(at, mark)
	b.shiftOnRow(at, len([]rune(mark)))
	return op{true, at, mark}
}

func (b *Buffer) uncomment(row int, prefix string) op {
	at := Pos{row, b.indentOf(row)}
	end := Pos{row, at.Col + len([]rune(prefix))}
	if end.Col < len(b.Lines[row]) && b.Lines[row][end.Col] == ' ' {
		end.Col++
	}
	removed := op{false, at, b.Text(at, end)}
	b.removeRange(at, end)
	b.shiftOnRow(at, at.Col-end.Col)
	return removed
}

func (b *Buffer) shiftOnRow(at Pos, by int) {
	for _, p := range []*Pos{&b.Cursor, &b.Anchor} {
		if p.Row == at.Row && p.Col >= at.Col {
			p.Col = max(at.Col, p.Col+by)
		}
	}
}

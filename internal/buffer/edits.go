package buffer

import (
	"slices"
	"strings"
)

type Edit struct {
	From, To Pos
	Text     string
}

func (b *Buffer) ApplyEdits(edits []Edit) {
	if b.ReadOnly || len(edits) == 0 {
		return
	}
	edits = slices.Clone(edits)
	slices.SortFunc(edits, func(x, y Edit) int { return comparePos(y.From, x.From) })
	var ops []op
	for _, e := range edits {
		from, to, text := b.Clamp(e.From), b.Clamp(e.To), strings.ReplaceAll(e.Text, "\r\n", "\n")
		if from.Less(to) {
			ops = append(ops, op{false, from, b.Text(from, to)})
			b.removeRange(from, to)
		}
		if text != "" {
			ops = append(ops, op{true, from, text})
			b.insertAt(from, text)
		}
		end := b.EndOf(from, text)
		b.Cursor, b.Anchor = afterEdit(b.Cursor, from, to, end), afterEdit(b.Anchor, from, to, end)
	}
	if len(ops) > 0 {
		if b.changing {
			b.changeOps = append(b.changeOps, ops...)
		} else {
			b.recordGroup(ops...)
		}
	}
}

func comparePos(a, z Pos) int {
	switch {
	case a.Less(z):
		return -1
	case z.Less(a):
		return 1
	}
	return 0
}

func afterEdit(p, from, to, end Pos) Pos {
	switch {
	case !from.Less(p):
		return p
	case p.Less(to):
		return from
	case p.Row == to.Row:
		return Pos{end.Row, end.Col + p.Col - to.Col}
	}
	return Pos{p.Row + end.Row - to.Row, p.Col}
}

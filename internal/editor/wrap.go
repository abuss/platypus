package editor

import (
	"fmt"

	"platypus/internal/buffer"
)

type visualRow struct {
	row, start, end int
	continued       bool
}

type vpos struct{ row, seg int }

func (a vpos) before(b vpos) bool { return a.row < b.row || a.row == b.row && a.seg < b.seg }

// wrappedLine remembers the last line wrapped, since scrolling asks for it once per screen row.
type wrappedLine struct {
	buf                          *buffer.Buffer
	row, version, width, tabSize int
	segs                         []visualRow
}

func (m *Model) segments(row int) []visualRow {
	if !m.settings.WordWrap {
		return []visualRow{m.window(row)}
	}
	key := wrappedLine{m.Buf, row, m.Buf.Version, m.textWidth(), m.settings.TabWidth, nil}
	if cached := m.wrapped; cached.segs != nil && cached.buf == key.buf && cached.row == row && cached.version == key.version && cached.width == key.width && cached.tabSize == key.tabSize {
		return cached.segs
	}
	key.segs = m.wrap(row, key.width)
	m.wrapped = key
	return key.segs
}

func (m *Model) wrap(row, width int) []visualRow {
	line := m.Buf.Lines[row]
	var segs []visualRow
	start, x := 0, 0
	for col, r := range line {
		w := m.cellWidth(r, x)
		if x+w > width && col > start {
			end := breakPoint(line, start, col)
			segs = append(segs, visualRow{row, start, end, len(segs) > 0})
			start, x = end, m.widthBetween(line, end, col)
			w = m.cellWidth(r, x)
		}
		x += w
	}
	return append(segs, visualRow{row, start, len(line), len(segs) > 0})
}

func (m *Model) window(row int) visualRow {
	line, right := m.Buf.Lines[row], m.left+m.textWidth()
	start, x := 0, 0
	for start < len(line) && x < m.left {
		x += m.cellWidth(line[start], x)
		start++
	}
	end := start
	for end < len(line) && x+m.cellWidth(line[end], x) <= right {
		x += m.cellWidth(line[end], x)
		end++
	}
	return visualRow{row: row, start: start, end: end}
}

func breakPoint(line []rune, start, overflow int) int {
	for i := overflow - 1; i > start; i-- {
		if line[i] == ' ' || line[i] == '\t' {
			return i + 1
		}
	}
	return overflow
}

func (m *Model) segmentAt(v vpos) visualRow { return m.segments(v.row)[v.seg] }

func (m *Model) next(v vpos) (vpos, bool) {
	switch {
	case v.seg+1 < len(m.segments(v.row)):
		return vpos{v.row, v.seg + 1}, true
	case v.row+1 < len(m.Buf.Lines):
		return vpos{v.row + 1, 0}, true
	default:
		return v, false
	}
}

func (m *Model) prev(v vpos) (vpos, bool) {
	switch {
	case v.seg > 0:
		return vpos{v.row, v.seg - 1}, true
	case v.row > 0:
		return vpos{v.row - 1, len(m.segments(v.row-1)) - 1}, true
	default:
		return v, false
	}
}

func (m *Model) step(v vpos, n int) (vpos, int) {
	move, direction := m.next, 1
	if n < 0 {
		move, direction = m.prev, -1
	}
	moved := 0
	for moved != n {
		nv, ok := move(v)
		if !ok {
			break
		}
		v, moved = nv, moved+direction
	}
	return v, moved
}

func (m *Model) distance(from, to vpos, limit int) int {
	for d := 0; d <= limit; d++ {
		if from == to {
			return d
		}
		from, _ = m.next(from)
	}
	return limit + 1
}

func (m *Model) visualOf(p buffer.Pos) vpos {
	segs := m.segments(p.Row)
	i := len(segs) - 1
	for i > 0 && segs[i].start > p.Col {
		i--
	}
	return vpos{p.Row, i}
}

func (m *Model) visibleRows() []visualRow {
	rows := []visualRow{m.segmentAt(m.top)}
	for v, ok := m.next(m.top); ok && len(rows) < m.h; v, ok = m.next(v) {
		rows = append(rows, m.segmentAt(v))
	}
	return rows
}

func (m *Model) follow() {
	m.followSideways()
	cursor := m.visualOf(m.Buf.Cursor)
	if cursor.before(m.top) {
		m.top = cursor
		return
	}
	if m.distance(m.top, cursor, m.h) >= m.h {
		m.top, _ = m.step(cursor, -(m.h - 1))
	}
}

func (m *Model) Scroll(d int) { m.top, _ = m.step(m.top, d) }

func (m *Model) followSideways() {
	if m.settings.WordWrap {
		return
	}
	c := m.Buf.Cursor
	x := m.widthBetween(m.Buf.Lines[c.Row], 0, c.Col)
	switch {
	case x < m.left:
		m.left = x
	case x >= m.left+m.textWidth():
		m.left = x - m.textWidth() + 1
	}
}

func (m *Model) ScrollSideways(d int) {
	if m.settings.WordWrap {
		return
	}
	widest := 0
	for _, line := range m.Buf.Lines {
		widest = max(widest, m.widthBetween(line, 0, len(line)))
	}
	m.left = max(0, min(m.left+d, widest-m.textWidth()+1))
}

func (m *Model) offsetIn(seg visualRow, col int) int {
	line := m.Buf.Lines[seg.row]
	if col < seg.start {
		return -m.widthBetween(line, col, seg.start)
	}
	return m.widthBetween(line, seg.start, col)
}

func (m *Model) widthBetween(line []rune, start, end int) int {
	x := 0
	for _, r := range line[start:end] {
		x += m.cellWidth(r, x)
	}
	return x
}

func (m *Model) colAt(seg visualRow, x int) int {
	line := m.Buf.Lines[seg.row]
	col, dx := seg.start, 0
	for col < seg.end && dx+m.cellWidth(line[col], dx) <= x {
		dx += m.cellWidth(line[col], dx)
		col++
	}
	if col == seg.end && seg.end < len(line) {
		col--
	}
	return col
}

func (m *Model) pointAt(x, y int) (seg visualRow, col int, reached bool) {
	v, moved := m.step(m.top, y)
	seg = m.segmentAt(v)
	return seg, m.colAt(seg, x-m.GutterWidth()), moved == y
}

func (m *Model) posAtPoint(x, y int) buffer.Pos {
	seg, col, _ := m.pointAt(x, y)
	return buffer.Pos{Row: seg.row, Col: col}
}

func (m *Model) TextPosAt(x, y int) (buffer.Pos, bool) {
	seg, col, reached := m.pointAt(x, y)
	offset := x - m.GutterWidth()
	onText := reached && offset >= 0 && offset < m.widthBetween(m.Buf.Lines[seg.row], seg.start, seg.end)
	return buffer.Pos{Row: seg.row, Col: col}, onText
}

func (m *Model) CursorScreen() (x, y int) {
	c := m.Buf.Cursor
	cursor := m.visualOf(c)
	seg := m.segmentAt(cursor)
	return m.GutterWidth() + m.offsetIn(seg, c.Col), m.distance(m.top, cursor, m.h)
}

func (m *Model) HiddenAbove() bool { return m.top != (vpos{}) }

// DocPosition names the scroll window: Top, Bot, or a scrolled percentage.
// Empty when the whole document fits, so nothing needs indicating.
func (m *Model) DocPosition() string {
	if !m.HiddenAbove() && !m.HiddenBelow() {
		return ""
	}
	if !m.HiddenAbove() {
		return "Top"
	}
	if !m.HiddenBelow() {
		return "Bot"
	}
	last := max(1, len(m.Buf.Lines)-m.h) // ponytail: logical rows; wrapped docs skew the percent slightly
	return fmt.Sprintf("%d%%", min(99, max(1, m.top.row*100/last)))
}

func (m *Model) HiddenBelow() bool {
	v, shown := m.top, 1
	for next, ok := m.next(v); ok; next, ok = m.next(v) {
		if shown == m.h {
			return true
		}
		v, shown = next, shown+1
	}
	return false
}

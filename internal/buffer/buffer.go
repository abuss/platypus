package buffer

import (
	"strings"
	"unicode"
)

type Pos struct{ Row, Col int }

func (a Pos) Less(b Pos) bool { return a.Row < b.Row || a.Row == b.Row && a.Col < b.Col }

type op struct {
	insert bool
	at     Pos
	text   string
}

type Buffer struct {
	Lines    [][]rune
	Cursor   Pos
	Anchor   Pos
	HasSel   bool
	Version  int
	Dirty    bool
	ReadOnly bool

	undo, redo [][]op
	changing   bool
	changeOps  []op
	counted    matchCount
	placed     matchPlace
}

type matchPlace struct {
	version, current int
	query            string
	at               Pos
}

type matchCount struct {
	version int
	query   string
	n       int
}

func New(s string) *Buffer {
	b := &Buffer{}
	for _, l := range strings.Split(s, "\n") {
		b.Lines = append(b.Lines, []rune(l))
	}
	return b
}

func (b *Buffer) String() string { return b.Text(Pos{}, b.End()) }

func (b *Buffer) End() Pos { return Pos{len(b.Lines) - 1, len(b.Lines[len(b.Lines)-1])} }

func (b *Buffer) Clamp(p Pos) Pos {
	p.Row = max(0, min(p.Row, len(b.Lines)-1))
	p.Col = max(0, min(p.Col, len(b.Lines[p.Row])))
	return p
}

func (b *Buffer) Text(a, z Pos) string {
	if a.Row == z.Row {
		return string(b.Lines[a.Row][a.Col:z.Col])
	}
	parts := []string{string(b.Lines[a.Row][a.Col:])}
	for r := a.Row + 1; r < z.Row; r++ {
		parts = append(parts, string(b.Lines[r]))
	}
	return strings.Join(append(parts, string(b.Lines[z.Row][:z.Col])), "\n")
}

func (b *Buffer) Selection() (a, z Pos, ok bool) {
	if !b.HasSel || b.Anchor == b.Cursor {
		return Pos{}, Pos{}, false
	}
	a, z = b.Anchor, b.Cursor
	if z.Less(a) {
		a, z = z, a
	}
	return a, z, true
}

func (b *Buffer) SelectedText() string {
	if a, z, ok := b.Selection(); ok {
		return b.Text(a, z)
	}
	return ""
}

func (b *Buffer) MoveTo(p Pos, extend bool) {
	if extend && !b.HasSel {
		b.Anchor, b.HasSel = b.Cursor, true
	} else if !extend {
		b.HasSel = false
	}
	b.Cursor = b.Clamp(p)
}

func (b *Buffer) Select(a, z Pos) {
	b.Anchor, b.Cursor, b.HasSel = b.Clamp(a), b.Clamp(z), true
}

func (b *Buffer) Prev(p Pos) Pos {
	if p.Col > 0 {
		return Pos{p.Row, p.Col - 1}
	}
	if p.Row > 0 {
		return Pos{p.Row - 1, len(b.Lines[p.Row-1])}
	}
	return p
}

func (b *Buffer) Next(p Pos) Pos {
	if p.Col < len(b.Lines[p.Row]) {
		return Pos{p.Row, p.Col + 1}
	}
	if p.Row < len(b.Lines)-1 {
		return Pos{p.Row + 1, 0}
	}
	return p
}

func (b *Buffer) Insert(s string) {
	if b.ReadOnly {
		return
	}
	b.DeleteSelection()
	s = strings.ReplaceAll(s, "\r\n", "\n")
	end := b.insertAt(b.Cursor, s)
	if b.changing {
		b.changeOps = append(b.changeOps, op{true, b.Cursor, s})
	} else {
		b.record(op{true, b.Cursor, s})
	}
	b.Cursor = end
}

func (b *Buffer) DeleteSelection() bool {
	a, z, ok := b.Selection()
	b.HasSel = false
	if ok {
		b.deleteRange(a, z)
	}
	return ok
}

func (b *Buffer) Backspace() {
	if !b.DeleteSelection() {
		b.deleteRange(b.Prev(b.Cursor), b.Cursor)
	}
}

func (b *Buffer) Delete() {
	if !b.DeleteSelection() {
		b.deleteRange(b.Cursor, b.Next(b.Cursor))
	}
}

func (b *Buffer) deleteRange(a, z Pos) {
	if b.ReadOnly || !a.Less(z) {
		return
	}
	b.record(op{false, a, b.Text(a, z)})
	b.removeRange(a, z)
	b.Cursor = a
}

func (b *Buffer) insertAt(p Pos, s string) Pos {
	parts := strings.Split(s, "\n")
	line := b.Lines[p.Row]
	head := append([]rune{}, line[:p.Col]...)
	tail := append([]rune{}, line[p.Col:]...)
	last := []rune(parts[len(parts)-1])
	end := Pos{p.Row + len(parts) - 1, len(last)}
	if len(parts) == 1 {
		end.Col += p.Col
		b.Lines[p.Row] = append(append(head, last...), tail...)
	} else {
		mid := make([][]rune, 0, len(parts))
		mid = append(mid, append(head, []rune(parts[0])...))
		for _, l := range parts[1 : len(parts)-1] {
			mid = append(mid, []rune(l))
		}
		mid = append(mid, append(last, tail...))
		b.Lines = append(b.Lines[:p.Row], append(mid, b.Lines[p.Row+1:]...)...)
	}
	b.touch()
	return end
}

func (b *Buffer) removeRange(a, z Pos) {
	tail := b.Lines[z.Row][z.Col:]
	b.Lines[a.Row] = append(append([]rune{}, b.Lines[a.Row][:a.Col]...), tail...)
	b.Lines = append(b.Lines[:a.Row+1], b.Lines[z.Row+1:]...)
	b.touch()
}

func (b *Buffer) touch() { b.Version++; b.Dirty = true }

func (b *Buffer) record(o op) {
	b.redo = nil
	if b.extendsLastTyping(o) {
		last := &b.undo[len(b.undo)-1][0]
		last.text += o.text
		return
	}
	b.undo = append(b.undo, []op{o})
}

func (b *Buffer) extendsLastTyping(o op) bool {
	if len(b.undo) == 0 || !o.insert || strings.Contains(o.text, "\n") {
		return false
	}
	last := b.undo[len(b.undo)-1]
	return len(last) == 1 && last[0].insert && !strings.Contains(last[0].text, "\n") && b.endOf(last[0].at, last[0].text) == o.at
}

func (b *Buffer) recordGroup(ops ...op) {
	b.redo = nil
	b.undo = append(b.undo, ops)
}

func (b *Buffer) endOf(p Pos, s string) Pos {
	parts := strings.Split(s, "\n")
	if len(parts) == 1 {
		return Pos{p.Row, p.Col + len([]rune(s))}
	}
	return Pos{p.Row + len(parts) - 1, len([]rune(parts[len(parts)-1]))}
}

func (b *Buffer) apply(o op, invert bool) {
	b.HasSel = false
	if o.insert != invert {
		b.Cursor = b.insertAt(o.at, o.text)
	} else {
		b.removeRange(o.at, b.endOf(o.at, o.text))
		b.Cursor = o.at
	}
}

func (b *Buffer) Undo() bool {
	if b.ReadOnly || len(b.undo) == 0 {
		return false
	}
	group := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	for i := len(group) - 1; i >= 0; i-- {
		b.apply(group[i], true)
	}
	b.redo = append(b.redo, group)
	return true
}

func (b *Buffer) Redo() bool {
	if b.ReadOnly || len(b.redo) == 0 {
		return false
	}
	group := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]
	for _, o := range group {
		b.apply(o, false)
	}
	b.undo = append(b.undo, group)
	return true
}

func lower(r []rune) []rune {
	out := make([]rune, len(r))
	for i, c := range r {
		out[i] = unicode.ToLower(c)
	}
	return out
}

func (b *Buffer) MatchesInLine(row int, q string) []int {
	return b.MatchesTouching(row, q, 0, len(b.Lines[row]))
}

// MatchesTouching lists the matches in a row that overlap the columns from..to.
func (b *Buffer) MatchesTouching(row int, q string, from, to int) []int {
	qr := lower([]rune(q))
	if len(qr) == 0 {
		return nil
	}
	l := b.Lines[row]
	var out []int
	for i := max(0, from-len(qr)+1); i < to && i+len(qr) <= len(l); i++ {
		if matchesAt(l, i, qr) {
			out = append(out, i)
		}
	}
	return out
}

func matchesAt(line []rune, at int, lowered []rune) bool {
	for i, r := range lowered {
		if unicode.ToLower(line[at+i]) != r {
			return false
		}
	}
	return true
}

func (b *Buffer) Find(q string, from Pos, back bool) (Pos, bool) {
	n, step := len(b.Lines), 1
	if back {
		step = -1
	}
	for i := 0; i <= n; i++ {
		row := ((from.Row+i*step)%n + n) % n
		if col, ok := pick(b.MatchesInLine(row, q), from.Col, i == 0, back); ok {
			return Pos{row, col}, true
		}
	}
	return Pos{}, false
}

func pick(matches []int, col int, sameRow, back bool) (int, bool) {
	if back {
		return lastBefore(matches, col, sameRow)
	}
	return firstAfter(matches, col, sameRow)
}

func firstAfter(matches []int, col int, sameRow bool) (int, bool) {
	for _, c := range matches {
		if !sameRow || c > col {
			return c, true
		}
	}
	return 0, false
}

func lastBefore(matches []int, col int, sameRow bool) (int, bool) {
	for i := len(matches) - 1; i >= 0; i-- {
		if !sameRow || matches[i] < col {
			return matches[i], true
		}
	}
	return 0, false
}

func utf16Units(r rune) int {
	if r >= 0x10000 {
		return 2
	}
	return 1
}

func (b *Buffer) UTF16Col(p Pos) int {
	n := 0
	for _, r := range b.Lines[p.Row][:p.Col] {
		n += utf16Units(r)
	}
	return n
}

func (b *Buffer) RuneCol(row, units int) int {
	if row < 0 || row >= len(b.Lines) {
		return 0
	}
	col := 0
	for _, r := range b.Lines[row] {
		if units -= utf16Units(r); units < 0 {
			break
		}
		col++
	}
	return col
}

func isWordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func (b *Buffer) WordBounds(p Pos) (Pos, Pos) {
	line := b.Lines[p.Row]
	if p.Col >= len(line) || !isWordRune(line[p.Col]) {
		return p, Pos{p.Row, min(p.Col+1, len(line))}
	}
	start, end := p.Col, p.Col
	for start > 0 && isWordRune(line[start-1]) {
		start--
	}
	for end < len(line) && isWordRune(line[end]) {
		end++
	}
	return Pos{p.Row, start}, Pos{p.Row, end}
}

func (b *Buffer) LineBounds(row int) (Pos, Pos) {
	return Pos{row, 0}, b.Next(Pos{row, len(b.Lines[row])})
}

// CountMatches is asked on every redraw, so it counts again only after an edit or a new query.
func (b *Buffer) CountMatches(q string) int {
	if b.counted.query == q && b.counted.version == b.Version {
		return b.counted.n
	}
	n := 0
	for row := range b.Lines {
		n += len(b.MatchesInLine(row, q))
	}
	b.counted = matchCount{b.Version, q, n}
	return n
}

// MatchPosition says which match starts at a position, counting from 1 (0 when none does), and how many there are.
func (b *Buffer) MatchPosition(q string, at Pos) (current, total int) {
	total = b.CountMatches(q)
	wanted := matchPlace{b.Version, 0, q, at}
	if b.placed.version == wanted.version && b.placed.query == q && b.placed.at == at {
		return b.placed.current, total
	}
	wanted.current = b.matchNumberAt(q, at)
	b.placed = wanted
	return wanted.current, total
}

func (b *Buffer) matchNumberAt(q string, at Pos) int {
	before := 0
	for row := range at.Row {
		before += len(b.MatchesInLine(row, q))
	}
	for _, col := range b.MatchesInLine(at.Row, q) {
		switch {
		case col == at.Col:
			return before + 1
		case col > at.Col:
			return 0
		}
		before++
	}
	return 0
}

func (b *Buffer) UsesCRLF() bool {
	crlf := 0
	for _, line := range b.Lines[:len(b.Lines)-1] {
		if len(line) > 0 && line[len(line)-1] == '\r' {
			crlf++
		}
	}
	return crlf > 0 && crlf*2 >= len(b.Lines)-1
}

func (b *Buffer) SetCRLF(crlf bool) {
	text := strings.ReplaceAll(b.String(), "\r\n", "\n")
	if crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	b.replaceAll(text)
}

func (b *Buffer) replaceAll(text string) {
	if b.ReadOnly || text == b.String() {
		return
	}
	removed := op{false, Pos{}, b.String()}
	b.removeRange(Pos{}, b.End())
	b.insertAt(Pos{}, text)
	b.recordGroup(removed, op{true, Pos{}, text})
	b.Cursor = b.Clamp(b.Cursor)
	b.HasSel = false
}

func (b *Buffer) WordAt(p Pos) (start, end Pos, ok bool) {
	start, end = b.WordBounds(p)
	line := b.Lines[p.Row]
	return start, end, p.Col < len(line) && isWordRune(line[p.Col])
}

func (b *Buffer) Reload(s string) {
	b.Lines = New(s).Lines
	b.Cursor, b.HasSel = b.Clamp(b.Cursor), false
	b.undo, b.redo = nil, nil
	b.Version++
	b.Dirty = false
}

package buffer

// SelectWordAt returns the word under p, or the rune at p when it is not a word character.
func (b *Buffer) SelectWordAt(p Pos) (Pos, Pos, bool) {
	p = b.Clamp(p)
	if start, end, ok := b.WordAt(p); ok {
		return start, end, true
	}
	return p, b.Next(p), true
}

// SelectLineAt selects the contents of p's line, without the line break.
func (b *Buffer) SelectLineAt(p Pos) (Pos, Pos) {
	row := min(max(p.Row, 0), len(b.Lines)-1)
	return Pos{row, 0}, Pos{row, len(b.Lines[row])}
}

// ExpandSelection grows a selection to whole lines.
func (b *Buffer) ExpandSelection(a, z Pos) (Pos, Pos) {
	if z.Less(a) {
		a, z = z, a
	}
	start, _ := b.SelectLineAt(a)
	_, end := b.SelectLineAt(z)
	return start, end
}

// NextWord moves to the next (or previous) word boundary on p's line.
func (b *Buffer) NextWord(p Pos, back bool) Pos {
	p = b.Clamp(p)
	line := b.Lines[p.Row]
	if back {
		for c := p.Col - 1; c >= 0; c-- {
			if isWordRune(line[c]) {
				start, _ := b.WordBounds(Pos{p.Row, c})
				return start
			}
		}
		return Pos{p.Row, 0}
	}
	for c := p.Col + 1; c < len(line); c++ {
		if isWordRune(line[c]) && (c == 0 || !isWordRune(line[c-1])) {
			return Pos{p.Row, c}
		}
	}
	return b.Next(p)
}

// MatchBracket finds the bracket matching the one at p.
func (b *Buffer) MatchBracket(p Pos) (Pos, bool) {
	p = b.Clamp(p)
	if p.Row >= len(b.Lines) {
		return p, false
	}
	line := b.Lines[p.Row]
	if p.Col >= len(line) {
		return p, false
	}
	pairs := map[rune]rune{'(': ')', '[': ']', '{': '}'}
	ch := line[p.Col]
	depth := 0
	if close, ok := pairs[ch]; ok {
		for row := p.Row; row < len(b.Lines); row++ {
			start := 0
			if row == p.Row {
				start = p.Col
			}
			for c := start; c < len(b.Lines[row]); c++ {
				switch b.Lines[row][c] {
				case ch:
					depth++
				case close:
					depth--
					if depth == 0 {
						return Pos{row, c}, true
					}
				}
			}
		}
		return p, false
	}
	if open, ok := reverseBracket(ch); ok {
		for row := p.Row; row >= 0; row-- {
			end := len(b.Lines[row]) - 1
			if row == p.Row {
				end = p.Col
			}
			for c := end; c >= 0; c-- {
				switch b.Lines[row][c] {
				case ch:
					depth++
				case open:
					depth--
					if depth == 0 {
						return Pos{row, c}, true
					}
				}
			}
		}
	}
	return p, false
}

func reverseBracket(r rune) (rune, bool) {
	switch r {
	case ')':
		return '(', true
	case ']':
		return '[', true
	case '}':
		return '{', true
	}
	return 0, false
}

// JumpToChar finds the next (or previous) occurrence of ch from p.
func (b *Buffer) JumpToChar(p Pos, ch rune, back bool) (Pos, bool) {
	p = b.Clamp(p)
	if back {
		for row := p.Row; row >= 0; row-- {
			end := len(b.Lines[row]) - 1
			if row == p.Row {
				end = p.Col - 1
			}
			for c := end; c >= 0; c-- {
				if b.Lines[row][c] == ch {
					return Pos{row, c}, true
				}
			}
		}
		return p, false
	}
	for row := p.Row; row < len(b.Lines); row++ {
		start := 0
		if row == p.Row {
			start = p.Col + 1
		}
		for c := start; c < len(b.Lines[row]); c++ {
			if b.Lines[row][c] == ch {
				return Pos{row, c}, true
			}
		}
	}
	return p, false
}

// StartChangeSelection deletes the selection as the first half of a change.
func (b *Buffer) StartChangeSelection() bool {
	a, z, ok := b.Selection()
	if !ok || b.ReadOnly {
		return false
	}
	old := b.Text(a, z)
	b.HasSel = false
	b.removeRange(a, z)
	b.Cursor = a
	b.changeOps = []op{{false, a, old}}
	b.changing = true
	return true
}

// EndChangeSelection records the deletion and subsequent typing as one undo step.
func (b *Buffer) EndChangeSelection() {
	if !b.changing {
		return
	}
	if len(b.changeOps) > 0 {
		b.recordGroup(b.changeOps...)
	}
	b.changeOps = nil
	b.changing = false
}

// ChangeSelection replaces the selection, recording one undo step.
func (b *Buffer) ChangeSelection(s string) bool {
	a, z, ok := b.Selection()
	if !ok || b.ReadOnly {
		return false
	}
	old := b.Text(a, z)
	b.HasSel = false
	b.removeRange(a, z)
	b.insertAt(a, s)
	b.recordGroup(op{false, a, old}, op{true, a, s})
	return true
}

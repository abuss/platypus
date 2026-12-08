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
	anchor := p
	if line := b.Lines[p.Row]; p.Col >= len(line) {
		if p.Col > 0 {
			anchor = Pos{p.Row, p.Col - 1}
		}
	} else if _, _, _, ok := bracketKind(line[p.Col]); !ok {
		if p.Col > 0 {
			anchor = Pos{p.Row, p.Col - 1}
		}
	}
	ch := rune(0)
	if anchor.Row < len(b.Lines) && anchor.Col < len(b.Lines[anchor.Row]) {
		ch = b.Lines[anchor.Row][anchor.Col]
	}
	open, close, forward, ok := bracketKind(ch)
	if !ok {
		return p, false
	}
	depth := 0
	if forward {
		for row := anchor.Row; row < len(b.Lines); row++ {
			start := 0
			if row == anchor.Row {
				start = anchor.Col
			}
			for col := start; col < len(b.Lines[row]); col++ {
				switch b.Lines[row][col] {
				case open:
					depth++
				case close:
					depth--
					if depth == 0 {
						return Pos{row, col}, true
					}
				}
			}
		}
		return p, false
	}
	for row := anchor.Row; row >= 0; row-- {
		end := len(b.Lines[row]) - 1
		if row == anchor.Row {
			end = anchor.Col
		}
		for col := end; col >= 0; col-- {
			switch b.Lines[row][col] {
			case close:
				depth++
			case open:
				depth--
				if depth == 0 {
					return Pos{row, col}, true
				}
			}
		}
	}
	return p, false
}

// InsideObject selects the innermost object enclosed by oc on p's line.
func (b *Buffer) InsideObject(p Pos, oc rune) (Pos, Pos, bool) {
	p = b.Clamp(p)
	line := b.Lines[p.Row]
	close := oc
	switch oc {
	case '(':
		close = ')'
	case '[':
		close = ']'
	case '{':
		close = '}'
	}
	type objectMatch struct {
		a, z int
		ok   bool
	}
	if close == oc {
		positions := make([]int, 0)
		for c, ch := range line {
			if ch == oc {
				positions = append(positions, c)
			}
		}
		best := objectMatch{}
		for i := 0; i+1 < len(positions); i++ {
			a, z := positions[i], positions[i+1]
			if a < p.Col && p.Col < z && (!best.ok || a > best.a) {
				best = objectMatch{a: a, z: z, ok: true}
			}
		}
		if !best.ok {
			return p, p, false
		}
		return Pos{p.Row, best.a + 1}, Pos{p.Row, best.z}, true
	}
	stack := make([]int, 0)
	best := objectMatch{}
	for c, ch := range line {
		if ch == oc {
			stack = append(stack, c)
		} else if ch == close && len(stack) > 0 {
			a := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if a < p.Col && p.Col < c && (!best.ok || a > best.a) {
				best = objectMatch{a: a, z: c, ok: true}
			}
		}
	}
	if !best.ok {
		return p, p, false
	}
	return Pos{p.Row, best.a + 1}, Pos{p.Row, best.z}, true
}

func bracketKind(ch rune) (open, close rune, forward, ok bool) {
	switch ch {
	case '(':
		return '(', ')', true, true
	case '[':
		return '[', ']', true, true
	case '{':
		return '{', '}', true, true
	case ')':
		return '(', ')', false, true
	case ']':
		return '[', ']', false, true
	case '}':
		return '{', '}', false, true
	}
	return 0, 0, false, false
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

// JumpToChar finds the next (or previous) occurrence of ch on p's line.
func (b *Buffer) JumpToChar(p Pos, ch rune, back bool) (Pos, bool) {
	p = b.Clamp(p)
	line := b.Lines[p.Row]
	if back {
		for c := p.Col - 1; c >= 0; c-- {
			if line[c] == ch {
				return Pos{p.Row, c}, true
			}
		}
		return p, false
	}
	for c := p.Col + 1; c < len(line); c++ {
		if line[c] == ch {
			return Pos{p.Row, c}, true
		}
	}
	return p, false
}

// MoveLines moves the cursor line, or every line covered by the selection,
// by one line; it records the whole move as one undo step.
func (b *Buffer) MoveLines(delta int) bool {
	if b.ReadOnly || delta == 0 {
		return false
	}
	start, end, selected := b.Cursor.Row, b.Cursor.Row, false
	if a, z, ok := b.Selection(); ok {
		selected = true
		start, end = a.Row, z.Row
		if z.Col == 0 && end > start {
			end--
		}
	}
	if (delta < 0 && start == 0) || (delta > 0 && end == len(b.Lines)-1) {
		return false
	}
	oldText := b.String()
	block := make([][]rune, 0, end-start+1)
	for row := start; row <= end; row++ {
		block = append(block, append([]rune(nil), b.Lines[row]...))
	}
	remaining := make([][]rune, 0, len(b.Lines)-len(block))
	remaining = append(remaining, b.Lines[:start]...)
	remaining = append(remaining, b.Lines[end+1:]...)
	target := start + delta
	moved := make([][]rune, 0, len(b.Lines))
	moved = append(moved, remaining[:target]...)
	moved = append(moved, block...)
	moved = append(moved, remaining[target:]...)
	b.Lines = moved
	b.touch()
	newText := b.String()
	b.recordGroup(op{false, Pos{}, oldText}, op{true, Pos{}, newText})
	if selected {
		a, z, _ := b.Selection()
		b.Anchor = Pos{Row: target + (a.Row - start), Col: a.Col}
		b.Cursor = Pos{Row: target + (z.Row - start), Col: z.Col}
	} else {
		b.HasSel = false
		b.Cursor = Pos{Row: target, Col: b.Clamp(Pos{Row: target, Col: b.Cursor.Col}).Col}
	}
	return true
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

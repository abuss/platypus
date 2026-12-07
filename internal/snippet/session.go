package snippet

import (
	"slices"

	"platypus/internal/buffer"
)

type Range struct{ Start, End buffer.Pos }

type Session struct {
	ranges  []Range
	mirrors [][]Range
	current int
}

func NewSession(at buffer.Pos, text string, stops []Stop, mirrors [][]Stop) *Session {
	positions := positionsOf(at, text)
	toRange := func(s Stop) Range { return Range{positions[s.Start], positions[s.End]} }
	s := &Session{ranges: make([]Range, len(stops)), mirrors: make([][]Range, len(stops))}
	for i, stop := range stops {
		s.ranges[i] = toRange(stop)
		for _, mirror := range mirrors[i] {
			s.mirrors[i] = append(s.mirrors[i], toRange(mirror))
		}
	}
	return s
}

func positionsOf(at buffer.Pos, text string) []buffer.Pos {
	positions := []buffer.Pos{at}
	for _, r := range text {
		if r == '\n' {
			at = buffer.Pos{Row: at.Row + 1}
		} else {
			at.Col++
		}
		positions = append(positions, at)
	}
	return positions
}

func (s *Session) Current() Range { return s.ranges[s.current] }

func (s *Session) AtFinalStop() bool { return s.current == len(s.ranges)-1 }

// Next settles the placeholder the cursor is leaving and moves to the next one.
func (s *Session) Next(b *buffer.Buffer) (Range, bool) {
	s.Finish(b)
	s.current++
	if s.current >= len(s.ranges) {
		return Range{}, false
	}
	return s.ranges[s.current], true
}

// Finish copies what was typed into the current placeholder to its repeats.
// shortcut: repeats update when the placeholder is left, not on every keystroke; make it live if people notice.
func (s *Session) Finish(b *buffer.Buffer) {
	done := s.ranges[s.current]
	s.shiftAfter(done.End, b.Cursor.Col-done.End.Col)
	if b.Cursor.Row != done.Start.Row || b.Cursor.Col < done.Start.Col {
		return
	}
	typed := []rune(b.Text(done.Start, b.Cursor))
	mirrors := slices.Clone(s.mirrors[s.current])
	slices.SortFunc(mirrors, func(x, y Range) int {
		if y.Start.Less(x.Start) {
			return -1
		}
		return 1
	})
	edits := make([]buffer.Edit, len(mirrors))
	for i, m := range mirrors {
		edits[i] = buffer.Edit{From: m.Start, To: m.End, Text: string(typed)}
		s.shiftAfter(m.End, len(typed)-(m.End.Col-m.Start.Col))
	}
	b.ApplyEdits(edits)
}

// shortcut: only shifts positions on the edited line; typing a newline inside a placeholder misplaces later stops.
func (s *Session) shiftAfter(at buffer.Pos, by int) {
	if by == 0 {
		return
	}
	for _, p := range s.later() {
		if p.Row == at.Row && p.Col >= at.Col {
			p.Col += by
		}
	}
}

func (s *Session) later() []*buffer.Pos {
	var positions []*buffer.Pos
	for i := s.current; i < len(s.ranges); i++ {
		if i > s.current {
			positions = append(positions, &s.ranges[i].Start, &s.ranges[i].End)
		}
		for j := range s.mirrors[i] {
			positions = append(positions, &s.mirrors[i][j].Start, &s.mirrors[i][j].End)
		}
	}
	return positions
}

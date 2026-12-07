package ui

type Span struct{ Start, End int }

func (s Span) Contains(x int) bool { return x >= s.Start && x < s.End }

func (s Span) Width() int { return s.End - s.Start }

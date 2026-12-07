package buffer

import "testing"

func TestChangeSelectionUndoesAsOneStep(t *testing.T) {
	b := New("hello world\n")
	b.Select(Pos{0, 0}, Pos{0, 5})
	if !b.ChangeSelection("bye") {
		t.Fatal("change failed")
	}
	if b.String() != "bye world\n" {
		t.Fatalf("got %q", b.String())
	}
	b.Undo()
	if b.String() != "hello world\n" {
		t.Fatalf("undo got %q", b.String())
	}
	b.Redo()
	if b.String() != "bye world\n" {
		t.Fatalf("redo got %q", b.String())
	}
}

func TestJumpToCharNoMatchLeavesCursor(t *testing.T) {
	b := New("abc\n")
	at, ok := b.JumpToChar(Pos{0, 0}, 'z', false)
	if ok || at != (Pos{0, 0}) {
		t.Fatalf("got %v, %v", at, ok)
	}
}

func TestExpandSelectionReachesLineBounds(t *testing.T) {
	b := New("hello world\n")
	a, z := b.ExpandSelection(Pos{0, 2}, Pos{0, 5})
	if a != (Pos{0, 0}) || z != (Pos{0, 11}) {
		t.Fatalf("got %v..%v", a, z)
	}
}

func TestSelectWordAtFindsTheUnderlyingWord(t *testing.T) {
	b := New("hello world\n")
	a, z, ok := b.SelectWordAt(Pos{0, 8})
	if !ok || a != (Pos{0, 6}) || z != (Pos{0, 11}) {
		t.Fatalf("got %v..%v, %v", a, z, ok)
	}
}

func TestNextWordMovesForwardAndBack(t *testing.T) {
	b := New("one two\n")
	if got := b.NextWord(Pos{0, 0}, false); got != (Pos{0, 4}) {
		t.Fatalf("forward got %v", got)
	}
	if got := b.NextWord(Pos{0, 5}, true); got != (Pos{0, 4}) {
		t.Fatalf("back got %v", got)
	}
}

func TestMatchBracketFindsTheClosingBracket(t *testing.T) {
	b := New("f(a, (b))\n")
	got, ok := b.MatchBracket(Pos{0, 1})
	if !ok || got != (Pos{0, 8}) {
		t.Fatalf("got %v, %v", got, ok)
	}
	back, ok := b.MatchBracket(Pos{0, 8})
	if !ok || back != (Pos{0, 1}) {
		t.Fatalf("back got %v, %v", back, ok)
	}
}

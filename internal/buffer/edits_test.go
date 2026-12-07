package buffer

import "testing"

func TestEditsApplyTogetherAndKeepTheCursorOnItsCode(t *testing.T) {
	src := "func a() {\nx:=1\n  return x\n}"
	b := New(src)
	b.MoveTo(Pos{2, 9}, false)
	b.ApplyEdits([]Edit{
		{Pos{1, 0}, Pos{1, 4}, "\tx := 1"},
		{Pos{2, 0}, Pos{2, 2}, "\t"},
	})
	if got := b.String(); got != "func a() {\n\tx := 1\n\treturn x\n}" {
		t.Fatalf("got %q", got)
	}
	if b.Cursor != (Pos{2, 8}) {
		t.Fatalf("cursor %v", b.Cursor)
	}
	b.Undo()
	if got := b.String(); got != src {
		t.Fatalf("one undo reverts all: %q", got)
	}
}

func TestEditsThatAddLinesMoveTheCursorDown(t *testing.T) {
	b := New("a{b}")
	b.MoveTo(Pos{0, 3}, false)
	b.ApplyEdits([]Edit{{Pos{0, 2}, Pos{0, 2}, "\n\t"}, {Pos{0, 3}, Pos{0, 3}, "\n"}})
	if got := b.String(); got != "a{\n\tb\n}" || b.Cursor != (Pos{1, 2}) {
		t.Fatalf("got %q cursor %v", got, b.Cursor)
	}
}

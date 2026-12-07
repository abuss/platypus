package buffer

import "testing"

func TestToggleCommentOnTheCursorLine(t *testing.T) {
	b := New("\tx := 1\ny := 2")
	b.MoveTo(Pos{0, 3}, false)
	b.ToggleComment("//")
	if got := b.String(); got != "\t// x := 1\ny := 2" {
		t.Fatalf("comment: %q", got)
	}
	if b.Cursor != (Pos{0, 6}) {
		t.Fatalf("cursor stays on its character: %v", b.Cursor)
	}
	b.ToggleComment("//")
	if got := b.String(); got != "\tx := 1\ny := 2" {
		t.Fatalf("uncomment: %q", got)
	}
}

func TestToggleCommentOnSelectedLinesLinesUpAtTheShallowestIndentAndUndoesInOneStep(t *testing.T) {
	src := "if a {\n\tb()\n\n}"
	b := New(src)
	b.Select(Pos{0, 2}, Pos{3, 1})
	b.ToggleComment("#")
	if got := b.String(); got != "# if a {\n# \tb()\n\n# }" {
		t.Fatalf("comment: %q", got)
	}
	b.Undo()
	if got := b.String(); got != src {
		t.Fatalf("undo: %q", got)
	}
}

func TestToggleCommentUncommentsOnlyWhenEveryLineIsCommented(t *testing.T) {
	b := New("// a\nb")
	b.Select(Pos{0, 0}, Pos{1, 1})
	b.ToggleComment("//")
	if got := b.String(); got != "// // a\n// b" {
		t.Fatalf("mixed lines get commented: %q", got)
	}
	b.ToggleComment("//")
	b.Select(Pos{0, 0}, Pos{1, 0})
	b.ToggleComment("//")
	if got := b.String(); got != "a\nb" {
		t.Fatalf("selection ending at column 0 leaves that line alone: %q", got)
	}
}

func TestToggleCommentRemovesACommentWithoutItsSpace(t *testing.T) {
	b := New("//a")
	b.ToggleComment("//")
	if got := b.String(); got != "a" {
		t.Fatalf("got %q", got)
	}
}

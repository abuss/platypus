package buffer

import "testing"

func TestRoundTripKeepsTabsAndCR(t *testing.T) {
	src := "func a() {\n\treturn\r\n}\n"
	if got := New(src).String(); got != src {
		t.Fatalf("got %q", got)
	}
}

func TestEditsAndUndo(t *testing.T) {
	b := New("hello\nworld")
	b.MoveTo(Pos{0, 5}, false)
	b.Insert(" there")
	b.Insert("\nnew")
	if got := b.String(); got != "hello there\nnew\nworld" {
		t.Fatalf("insert: %q", got)
	}
	b.Select(Pos{0, 3}, Pos{2, 2})
	if got := b.SelectedText(); got != "lo there\nnew\nwo" {
		t.Fatalf("selection: %q", got)
	}
	b.Backspace()
	if got := b.String(); got != "helrld" {
		t.Fatalf("delete selection: %q", got)
	}
	b.Undo()
	if got := b.String(); got != "hello there\nnew\nworld" {
		t.Fatalf("undo delete: %q", got)
	}
	b.Undo()
	b.Undo()
	if got := b.String(); got != "hello\nworld" {
		t.Fatalf("undo inserts: %q", got)
	}
	b.Redo()
	if got := b.String(); got != "hello there\nworld" {
		t.Fatalf("redo: %q", got)
	}
	b.MoveTo(Pos{1, 0}, false)
	b.Backspace()
	if got := b.String(); got != "hello thereworld" || b.Cursor != (Pos{0, 11}) {
		t.Fatalf("join: %q %v", got, b.Cursor)
	}
}

func TestFind(t *testing.T) {
	b := New("Foo bar\nbaz foo\nfoo")
	p, ok := b.Find("foo", Pos{0, 0}, false)
	if !ok || p != (Pos{1, 4}) {
		t.Fatalf("next: %v", p)
	}
	p, _ = b.Find("foo", Pos{2, 0}, false)
	if p != (Pos{0, 0}) {
		t.Fatalf("wrap: %v", p)
	}
	p, _ = b.Find("foo", Pos{1, 4}, true)
	if p != (Pos{0, 0}) {
		t.Fatalf("back: %v", p)
	}
	if _, ok := b.Find("nope", Pos{}, false); ok {
		t.Fatal("found missing")
	}
}

func TestFindOnlyMatchIsAtCursor(t *testing.T) {
	b := New("xx foo xx")
	if p, ok := b.Find("foo", Pos{0, 3}, false); !ok || p != (Pos{0, 3}) {
		t.Fatalf("forward: %v %v", p, ok)
	}
	if p, ok := b.Find("foo", Pos{0, 3}, true); !ok || p != (Pos{0, 3}) {
		t.Fatalf("back: %v %v", p, ok)
	}
}

func TestTypingMergesIntoOneUndoStepButNewlineSplits(t *testing.T) {
	b := New("")
	for _, s := range []string{"a", "b", "\n", "c"} {
		b.Insert(s)
	}
	b.Undo()
	if got := b.String(); got != "ab\n" {
		t.Fatalf("undo c: %q", got)
	}
	b.Undo()
	b.Undo()
	if got := b.String(); got != "" || b.Undo() {
		t.Fatalf("undo all: %q", got)
	}
	if !b.Redo() || b.String() != "ab" {
		t.Fatalf("redo: %q", b.String())
	}
}

func TestPrevNextCrossLines(t *testing.T) {
	b := New("ab\ncd")
	if p := b.Next(Pos{0, 2}); p != (Pos{1, 0}) {
		t.Fatalf("next wraps: %v", p)
	}
	if p := b.Next(Pos{1, 2}); p != (Pos{1, 2}) {
		t.Fatalf("next at end: %v", p)
	}
	if p := b.Prev(Pos{1, 0}); p != (Pos{0, 2}) {
		t.Fatalf("prev wraps: %v", p)
	}
	if p := b.Prev(Pos{0, 0}); p != (Pos{0, 0}) {
		t.Fatalf("prev at start: %v", p)
	}
}

func TestDeleteForwardAndClamp(t *testing.T) {
	b := New("ab\ncd")
	b.MoveTo(Pos{0, 2}, false)
	b.Delete()
	if got := b.String(); got != "abcd" {
		t.Fatalf("delete join: %q", got)
	}
	b.MoveTo(Pos{9, 9}, false)
	if b.Cursor != (Pos{0, 4}) {
		t.Fatalf("clamp: %v", b.Cursor)
	}
	b.Redo()
	if b.String() != "abcd" {
		t.Fatal("redo should be empty")
	}
}

func TestUTF16Columns(t *testing.T) {
	b := New("a😀b\nx")
	if got := b.UTF16Col(Pos{0, 2}); got != 3 {
		t.Fatalf("to utf16: %d", got)
	}
	if got := b.RuneCol(0, 3); got != 2 {
		t.Fatalf("to rune: %d", got)
	}
	if got := b.RuneCol(0, 99); got != 3 {
		t.Fatalf("clamp: %d", got)
	}
	if got := b.RuneCol(9, 0); got != 0 {
		t.Fatalf("bad row: %d", got)
	}
}

func TestWordBounds(t *testing.T) {
	b := New("say hello_world2 now")
	a, z := b.WordBounds(Pos{0, 7})
	if b.Text(a, z) != "hello_world2" {
		t.Fatalf("word: %q", b.Text(a, z))
	}
	a, z = b.WordBounds(Pos{0, 3})
	if b.Text(a, z) != " " {
		t.Fatalf("on a space only the space is selected, got %q", b.Text(a, z))
	}
}

func TestLineBounds(t *testing.T) {
	b := New("one\ntwo")
	if a, z := b.LineBounds(0); b.Text(a, z) != "one\n" {
		t.Fatalf("first line %q", b.Text(a, z))
	}
	if a, z := b.LineBounds(1); b.Text(a, z) != "two" {
		t.Fatalf("last line %q", b.Text(a, z))
	}
}

func TestReadOnlyBufferIgnoresEdits(t *testing.T) {
	b := New("abc")
	b.ReadOnly = true
	b.MoveTo(Pos{0, 1}, false)
	b.Insert("X")
	b.Backspace()
	b.Delete()
	b.Select(Pos{0, 0}, Pos{0, 3})
	b.DeleteSelection()
	if b.String() != "abc" || b.Dirty {
		t.Fatalf("read-only buffer changed: %q", b.String())
	}
}

func TestLineEndingConversionIsOneUndoStep(t *testing.T) {
	b := New("a\nb\n")
	if b.UsesCRLF() {
		t.Fatal("LF file detected as CRLF")
	}
	b.SetCRLF(true)
	if b.String() != "a\r\nb\r\n" || !b.UsesCRLF() {
		t.Fatalf("to CRLF: %q", b.String())
	}
	b.SetCRLF(false)
	if b.String() != "a\nb\n" {
		t.Fatalf("back to LF: %q", b.String())
	}
	b.Undo()
	if b.String() != "a\r\nb\r\n" {
		t.Fatalf("one undo should restore CRLF: %q", b.String())
	}
}

func TestReloadTakesTheNewTextAndStartsFresh(t *testing.T) {
	b := New("one\ntwo\nthree")
	b.Cursor = Pos{Row: 2, Col: 4}
	b.Insert("!")
	version := b.Version
	b.Reload("short")
	if b.String() != "short" || b.Cursor != (Pos{Row: 0, Col: 5}) || b.Dirty || b.Version == version || b.Undo() {
		t.Fatalf("text %q cursor %v dirty %v version %d undo-able", b.String(), b.Cursor, b.Dirty, b.Version)
	}
}

func TestMatchesTouchingIncludeOnesThatRunIntoTheColumns(t *testing.T) {
	b := New("abc abc abc")
	if got := b.MatchesTouching(0, "ABC", 2, 5); len(got) != 2 || got[0] != 0 || got[1] != 4 {
		t.Fatalf("matches %v, want the one ending at 2 and the one starting at 4", got)
	}
	if got := b.MatchesTouching(0, "abc", 3, 4); len(got) != 0 {
		t.Fatalf("the space between matches touches none, got %v", got)
	}
}

func TestMatchPositionCountsMatchesBeforeTheOneAtACursor(t *testing.T) {
	b := New("ab\nxab ab\nab")
	if current, total := b.MatchPosition("AB", Pos{Row: 1, Col: 4}); current != 3 || total != 4 {
		t.Fatalf("%d of %d, want 3 of 4", current, total)
	}
	if current, total := b.MatchPosition("ab", Pos{Row: 1, Col: 0}); current != 0 || total != 4 {
		t.Fatalf("away from a match: %d of %d, want 0 of 4", current, total)
	}
}

func TestNextMatchExpandsLiteralDollarAndNamedGroups(t *testing.T) {
	b := New("ab")
	_, _, text, ok := b.NextMatch(`(?P<first>a)(b)`, `$$${first}$2`, Pos{Row: 0, Col: -1}, false)
	if !ok {
		t.Fatal("the named-group pattern found nothing")
	}
	if text != "$ab" {
		t.Fatalf("template expanded to %q, want %q", text, "$ab")
	}
}

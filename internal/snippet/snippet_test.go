package snippet

import (
	"slices"
	"strings"
	"testing"

	"platypus/internal/buffer"
)

func TestPlaceholdersBecomeTextAndStopsInOrder(t *testing.T) {
	cases := []struct {
		in    string
		text  string
		stops []Stop
	}{
		{"filter(${1:predicate})", "filter(predicate)", []Stop{{7, 16}, {17, 17}}},
		{"Println(${1:a ...any})$0", "Println(a ...any)", []Stop{{8, 16}, {17, 17}}},
		{"new Promise(${2:executor}, $1)", "new Promise(executor, )", []Stop{{22, 22}, {12, 20}, {23, 23}}},
		{"${1|let,const|} x", "let x", []Stop{{0, 3}, {5, 5}}},
		{`cost \$5 \} done`, "cost $5 } done", nil},
		{"if (${1:a${2:b}}) {\n\t$0\n}", "if (ab) {\n\t\n}", []Stop{{4, 6}, {5, 6}, {11, 11}}},
		{"plain", "plain", nil},
	}
	for _, c := range cases {
		text, stops, _ := Parse(c.in)
		if text != c.text || !slices.Equal(stops, c.stops) {
			t.Errorf("%q: got %q %v, want %q %v", c.in, text, stops, c.text, c.stops)
		}
	}
}

func expand(body, before string) (*buffer.Buffer, *Session) {
	text, stops, mirrors := Parse(body)
	b := buffer.New(before + text)
	lines := strings.Split(before, "\n")
	at := buffer.Pos{Row: len(lines) - 1, Col: len(lines[len(lines)-1])}
	session := NewSession(at, text, stops, mirrors)
	b.Select(session.Current().Start, session.Current().End)
	return b, session
}

func TestSessionWalksStopsAndFollowsWhatWasTyped(t *testing.T) {
	b, session := expand("add(${1:a}, ${2:b})", "\n\n\n    ")
	if first := session.Current(); first != (Range{buffer.Pos{Row: 3, Col: 8}, buffer.Pos{Row: 3, Col: 9}}) {
		t.Fatalf("first stop %v", first)
	}
	b.Insert("total")
	second, more := session.Next(b)
	if !more || second != (Range{buffer.Pos{Row: 3, Col: 15}, buffer.Pos{Row: 3, Col: 16}}) {
		t.Fatalf("second stop should shift by what was typed: %v", second)
	}
	b.MoveTo(second.End, false)
	end, more := session.Next(b)
	if !more || end.Start != (buffer.Pos{Row: 3, Col: 17}) {
		t.Fatalf("final stop after the call: %v", end)
	}
	b.MoveTo(end.Start, false)
	if _, more := session.Next(b); more {
		t.Fatal("no stops left")
	}
}

func TestRepeatedPlaceholdersShareTheirText(t *testing.T) {
	text, _, mirrors := Parse("for (let ${1:i} = 0; $1 < ${2:n}; ${1:i}++) {}")
	if text != "for (let i = 0; i < n; i++) {}" || len(mirrors[0]) != 2 {
		t.Fatalf("got %q mirrors %v", text, mirrors)
	}
}

func TestLeavingAPlaceholderCopiesWhatWasTypedToItsMirrors(t *testing.T) {
	b, session := expand("for (let ${1:index} = 0; ${1:index} < ${2:n}; ${1:index}++) {\n\t$1\n}", "\t")
	b.Insert("k")
	second, _ := session.Next(b)
	if got := b.String(); got != "\tfor (let k = 0; k < n; k++) {\n\tk\n}" {
		t.Fatalf("got %q", got)
	}
	if b.Text(second.Start, second.End) != "n" {
		t.Fatalf("next stop still points at its placeholder: %v", second)
	}
	b.Select(second.Start, second.End)
	b.Insert("count")
	session.Finish(b)
	if got := b.String(); got != "\tfor (let k = 0; k < count; k++) {\n\tk\n}" {
		t.Fatalf("got %q", got)
	}
}

func TestStopsOnLaterLinesAreFoundAcrossNewlines(t *testing.T) {
	b, session := expand("if (${1:ok}) {\n\t$0\n}", "\n  ")
	b.MoveTo(session.Current().End, false)
	session.Next(b)
	if final := session.Current(); final.Start != (buffer.Pos{Row: 2, Col: 1}) {
		t.Fatalf("final stop %v", final)
	}
}

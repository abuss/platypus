package app

import (
	"fmt"

	"platypus/internal/buffer"
	"platypus/internal/editor"
)

// walk steps through the matches of the find query offering a replacement for each,
// collecting all its edits so one undo restores everything.
type walk struct {
	e           *editor.Model
	query, repl string
	pos         buffer.Pos
	replaced    int
}

func (m *Model) startWalk() {
	e := m.activeEditor()
	if e == nil {
		return
	}
	e.Buf.BeginBatch()
	m.walk = &walk{e: e, query: m.findBar.Query, repl: m.findBar.Replacement, pos: buffer.Pos{Row: 0, Col: -1}}
	m.walkShow()
}

// walkStep replaces (y) or skips (n) the match the walk stands on and shows the next one.
func (m *Model) walkStep(replace bool) {
	w := m.walk
	if w == nil {
		return
	}
	start, end, text, ok := w.replaceMatch(replace)
	if !ok {
		m.endWalk()
		return
	}
	if replace {
		w.replaced++
		w.pos = w.e.Buf.EndOf(start, text)
	} else {
		w.pos = end
	}
	m.walkShow()
}

// walkRest replaces the match at hand and every one after it.
func (m *Model) walkRest() {
	w := m.walk
	if w == nil {
		return
	}
	for {
		start, _, text, ok := w.replaceMatch(true)
		if !ok {
			break
		}
		w.replaced++
		w.pos = w.e.Buf.EndOf(start, text)
	}
	m.endWalk()
}

// walkStop replaces the match at hand and ends the walk, leaving the caret behind it.
func (m *Model) walkStop() {
	w := m.walk
	if w == nil {
		return
	}
	start, _, text, ok := w.replaceMatch(true)
	if ok {
		w.replaced++
		w.e.GoTo(w.e.Buf.EndOf(start, text))
	}
	m.endWalk()
}

// replaceMatch edits the next match, returning its end and replacement text.
func (w *walk) replaceMatch(replace bool) (buffer.Pos, buffer.Pos, string, bool) {
	start, end, text, ok := w.nextMatch()
	if !ok {
		return start, end, text, false
	}
	if replace {
		w.e.Buf.ApplyEdits([]buffer.Edit{{From: start, To: end, Text: text}})
	}
	return start, end, text, true
}

// nextMatch walks forward only: pos is the earliest start a match may have, so
// adjacent matches count but replacements can never re-create a match.
func (w *walk) nextMatch() (buffer.Pos, buffer.Pos, string, bool) {
	from := buffer.Pos{Row: w.pos.Row, Col: w.pos.Col - 1}
	start, end, text, ok := w.e.Buf.NextMatch(w.query, w.repl, from, false)
	if !ok || start.Row < w.pos.Row || (start.Row == w.pos.Row && start.Col < w.pos.Col) {
		return start, end, text, false
	}
	return start, end, text, true
}

// walkShow selects the next match and says where it is.
func (m *Model) walkShow() {
	w := m.walk
	start, end, _, ok := w.nextMatch()
	if !ok {
		m.endWalk()
		return
	}
	w.e.GoTo(start)
	w.e.Buf.Select(start, end)
	m.findBar.Locate = fmt.Sprintf("%d:%d", start.Row+1, start.Col+1)
}

func (m *Model) endWalk() {
	w := m.walk
	if w == nil {
		return
	}
	w.e.Buf.EndBatch()
	m.walk = nil
	m.findBar.EndWalk()
	m.findBar.Locate = ""
	m.status = fmt.Sprintf("%d replaced — %s to undo", w.replaced, m.commandKeyHints()["undo"])
	m.setFocus(focusEditor)
}

package editor

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/git"
	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

type Severity int

const (
	SevError Severity = iota + 1
	SevWarning
	SevInfo
	SevHint
)

type Diag struct {
	Row, Start, End int
	Severity        Severity
	Message         string
}

type Scope struct {
	Name, Kind        string
	FirstRow, LastRow int
}

type Model struct {
	wrapped  wrappedLine
	link     link
	Buf      *buffer.Buffer
	Path     string
	Query    string
	Diags    []Diag
	Scopes   []Scope
	GitLines map[int]git.LineChange
	Ghost    string

	highlighter *highlighter
	top         vpos
	w, h        int
	settings    config.Settings
	left        int
	keymap      map[string]string
	dragging    bool
	clicks      clickCounter
	now         func() time.Time
	lastWheel   wheelEvent
}

type wheelEvent struct {
	sideways bool
	at       time.Time
}

func New(path, content string, settings config.Settings, keymap map[string]string) *Model {
	return &Model{
		keymap:      keymap,
		Buf:         buffer.New(content),
		Path:        path,
		settings:    settings,
		highlighter: newHighlighter(path, settings.SyntaxTheme),
		now:         time.Now,
	}
}

func (m *Model) SetSize(w, h int) { m.w, m.h = w, h }

const (
	markerWidth    = 4
	maxMarkedCount = 9
	markerOverflow = "9+"
)

func (m *Model) lineDigits() int  { return len(fmt.Sprint(len(m.Buf.Lines))) }
func (m *Model) GutterWidth() int { return m.lineDigits() + markerWidth + 5 }
func (m *Model) textWidth() int   { return max(1, m.w-m.GutterWidth()) }

func (m *Model) cellWidth(r rune, x int) int {
	switch r {
	case '\t':
		return m.settings.TabWidth - x%m.settings.TabWidth
	case '\r':
		return 0
	}
	return runewidth.RuneWidth(r)
}

func leadingSpace(l []rune) string {
	i := 0
	for i < len(l) && (l[i] == ' ' || l[i] == '\t') {
		i++
	}
	return string(l[:i])
}

func up(m *Model, c buffer.Pos) buffer.Pos    { return buffer.Pos{Row: c.Row - 1, Col: c.Col} }
func down(m *Model, c buffer.Pos) buffer.Pos  { return buffer.Pos{Row: c.Row + 1, Col: c.Col} }
func left(m *Model, c buffer.Pos) buffer.Pos  { return m.Buf.Prev(c) }
func right(m *Model, c buffer.Pos) buffer.Pos { return m.Buf.Next(c) }
func home(m *Model, c buffer.Pos) buffer.Pos  { return buffer.Pos{Row: c.Row} }
func end(m *Model, c buffer.Pos) buffer.Pos {
	return buffer.Pos{Row: c.Row, Col: len(m.Buf.Lines[c.Row])}
}
func pageUp(m *Model, c buffer.Pos) buffer.Pos { return buffer.Pos{Row: c.Row - m.page(), Col: c.Col} }
func pageDown(m *Model, c buffer.Pos) buffer.Pos {
	return buffer.Pos{Row: c.Row + m.page(), Col: c.Col}
}
func docStart(m *Model, c buffer.Pos) buffer.Pos { return buffer.Pos{} }
func docEnd(m *Model, c buffer.Pos) buffer.Pos   { return m.Buf.End() }

func moveTo(target func(*Model, buffer.Pos) buffer.Pos) func(*Model) {
	return func(m *Model) { m.Buf.MoveTo(target(m, m.Buf.Cursor), false) }
}

func selectTo(target func(*Model, buffer.Pos) buffer.Pos) func(*Model) {
	return func(m *Model) { m.Buf.MoveTo(target(m, m.Buf.Cursor), true) }
}

func insert(text string) func(*Model) {
	return func(m *Model) { m.Buf.Insert(text) }
}

var actions = map[string]func(m *Model){
	"cursorUp": moveTo(up), "selectUp": selectTo(up),
	"cursorDown": moveTo(down), "selectDown": selectTo(down),
	"cursorLeft": moveTo(left), "selectLeft": selectTo(left),
	"cursorRight": moveTo(right), "selectRight": selectTo(right),
	"lineStart": moveTo(home), "selectLineStart": selectTo(home),
	"lineEnd": moveTo(end), "selectLineEnd": selectTo(end),
	"pageUp": moveTo(pageUp), "pageDown": moveTo(pageDown),
	"selectPageUp": selectTo(pageUp), "selectPageDown": selectTo(pageDown),
	"documentStart": moveTo(docStart), "documentEnd": moveTo(docEnd),
	"space":          insert(" "),
	"indent":         insert("\t"),
	"newline":        func(m *Model) { m.Buf.Insert("\n" + m.Indentation()) },
	"deleteBackward": func(m *Model) { m.Buf.Backspace() },
	"deleteForward":  func(m *Model) { m.Buf.Delete() },
	"undo":           func(m *Model) { m.Buf.Undo() },
	"redo":           func(m *Model) { m.Buf.Redo() },
	"selectAll":      func(m *Model) { m.Buf.Select(buffer.Pos{}, m.Buf.End()) },
}

func (m *Model) page() int { return max(1, m.h-1) }

func (m *Model) Run(action string) {
	if run, ok := actions[action]; ok {
		run(m)
		m.follow()
	}
}

func (m *Model) Key(msg tea.KeyMsg) {
	if action, bound := actions[m.keymap[msg.String()]]; bound {
		action(m)
	} else if msg.Type == tea.KeyRunes {
		m.Buf.Insert(string(msg.Runes))
	} else {
		return
	}
	m.follow()
}

func (m *Model) Indentation() string {
	c := m.Buf.Cursor
	return leadingSpace(m.Buf.Lines[c.Row][:c.Col])
}

const (
	wheelColumns = 5
	axisLock     = 200 * time.Millisecond
)

func (m *Model) Mouse(msg tea.MouseMsg) {
	switch {
	case tea.MouseEvent(msg).IsWheel():
		m.wheel(msg)
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft:
		m.press(m.posAtPoint(msg.X, msg.Y), msg.Shift)
	case msg.Action == tea.MouseActionMotion && m.dragging:
		m.Buf.MoveTo(m.posAtPoint(msg.X, msg.Y), true)
		m.follow()
	case msg.Action == tea.MouseActionRelease:
		m.dragging = false
	}
}

func (m *Model) wheel(msg tea.MouseMsg) {
	sideways := msg.Shift || msg.Button == tea.MouseButtonWheelLeft || msg.Button == tea.MouseButtonWheelRight
	if m.otherAxisMidGesture(sideways) {
		return
	}
	back := msg.Button == tea.MouseButtonWheelUp || msg.Button == tea.MouseButtonWheelLeft
	switch {
	case sideways && back:
		m.ScrollSideways(-wheelColumns)
	case sideways:
		m.ScrollSideways(wheelColumns)
	case back:
		m.Scroll(-3)
	default:
		m.Scroll(3)
	}
}

func (m *Model) otherAxisMidGesture(sideways bool) bool {
	if sideways && m.settings.WordWrap {
		return true
	}
	now := m.now()
	if sideways != m.lastWheel.sideways && now.Sub(m.lastWheel.at) < axisLock {
		return true
	}
	m.lastWheel = wheelEvent{sideways, now}
	return false
}

func (m *Model) FindNext(q string, back bool) bool {
	from := m.Buf.Cursor
	if a, _, ok := m.Buf.Selection(); ok {
		from = a
	}
	start, end, ok := m.Buf.FindSpan(q, from, back)
	if ok {
		m.Buf.Select(start, end)
		m.follow()
	}
	return ok
}

type cell struct {
	fg                                   lipgloss.Color
	sel, match, cur, line, link, bracket bool
	diag                                 Severity
}

type link struct {
	start, end buffer.Pos
	on         bool
}

func (m *Model) SetLink(start, end buffer.Pos) { m.link = link{start, end, true} }
func (m *Model) ClearLink()                    { m.link = link{} }

func (m *Model) Link() (start, end buffer.Pos, ok bool) {
	return m.link.start, m.link.end, m.link.on
}

var styleCache = struct {
	themeGeneration int
	styles          map[cell]lipgloss.Style
}{}

func (c cell) style() lipgloss.Style {
	if styleCache.styles == nil || styleCache.themeGeneration != theme.Generation {
		styleCache.styles, styleCache.themeGeneration = map[cell]lipgloss.Style{}, theme.Generation
	}
	if s, ok := styleCache.styles[c]; ok {
		return s
	}
	s := lipgloss.NewStyle().
		Foreground(c.fg).
		Background(c.background()).
		Reverse(c.cur).
		Underline(c.diag.isProblem() || c.link || c.bracket)
	styleCache.styles[c] = s
	return s
}

func (c cell) background() lipgloss.TerminalColor {
	switch {
	case c.sel:
		return theme.SelBg
	case c.match:
		return theme.MatchBg
	case c.line:
		return theme.CursorRow
	default:
		return lipgloss.NoColor{}
	}
}

func (s Severity) isProblem() bool { return s == SevError || s == SevWarning }

func (m *Model) View(focused bool) string {
	b := m.Buf
	m.highlighter.update(b.String, b.Lines, b.Version)
	lines := make([]string, m.h)
	rows := m.visibleRows()
	var brackets bracketPair
	paired := focused && m.bracketPair(&brackets)
	for y := range lines {
		lines[y] = m.emptyRow()
		if y < len(rows) {
			lines[y] = m.gutter(rows[y]) + m.renderLine(rows[y], focused, brackets, paired)
		}
	}
	return strings.Join(lines, "\n")
}

type bracketPair struct{ anchor, match buffer.Pos }

// bracketPair finds the pair to underline for the cursor, mirroring the
// buffer's rule that a cursor just past a bracket points back at it.
func (m *Model) bracketPair(pair *bracketPair) bool {
	p := m.Buf.Clamp(m.Buf.Cursor)
	line := m.Buf.Lines[p.Row]
	if (p.Col >= len(line) || !strings.ContainsRune("()[]{}", line[p.Col])) && p.Col > 0 {
		p = buffer.Pos{Row: p.Row, Col: p.Col - 1}
	}
	match, ok := m.Buf.MatchBracket(p)
	*pair = bracketPair{p, match}
	return ok
}

// ruleWidth is the space, rule and space between the line number and the code.
const ruleWidth = 3

func (m *Model) rule() string {
	return " " + lipgloss.NewStyle().Foreground(theme.Border).Render(icons.UI().GutterRule) + " "
}

func (m *Model) emptyRow() string {
	return theme.Gutter.Render(fmt.Sprintf("%*s", m.GutterWidth()-ruleWidth, "~")) + m.rule()
}

func (m *Model) gutter(vr visualRow) string {
	if vr.continued {
		return strings.Repeat(" ", m.GutterWidth()-ruleWidth) + m.rule()
	}
	number := theme.Gutter
	if vr.row == m.Buf.Cursor.Row {
		number = theme.GutterActive
	}
	number = theme.GitLineNumber(m.GitLines[vr.row].String(), number)
	shown := number.Render(fmt.Sprintf("%*d", m.lineDigits(), vr.row+1))
	if !m.settings.LineNumbers {
		shown = strings.Repeat(" ", m.lineDigits())
	}
	return " " + m.marker(vr.row) + " " + shown + m.rule()
}

var Problems = []Severity{SevError, SevWarning}

type ProblemCount struct {
	Errors, Warnings int
}

func (p ProblemCount) Of(s Severity) int {
	switch s {
	case SevError:
		return p.Errors
	case SevWarning:
		return p.Warnings
	}
	return 0
}

func (p ProblemCount) Worst() Severity {
	for _, s := range Problems {
		if p.Of(s) > 0 {
			return s
		}
	}
	return 0
}

func CountProblems(severities []Severity) ProblemCount {
	var count ProblemCount
	for _, s := range severities {
		switch s {
		case SevError:
			count.Errors++
		case SevWarning:
			count.Warnings++
		}
	}
	return count
}

func (m *Model) ProblemCount() ProblemCount {
	severities := make([]Severity, len(m.Diags))
	for i, d := range m.Diags {
		severities[i] = d.Severity
	}
	return CountProblems(severities)
}

func (s Severity) Glyph() string {
	if s == SevError {
		return icons.UI().Errors
	}
	return icons.UI().Warnings
}

func SeverityStyle(s Severity) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(s.Color())
}

func (s Severity) Color() lipgloss.Color {
	switch s {
	case SevError:
		return theme.ErrorFg
	case SevWarning:
		return theme.WarnFg
	case SevInfo:
		return theme.Accent
	default:
		return theme.Muted
	}
}

func (m *Model) marker(row int) string {
	d, ok := m.DiagAt(row)
	if !ok {
		return strings.Repeat(" ", markerWidth)
	}
	mark := SeverityStyle(d.Severity).Render(icons.UI().Problem)
	if count := m.problemsOnRow(row); count > 0 {
		mark = ui.Count(d.Severity.Glyph(), countLabel(count), d.Severity.Color(), lipgloss.NewStyle())
	}
	return strings.Repeat(" ", max(0, markerWidth-lipgloss.Width(mark))) + mark
}

func countLabel(count int) string {
	if count > maxMarkedCount {
		return markerOverflow
	}
	return fmt.Sprint(count)
}

func (m *Model) problemsOnRow(row int) int {
	count := 0
	for _, d := range m.Diags {
		if d.Row == row && d.Severity.isProblem() {
			count++
		}
	}
	return count
}

func (m *Model) DiagAt(row int) (Diag, bool) {
	var best Diag
	for _, d := range m.Diags {
		if d.Row == row && (best.Severity == 0 || d.Severity < best.Severity) {
			best = d
		}
	}
	return best, best.Severity != 0
}

func (m *Model) ProblemsAt(p buffer.Pos) []Diag {
	var found []Diag
	for _, d := range m.Diags {
		if d.Row == p.Row && p.Col >= d.Start && p.Col < max(d.End, d.Start+1) {
			found = append(found, d)
		}
	}
	return found
}

func (m *Model) diagMask(row int) map[int]Severity {
	mask := map[int]Severity{}
	for _, d := range m.Diags {
		if d.Row != row {
			continue
		}
		for c := d.Start; c < max(d.End, d.Start+1); c++ {
			if cur, ok := mask[c]; !ok || d.Severity < cur {
				mask[c] = d.Severity
			}
		}
	}
	return mask
}

func (m *Model) matchMask(vr visualRow) map[int]bool {
	mask := map[int]bool{}
	for _, s := range m.Buf.MatchSpans(vr.row, m.Query, vr.start, vr.end) {
		for i := s[0]; i < s[1]; i++ {
			mask[i] = true
		}
	}
	return mask
}

type lineCtx struct {
	m               *Model
	row             int
	selA, selZ      buffer.Pos
	hasSel, focused bool
	curRow          bool
	matches         map[int]bool
	diags           map[int]Severity
	brackets        bracketPair
	hasBracket      bool
}

func (m *Model) lineCtx(vr visualRow, focused bool, brackets bracketPair, hasBracket bool) lineCtx {
	a, z, ok := m.Buf.Selection()
	row := vr.row
	return lineCtx{m, row, a, z, ok, focused, focused && row == m.Buf.Cursor.Row, m.matchMask(vr), m.diagMask(row), brackets, hasBracket}
}

func (l lineCtx) cellAt(col int) cell {
	p := buffer.Pos{Row: l.row, Col: col}
	return cell{
		fg:      l.m.highlighter.color(l.row, col),
		sel:     l.hasSel && !p.Less(l.selA) && p.Less(l.selZ),
		match:   l.matches[col],
		cur:     l.focused && p == l.m.Buf.Cursor,
		line:    l.curRow,
		diag:    l.diags[col],
		link:    l.m.link.on && !p.Less(l.m.link.start) && p.Less(l.m.link.end),
		bracket: l.hasBracket && (p == l.brackets.anchor || p == l.brackets.match),
	}
}

func (m *Model) renderLine(vr visualRow, focused bool, brackets bracketPair, hasBracket bool) string {
	ctx := m.lineCtx(vr, focused, brackets, hasBracket)
	ghost := m.ghostOn(vr, ctx)
	var runs styledRuns
	for _, sc := range m.cells(vr) {
		c, text := ctx.cellAt(sc.col), ""
		switch {
		case len(ghost) > 0 && c.cur:
			c.fg, text, ghost = theme.Muted, string(ghost[0]), ghost[1:]
		case c.cur && sc.r == '\t':
			runs.add(c, " ", 1)
			c.cur, text, sc.width = false, strings.Repeat(" ", sc.width-1), sc.width-1
		default:
			text = glyph(sc.r, sc.width, c.cur)
		}
		runs.add(c, text, sc.width)
	}
	if rest := ansi.Truncate(string(ghost), m.textWidth()-runs.width, ""); rest != "" {
		runs.add(cell{fg: theme.Muted, line: ctx.curRow}, rest, lipgloss.Width(rest))
	}
	if ctx.curRow {
		runs.add(cell{line: true}, strings.Repeat(" ", max(0, m.textWidth()-runs.width)), 0)
	}
	return runs.String()
}

func (m *Model) ghostOn(vr visualRow, ctx lineCtx) []rune {
	line := m.Buf.Lines[vr.row]
	if !ctx.curRow || ctx.hasSel || vr.end != len(line) || m.Buf.Cursor.Col != len(line) {
		return nil
	}
	return []rune(m.Ghost)
}

type screenCell struct {
	col   int
	r     rune
	width int
}

func (m *Model) cells(vr visualRow) []screenCell {
	line := m.Buf.Lines[vr.row]
	var cells []screenCell
	x := 0
	for col := vr.start; col < vr.end; col++ {
		w := m.cellWidth(line[col], x)
		cells = append(cells, screenCell{col, line[col], w})
		x += w
	}
	if vr.end == len(line) && x < m.textWidth() {
		cells = append(cells, screenCell{vr.end, ' ', 1})
	}
	return cells
}

type styledRuns struct {
	out, run strings.Builder
	style    cell
	width    int
}

func (r *styledRuns) add(c cell, text string, width int) {
	if c != r.style {
		r.flush()
		r.style = c
	}
	r.run.WriteString(text)
	r.width += width
}

func (r *styledRuns) flush() {
	r.out.WriteString(r.style.style().Render(r.run.String()))
	r.run.Reset()
}

func (r *styledRuns) String() string {
	r.flush()
	return r.out.String()
}

func glyph(r rune, width int, underCursor bool) string {
	switch {
	case r == '\t':
		return strings.Repeat(" ", width)
	case r == '\r' && underCursor:
		return " "
	case r == '\r':
		return ""
	default:
		return string(r)
	}
}

func (m *Model) GoTo(p buffer.Pos) {
	m.Buf.MoveTo(p, false)
	m.follow()
}

func (m *Model) SetKeymap(keymap map[string]string) { m.keymap = keymap }

func (m *Model) ApplySettings(s config.Settings) {
	m.settings, m.left, m.top = s, 0, vpos{row: m.top.row}
	m.highlighter.Close()
	m.highlighter = newHighlighter(m.Path, s.SyntaxTheme)
}

// Close releases the resources held by the highlighter.
func (m *Model) Close() { m.highlighter.Close() }

func (m *Model) Language() string { return m.highlighter.language() }

// Highlight starts colouring a large file in the background once its text has changed.
func (m *Model) Highlight() tea.Cmd {
	return m.highlighter.background(m.Buf.String, m.Buf.Lines, m.Buf.Version)
}

// SyntaxTheme names the chroma style colouring previews and chroma-only files;
// "auto" keeps the theme's own scheme.
func (m *Model) SyntaxTheme() string {
	if s := m.settings.SyntaxTheme; s != "" && s != autoSyntaxTheme {
		return s
	}
	return theme.StyleName()
}

func (m *Model) problems() []Diag {
	diags := slices.DeleteFunc(slices.Clone(m.Diags), func(d Diag) bool { return !d.Severity.isProblem() })
	slices.SortFunc(diags, func(a, b Diag) int { return cmp.Or(cmp.Compare(a.Row, b.Row), cmp.Compare(a.Start, b.Start)) })
	return diags
}

func (m *Model) ProblemPosition(severity Severity) (index, total int) {
	for _, d := range m.problems() {
		if d.Severity != severity {
			continue
		}
		total++
		if index == 0 && slices.Contains(m.ProblemsAt(m.Buf.Cursor), d) {
			index = total
		}
	}
	return index, total
}

func (m *Model) NextDiagnostic() { m.nextIn(m.problems()) }

func (m *Model) PrevDiagnostic() { m.prevIn(m.problems()) }

func (m *Model) NextOf(severity Severity) {
	m.nextIn(slices.DeleteFunc(m.problems(), func(d Diag) bool { return d.Severity != severity }))
}

func (m *Model) nextIn(diags []Diag) {
	for _, d := range diags {
		if p := (buffer.Pos{Row: d.Row, Col: d.Start}); m.Buf.Cursor.Less(p) {
			m.GoTo(p)
			return
		}
	}
	if len(diags) > 0 {
		m.GoTo(buffer.Pos{Row: diags[0].Row, Col: diags[0].Start})
	}
}

func (m *Model) prevIn(diags []Diag) {
	for i := len(diags) - 1; i >= 0; i-- {
		if p := (buffer.Pos{Row: diags[i].Row, Col: diags[i].Start}); p.Less(m.Buf.Cursor) {
			m.GoTo(p)
			return
		}
	}
	if len(diags) > 0 {
		last := diags[len(diags)-1]
		m.GoTo(buffer.Pos{Row: last.Row, Col: last.Start})
	}
}

func (m *Model) Dragging() bool { return m.dragging }

type clickCounter struct {
	pos   buffer.Pos
	at    time.Time
	count int
}

func (c *clickCounter) register(p buffer.Pos, at time.Time, window time.Duration) int {
	isRepeat := p == c.pos && at.Sub(c.at) < window
	if !isRepeat {
		c.count = 0
	}
	c.count = c.count%3 + 1
	c.pos, c.at = p, at
	return c.count
}

func (m *Model) press(p buffer.Pos, extend bool) {
	m.dragging = true
	switch m.clicks.register(p, m.now(), m.settings.MultiClick()) {
	case 2:
		m.Buf.Select(m.Buf.WordBounds(p))
	case 3:
		m.Buf.Select(m.Buf.LineBounds(p.Row))
	default:
		m.placeCursor(p, extend)
	}
}

func (m *Model) placeCursor(p buffer.Pos, extend bool) {
	m.Buf.MoveTo(p, extend)
	if !extend {
		m.Buf.Select(p, p)
	}
}

const unsavedMarker = "+"

func UnsavedMark(dirty bool) string {
	if dirty {
		return unsavedMarker
	}
	return ""
}

func (m *Model) ScopeAtCursor() (Scope, bool) {
	row := m.Buf.Cursor.Row
	var innermost Scope
	found := false
	for _, s := range m.Scopes {
		if s.FirstRow <= row && row <= s.LastRow && (!found || s.LastRow-s.FirstRow <= innermost.LastRow-innermost.FirstRow) {
			innermost, found = s, true
		}
	}
	return innermost, found
}

func IsIdentifierRune(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (m *Model) WordBeforeCursor() (buffer.Pos, string) {
	c := m.Buf.Cursor
	line := m.Buf.Lines[c.Row]
	start := c.Col
	for start > 0 && IsIdentifierRune(line[start-1]) {
		start--
	}
	return buffer.Pos{Row: c.Row, Col: start}, string(line[start:c.Col])
}

package settings

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const (
	PageWidth  = 72
	columnGap  = 3
	sideMargin = 1
)

type line struct {
	text  string
	row   int
	value bool
}

type anchor struct{ x, y int }

type area struct {
	x0, x1, y int
	run       func() bool
}

func fit(s string, width int) string {
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}

func (p *Panel) View(width, height int, focused bool) string {
	width = min(width, PageWidth)
	p.lines = p.layout(width, focused)
	p.scrollToSelection(height)
	p.areas, p.anchors = nil, map[int]anchor{}
	out := make([]string, height)
	for y := range out {
		out[y] = strings.Repeat(" ", width)
		if i := p.top + y; i < len(p.lines) {
			out[y] = fit(p.lines[i].text, width)
			p.addAreas(p.lines[i], y, width)
		}
	}
	if a, shown := p.anchors[p.dropdownRow()]; shown && p.dropdown != nil {
		p.placeDropdown(max(0, min(a.x, width-p.dropdown.menu.Width())), a.y+1, height)
	}
	return strings.Join(out, "\n")
}

func (p *Panel) SectionsView(width, height int) string {
	out := make([]string, height)
	for y := range out {
		if y < len(p.schema.Categories) {
			style := lipgloss.NewStyle().Foreground(theme.Fg)
			if y == p.section() {
				style = style.Foreground(theme.Accent).Bold(true)
			}
			category := p.schema.Categories[y]
			out[y] = style.Render(fit(category.Name, width))
		}
	}
	return strings.Join(out, "\n")
}

type layout struct {
	p          *Panel
	width      int
	focused    bool
	lines      []line
	headerSize int
	afterGroup bool
}

func (p *Panel) layout(width int, focused bool) []line {
	category := p.schema.Categories[p.section()]
	title := " " + icons.Leading(category.Icon, lipgloss.NoColor{}) + muted(category.Name)
	l := &layout{p: p, width: width, focused: focused, lines: []line{{title, -1, false}, {"", -1, false}}}
	l.headerSize = len(l.lines)
	for i, r := range p.rows() {
		if r.section == p.section() {
			l.add(i, r)
		}
	}
	if category.Preview && p.preview != nil {
		l.lines = append(l.lines, p.previewLines(width)...)
	}
	return l.lines
}

func (l *layout) add(i int, r row) {
	switch r.kind {
	case rowGroup:
		l.group(r)
	case rowSetting:
		l.setting(i, r)
	case rowBinding:
		l.binding(i, r)
	}
}

func (l *layout) started() bool { return len(l.lines) > l.headerSize }

func (l *layout) group(r row) {
	if l.started() {
		l.lines = append(l.lines, blankLines(groupGap)...)
	}
	l.lines = append(l.lines, line{muted(" " + r.title), -1, false})
	l.lines = append(l.lines, blankLines(itemGap)...)
	l.afterGroup = true
}

func (l *layout) setting(i int, r row) {
	if l.started() {
		l.lines = append(l.lines, l.p.rule(l.width))
	}
	l.lines = append(l.lines, l.p.settingBlock(i, r, l.width, l.p.valueColumn(r.section), l.focused)...)
}

func (l *layout) binding(i int, r row) {
	if !l.afterGroup {
		l.lines = append(l.lines, l.p.rule(l.width))
	}
	l.afterGroup = false
	l.lines = append(l.lines, line{l.p.bindingText(i, r, l.width, l.focused), i, isClickBinding(r.binding)})
	for _, text := range wrap(l.p.note(i, r), l.width-sideMargin) {
		l.lines = append(l.lines, line{muted(strings.Repeat(" ", sideMargin) + text), -1, false})
	}
}

const previewTitle = "Preview"

func (p *Panel) previewLines(width int) []line {
	margin := strings.Repeat(" ", sideMargin)
	lines := blankLines(itemGap)
	lines = append(lines, p.rule(width))
	lines = append(lines, blankLines(itemGap)...)
	lines = append(lines, line{margin + muted(previewTitle), -1, false})
	lines = append(lines, blankLines(itemGap)...)
	for _, text := range strings.Split(p.preview(width-2*sideMargin), "\n") {
		lines = append(lines, line{margin + text, -1, false})
	}
	return lines
}

func muted(s string) string { return lipgloss.NewStyle().Foreground(theme.Muted).Render(s) }

func (p *Panel) note(i int, r row) string {
	switch {
	case r.kind == rowSetting:
		return r.item.Description
	case i != p.selected:
		return ""
	case p.recording:
		return "Press the new key, or esc to cancel"
	case p.message != "":
		return p.message
	case isClickBinding(r.binding):
		return "Modifier held while clicking"
	default:
		return "Press enter or click to set a new key"
	}
}

func (p *Panel) rowStyle(i int, focused bool) lipgloss.Style {
	switch {
	case i == p.selected && focused:
		return lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	case i == p.selected:
		return lipgloss.NewStyle().Foreground(theme.Accent)
	default:
		return lipgloss.NewStyle().Foreground(theme.Fg)
	}
}

const (
	itemGap  = 1
	groupGap = 2
)

func (p *Panel) rule(width int) line {
	text := strings.Repeat(" ", sideMargin) + strings.Repeat(icons.UI().Rule, width-2*sideMargin)
	return line{lipgloss.NewStyle().Foreground(theme.Border).Render(text), -1, false}
}

func blankLines(count int) []line {
	blank := make([]line, count)
	for i := range blank {
		blank[i] = line{"", -1, false}
	}
	return blank
}

func wrap(text string, width int) []string {
	if text == "" {
		return nil
	}
	return strings.Split(ansi.Wordwrap(text, width, ""), "\n")
}

func (p *Panel) valueColumn(section int) int {
	widest := 0
	for _, r := range p.rows() {
		if r.section == section && r.kind == rowSetting {
			widest = max(widest, p.widestValue(r.item))
		}
	}
	return widest
}

const minTextColumn = 32

func (p *Panel) settingBlock(i int, r row, width, valueWidth int, focused bool) []line {
	style := p.rowStyle(i, focused)
	textWidth := width - 2*sideMargin - columnGap - valueWidth
	if textWidth < minTextColumn {
		return p.stackedBlock(i, r, width, style)
	}
	texts := []string{style.Render(r.item.Label)}
	for _, text := range wrap(r.item.Description, textWidth) {
		texts = append(texts, muted(text))
	}
	center := (len(texts) - 1) / 2
	margin := strings.Repeat(" ", sideMargin)
	block := make([]line, len(texts))
	for k, text := range texts {
		value := strings.Repeat(" ", valueWidth)
		if k == center {
			label := p.valueLabel(r.item)
			value = strings.Repeat(" ", valueWidth-lipgloss.Width(label)) + style.Render(label)
		}
		block[k] = line{margin + fit(text, textWidth) + strings.Repeat(" ", columnGap) + value + margin, i, k == center}
	}
	return block
}

func (p *Panel) stackedBlock(i int, r row, width int, style lipgloss.Style) []line {
	margin := strings.Repeat(" ", sideMargin)
	value := p.valueLabel(r.item)
	labelWidth := max(0, width-2*sideMargin-columnGap-lipgloss.Width(value))
	block := []line{{margin + style.Render(fit(r.item.Label, labelWidth)) + strings.Repeat(" ", columnGap) + style.Render(value) + margin, i, true}}
	for _, text := range wrap(r.item.Description, width-2*sideMargin) {
		block = append(block, line{margin + muted(text), i, false})
	}
	return block
}

func (p *Panel) bindingText(i int, r row, width int, focused bool) string {
	style := p.rowStyle(i, focused)
	keyStyle := lipgloss.NewStyle().Foreground(theme.Muted)
	if i == p.selected {
		keyStyle = style
	}
	value := p.bindingValue(r.binding)
	label := fit(ui.ActionLabel(r.binding.action), width-lipgloss.Width(value)-sideMargin-1)
	return strings.Repeat(" ", sideMargin) + style.Render(label) + " " + keyStyle.Render(value)
}

func (p *Panel) bindingValue(b binding) string {
	switch {
	case p.recording && b == p.rows()[p.selected].binding:
		return "…"
	case isClickBinding(b):
		return "‹ " + b.key + " ›"
	default:
		return ui.KeyLabel(b.key)
	}
}

func (p *Panel) scrollToSelection(height int) {
	if p.hasSelection() {
		p.top = min(max(p.top, p.lastLineOf(p.selected)-height+1), p.lineOf(p.selected))
	}
	p.top = max(0, min(p.top, len(p.lines)-height))
}

func (p *Panel) lineOf(row int) int {
	for i, l := range p.lines {
		if l.row == row {
			return i
		}
	}
	return 0
}

func (p *Panel) lastLineOf(row int) int {
	last := 0
	for i, l := range p.lines {
		if l.row == row {
			last = i
		}
	}
	return last
}

func (p *Panel) selectedLineIndex() int { return p.lineOf(p.selected) - p.top }

func (p *Panel) addAreas(l line, y, width int) {
	if l.row < 0 {
		return
	}
	p.areas = append(p.areas, area{0, width, y, p.rowAction(l.row)})
	if l.value {
		p.addValueAreas(l.row, y, width)
	}
}

func (p *Panel) rowAction(i int) func() bool {
	if p.role(p.rows()[i]) == roleKeyBinding {
		return func() bool { p.selected = i; return p.activate() }
	}
	return func() bool { p.selected = i; return false }
}

func (p *Panel) addValueAreas(i, y, width int) {
	r := p.rows()[i]
	end := width - sideMargin
	if r.kind == rowBinding {
		end = width
	}
	start := end - lipgloss.Width(p.rowValue(r))
	if p.role(r) == roleChoice {
		p.anchors[i] = anchor{start, y}
		p.areas = append(p.areas, area{start, end, y, func() bool { p.openDropdown(i); return false }})
		return
	}
	step := func(by int) func() bool { return func() bool { p.selected = i; return p.change(by) } }
	p.areas = append(p.areas, area{start, start + 1, y, step(-1)}, area{end - 1, end, y, step(1)})
}

func (p *Panel) rowValue(r row) string {
	if r.kind == rowSetting {
		return p.valueLabel(r.item)
	}
	return p.bindingValue(r.binding)
}

func (p *Panel) Dropdown() (view string, x, y int, open bool) {
	if _, shown := p.anchors[p.dropdownRow()]; !shown || p.dropdown == nil {
		return "", 0, 0, false
	}
	d := p.dropdown.menu
	return d.View(), d.X, d.Y, true
}

func (p *Panel) dropdownRow() int {
	if p.dropdown == nil {
		return noSelection
	}
	return p.dropdown.row
}

func (p *Panel) mouse(msg tea.MouseMsg) bool {
	if p.dropdown != nil {
		return p.dropdownInput(p.dropdown.menu.Mouse(msg))
	}
	switch {
	case msg.Button == tea.MouseButtonWheelUp:
		p.top = max(0, p.top-3)
	case msg.Button == tea.MouseButtonWheelDown:
		p.top += 3
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft:
		return p.clickAt(msg.X, msg.Y)
	}
	return false
}

func (p *Panel) ClickableAt(x, y int) bool {
	if p.dropdown != nil {
		return p.dropdown.menu.HasItemAt(x, y)
	}
	for _, a := range p.areas {
		if a.y == y && x >= a.x0 && x < a.x1 {
			return true
		}
	}
	return false
}

func (p *Panel) SectionCount() int { return len(p.schema.Categories) }

func (p *Panel) clickAt(x, y int) bool {
	for i := len(p.areas) - 1; i >= 0; i-- {
		if a := p.areas[i]; a.y == y && x >= a.x0 && x < a.x1 {
			return a.run()
		}
	}
	return false
}

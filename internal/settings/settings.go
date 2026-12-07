package settings

import (
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/config"
	"platypus/internal/icons"
)

type rowKind int

const (
	rowGroup rowKind = iota
	rowSetting
	rowBinding
)

type row struct {
	kind    rowKind
	section int
	title   string
	item    config.SettingItem
	binding binding
}

type Panel struct {
	schema     config.SettingsSchema
	original   config.Settings
	values     map[string]any
	keymap     config.Keymap
	choiceSets map[string][]any
	selected   int
	current    int
	top        int
	recording  bool
	closed     bool
	message    string
	dropdown   *dropdown
	anchors    map[int]anchor
	preview    func(width int) string
	areas      []area
	lines      []line
}

func New(cfg *config.Config, choiceSets map[string][]string) *Panel {
	p := &Panel{schema: cfg.Schema, original: cfg.Settings, keymap: copyKeymap(cfg.Keymap), choiceSets: map[string][]any{}}
	data, _ := json.Marshal(cfg.Settings)
	json.Unmarshal(data, &p.values)
	for name, set := range choiceSets {
		for _, choice := range set {
			p.choiceSets[name] = append(p.choiceSets[name], choice)
		}
	}
	p.selected = noSelection
	return p
}

func copyKeymap(k config.Keymap) config.Keymap {
	return config.Keymap{Global: maps.Clone(k.Global), Editor: maps.Clone(k.Editor), Tree: maps.Clone(k.Tree)}
}

func (p *Panel) SetPreview(render func(width int) string) { p.preview = render }

func (p *Panel) Closed() bool    { return p.closed }
func (p *Panel) close()          { p.closed = true }
func (p *Panel) Recording() bool { return p.recording }

func (p *Panel) Settings() config.Settings {
	result := p.original
	data, _ := json.Marshal(p.values)
	json.Unmarshal(data, &result)
	return result
}

func (p *Panel) Keymap() config.Keymap { return p.keymap }

func (p *Panel) rows() []row {
	var rows []row
	for section, category := range p.schema.Categories {
		if category.Keybindings {
			rows = append(rows, p.bindingRows(section)...)
			continue
		}
		for _, item := range category.Items {
			rows = append(rows, row{kind: rowSetting, section: section, item: item})
		}
	}
	return rows
}

func (p *Panel) bindingRows(section int) []row {
	var rows []row
	context := ""
	for _, b := range p.bindings() {
		if b.context != context {
			context = b.context
			rows = append(rows, row{kind: rowGroup, section: section, title: contextTitles[context]})
		}
		rows = append(rows, row{kind: rowBinding, section: section, binding: b})
	}
	return rows
}

const noSelection = -1

func (p *Panel) section() int { return p.current }

func (p *Panel) SelectSection(section int) {
	if section < 0 || section >= len(p.schema.Categories) {
		return
	}
	p.current, p.selected, p.top = section, noSelection, 0
}

func (p *Panel) hasSelection() bool { return p.selected != noSelection }

func (p *Panel) move(step int) {
	p.message = ""
	if p.hasSelection() {
		p.selected = p.nextSelectable(p.selected, step)
	} else {
		p.selected = p.edgeOf(p.current, step)
	}
	p.current = p.rows()[p.selected].section
}

func (p *Panel) edgeOf(section, step int) int {
	rows := p.rows()
	first, last := 0, len(rows)-1
	if step < 0 {
		first, last = last, first
	}
	for i := first; i != last+step; i += step {
		if rows[i].section == section && rows[i].kind != rowGroup {
			return i
		}
	}
	return p.nextSelectable(-1, 1)
}

var contextTitles = map[string]string{"global": "Global keys", "editor": "Editor keys", "tree": "Explorer keys"}

func (p *Panel) nextSelectable(from, step int) int {
	rows := p.rows()
	for i := from + step; i >= 0 && i < len(rows); i += step {
		if rows[i].kind != rowGroup {
			return i
		}
	}
	return max(0, from)
}

func (p *Panel) Update(msg tea.Msg) (changed bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return p.key(msg)
	case tea.MouseMsg:
		return p.mouse(msg)
	}
	return false
}

func (p *Panel) key(msg tea.KeyMsg) bool {
	switch {
	case p.recording:
		return p.record(msg.String())
	case p.dropdown != nil:
		return p.dropdownInput(p.dropdown.menu.Key(msg))
	}
	return p.navigate(msg.String())
}

var navigation = map[string]func(p *Panel){
	"esc":  (*Panel).close,
	"up":   func(p *Panel) { p.move(-1) },
	"down": func(p *Panel) { p.move(1) },
}

var edits = map[string]func(p *Panel) bool{
	"left":  func(p *Panel) bool { return p.change(-1) },
	"right": func(p *Panel) bool { return p.change(1) },
	" ":     (*Panel).activate,
	"enter": (*Panel).activate,
}

func (p *Panel) navigate(key string) bool {
	if move, ok := navigation[key]; ok {
		move(p)
		return false
	}
	edit, ok := edits[key]
	return ok && p.hasSelection() && edit(p)
}

type role int

const (
	roleGroup role = iota
	roleKeyBinding
	roleClickBinding
	roleToggle
	roleChoice
)

func (p *Panel) role(r row) role {
	switch {
	case r.kind == rowGroup:
		return roleGroup
	case r.kind == rowBinding && isClickBinding(r.binding):
		return roleClickBinding
	case r.kind == rowBinding:
		return roleKeyBinding
	case p.isToggle(r.item):
		return roleToggle
	default:
		return roleChoice
	}
}

func (p *Panel) activate() bool {
	switch r := p.rows()[p.selected]; p.role(r) {
	case roleClickBinding:
		return p.cycleModifier(r.binding, 1)
	case roleKeyBinding:
		p.recording = true
	case roleChoice:
		p.openDropdown(p.selected)
	case roleToggle:
		return p.change(1)
	}
	return false
}

func (p *Panel) change(step int) bool {
	switch r := p.rows()[p.selected]; p.role(r) {
	case roleClickBinding:
		return p.cycleModifier(r.binding, step)
	case roleToggle:
		p.values[r.item.Key] = !p.values[r.item.Key].(bool)
		return true
	case roleChoice:
		return p.stepChoice(r.item, step)
	}
	return false
}

func (p *Panel) stepChoice(item config.SettingItem, step int) bool {
	choices := p.choices(item)
	if len(choices) == 0 {
		return false
	}
	p.values[item.Key] = choices[(max(0, p.choiceIndex(item))+step+len(choices))%len(choices)]
	return true
}

func (p *Panel) choices(item config.SettingItem) []any {
	if set, named := p.choiceSets[item.ChoicesFrom]; named {
		return set
	}
	return item.Choices
}

func (p *Panel) choiceIndex(item config.SettingItem) int {
	current := fmt.Sprint(p.values[item.Key])
	for i, choice := range p.choices(item) {
		if fmt.Sprint(choice) == current {
			return i
		}
	}
	return noChoice
}

const noChoice = -1

func (p *Panel) isToggle(item config.SettingItem) bool {
	_, toggle := p.values[item.Key].(bool)
	return toggle
}

func (p *Panel) valueLabel(item config.SettingItem) string {
	if on, isToggle := p.values[item.Key].(bool); isToggle {
		return toggleLabel(on)
	}
	return dropdownLabel(p.choiceLabel(item))
}

func toggleLabel(on bool) string { return "‹ " + onOff[on] + " ›" }

func dropdownLabel(choice string) string { return choice + " " + icons.UI().Dropdown }

func (p *Panel) widestValue(item config.SettingItem) int {
	if p.isToggle(item) {
		return max(lipgloss.Width(toggleLabel(true)), lipgloss.Width(toggleLabel(false)))
	}
	widest := lipgloss.Width(p.valueLabel(item))
	for i := range p.choices(item) {
		widest = max(widest, lipgloss.Width(dropdownLabel(p.labelOf(item, i))))
	}
	return widest
}

func (p *Panel) choiceLabel(item config.SettingItem) string {
	if i := p.choiceIndex(item); i != noChoice {
		return p.labelOf(item, i)
	}
	return strings.TrimSpace(formatValue(p.values[item.Key]) + " " + item.Unit)
}

func (p *Panel) labelOf(item config.SettingItem, i int) string {
	if i < len(item.Labels) {
		return item.Labels[i]
	}
	choices := p.choices(item)
	if i >= len(choices) {
		return ""
	}
	return strings.TrimSpace(formatValue(choices[i]) + " " + item.Unit)
}

type Option struct {
	Label  string
	Key    string
	Value  any
	Toggle bool
	On     bool
}

const optionSeparator = ": "

func (p *Panel) Options() []Option {
	var options []Option
	for _, category := range p.schema.Categories {
		for _, item := range category.Items {
			options = append(options, p.optionsFor(item)...)
		}
	}
	return options
}

func (p *Panel) optionsFor(item config.SettingItem) []Option {
	if on, isToggle := p.values[item.Key].(bool); isToggle {
		return []Option{{Label: item.Label, Key: item.Key, Value: !on, Toggle: true, On: on}}
	}
	var options []Option
	for i, choice := range p.choices(item) {
		options = append(options, Option{Label: item.Label + optionSeparator + p.labelOf(item, i), Key: item.Key, Value: choice})
	}
	return options
}

var onOff = map[bool]string{true: "on", false: "off"}

func (p *Panel) With(key string, value any) config.Settings {
	p.values[key] = value
	return p.Settings()
}

func formatValue(v any) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

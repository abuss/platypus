package settings

import (
	"strconv"

	"platypus/config"
	"platypus/internal/menu"
)

const dropdownMinRows = 3

type dropdown struct {
	menu     *menu.Model
	row      int
	original any
	shown    int
}

func (p *Panel) openDropdown(i int) {
	r := p.rows()[i]
	choices := p.choices(r.item)
	items := make([]config.MenuItem, len(choices))
	for k := range choices {
		items[k] = config.MenuItem{Label: p.labelOf(r.item, k), Action: strconv.Itoa(k)}
	}
	m := menu.New(items, nil, 0, 0)
	m.SetCursor(p.choiceIndex(r.item))
	p.selected = i
	p.dropdown = &dropdown{menu: m, row: i, original: p.values[r.item.Key], shown: m.Cursor()}
}

func (p *Panel) Choosing() bool { return p.dropdown != nil }

func (p *Panel) dropdownInput(action string, done bool) bool {
	d := p.dropdown
	key := p.rows()[d.row].item.Key
	if !done {
		return p.previewChoice()
	}
	p.dropdown = nil
	if action == "" {
		changed := p.values[key] != d.original
		p.values[key] = d.original
		return changed
	}
	index, _ := strconv.Atoi(action)
	p.values[key] = p.choices(p.rows()[d.row].item)[index]
	return true
}

func (p *Panel) previewChoice() bool {
	d := p.dropdown
	if d.menu.Cursor() == d.shown || d.menu.Cursor() < 0 {
		return false
	}
	d.shown = d.menu.Cursor()
	r := p.rows()[d.row]
	p.values[r.item.Key] = p.choices(r.item)[d.shown]
	return true
}

func (p *Panel) placeDropdown(x, y, height int) {
	d := p.dropdown.menu
	d.X, d.Y = x, y
	d.SetMaxRows(max(dropdownMinRows, height-y-2))
}

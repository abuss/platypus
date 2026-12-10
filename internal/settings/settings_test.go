package settings

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/icons"
)

const panelWidth, panelHeight = PageWidth, 60

func open(t *testing.T) *Panel {
	t.Helper()
	p := New(config.Default(), map[string][]string{"syntaxThemes": {"auto", "dracula", "monokai"}})
	p.View(panelWidth, panelHeight, true)
	return p
}

func screen(p *Panel) []string {
	return strings.Split(ansi.Strip(p.View(panelWidth, panelHeight, true)), "\n")
}

func shows(p *Panel, text string) bool { return strings.Contains(strings.Join(screen(p), "\n"), text) }

func click(t *testing.T, p *Panel, text string) bool {
	t.Helper()
	for y, line := range screen(p) {
		if i := strings.Index(line, text); i >= 0 {
			x := len([]rune(line[:i]))
			return p.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
		}
	}
	t.Fatalf("%q not on screen:\n%s", text, strings.Join(screen(p), "\n"))
	return false
}

func press(p *Panel, keys ...tea.KeyMsg) (changed bool) {
	for _, k := range keys {
		changed = p.Update(k) || changed
		p.View(panelWidth, panelHeight, true)
	}
	return changed
}

func key(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }

func TestPageShowsOnlyTheSelectedSection(t *testing.T) {
	p := open(t)
	for _, want := range []string{"Appearance", "Syntax theme", dropdownLabel("auto")} {
		if !shows(p, want) {
			t.Errorf("missing %q", want)
		}
	}
	if shows(p, "Tab width") {
		t.Error("the Editor section should not show while Appearance is selected")
	}
	press(p, key(tea.KeyDown), key(tea.KeyDown))
	if !shows(p, "Tab width") || shows(p, "Syntax theme") {
		t.Fatal("moving past the last setting should turn to the next section")
	}
}

func TestSectionListSelectsASection(t *testing.T) {
	p := open(t)
	sections := ansi.Strip(p.SectionsView(panelWidth, 10))
	if !strings.Contains(sections, "Keybindings") || !strings.Contains(sections, "Updates") {
		t.Fatalf("sections:\n%s", sections)
	}
	p.SelectSection(len(p.schema.Categories) - 1)
	if !shows(p, "Global keys") || !shows(p, "Go to definition") {
		t.Fatal("keybindings section should list readable action names")
	}
}

func openKeybindings(t *testing.T) *Panel {
	t.Helper()
	p := open(t)
	p.SelectSection(len(p.schema.Categories) - 1)
	p.View(panelWidth, panelHeight, true)
	return p
}

func TestEverySettingShowsItsDescriptionWithARuleBetween(t *testing.T) {
	p := open(t)
	p.SelectSection(1)
	if !shows(p, "How many columns") || !shows(p, "How long the pointer") {
		t.Fatal("all descriptions should show without selecting")
	}
	lines := screen(p)
	hover := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Hover delay") })
	if !strings.Contains(lines[hover-1], icons.UI().Rule) || strings.TrimSpace(lines[hover-2]) == "" {
		t.Fatalf("settings should be separated by just a faint rule:\n%s", strings.Join(lines, "\n"))
	}
}

func TestRightArrowChangesTheValueImmediately(t *testing.T) {
	p := open(t)
	press(p, key(tea.KeyDown))
	if !press(p, key(tea.KeyRight)) || p.Settings().SyntaxTheme != "dracula" {
		t.Fatalf("syntax theme %q", p.Settings().SyntaxTheme)
	}
}

func TestToggleShowsOnOff(t *testing.T) {
	p := open(t)
	before := p.Settings().ShowHiddenFiles
	press(p, key(tea.KeyDown))
	for p.rows()[p.selected].item.Key != "showHiddenFiles" {
		press(p, key(tea.KeyDown))
	}
	press(p, key(tea.KeySpace))
	want := map[bool]string{true: "‹ on ›", false: "‹ off ›"}[!before]
	if p.Settings().ShowHiddenFiles == before || !strings.Contains(selectedLine(p), want) {
		t.Fatalf("toggle not flipped: %q", selectedLine(p))
	}
}

func selectedLine(p *Panel) string {
	for i, l := range p.lines {
		if l.row == p.selected && l.value {
			return screen(p)[i-p.top]
		}
	}
	return screen(p)[p.selectedLineIndex()]
}

func TestClickingToggleArrowsFlipsIt(t *testing.T) {
	p := open(t)
	p.SelectSection(3)
	p.View(panelWidth, panelHeight, true)
	before := p.Settings().ShowHiddenFiles
	if !click(t, p, "›") || p.Settings().ShowHiddenFiles == before {
		t.Fatal("› should flip the toggle")
	}
}

func TestChoiceOpensADropdownThatPreviewsLiveAndEscReverts(t *testing.T) {
	p := open(t)
	click(t, p, dropdownLabel("auto"))
	box, _, _, open := p.Dropdown()
	if !open || !strings.Contains(ansi.Strip(box), "dracula") || !strings.Contains(ansi.Strip(box), "monokai") {
		t.Fatalf("clicking the value should open its choices:\n%s", box)
	}
	if !press(p, key(tea.KeyDown)) || p.Settings().SyntaxTheme != "dracula" {
		t.Fatalf("moving through choices should apply them live, got %q", p.Settings().SyntaxTheme)
	}
	if !press(p, key(tea.KeyEsc)) || p.Settings().SyntaxTheme != "auto" || p.dropdown != nil || p.Closed() {
		t.Fatalf("esc should close the dropdown and restore, got %q", p.Settings().SyntaxTheme)
	}
	click(t, p, dropdownLabel("auto"))
	press(p, key(tea.KeyDown), key(tea.KeyEnter))
	if p.Settings().SyntaxTheme != "dracula" || p.dropdown != nil {
		t.Fatal("enter should keep the choice")
	}
}

func TestValueColumnDoesNotMoveWhenTheValueChanges(t *testing.T) {
	p := open(t)
	before := strings.Join(screen(p), "\n")
	p.values["syntaxTheme"] = "dracula"
	after := strings.Join(screen(p), "\n")
	descriptionAt := func(s string) int {
		for _, l := range strings.Split(s, "\n") {
			if i := strings.Index(l, "Color scheme used"); i >= 0 {
				return len(strings.TrimRight(l, " "))
			}
		}
		return -1
	}
	if descriptionAt(before) != descriptionAt(after) {
		t.Fatal("descriptions should not re-wrap when a value changes")
	}
}

func TestEscCloses(t *testing.T) {
	p := open(t)
	press(p, key(tea.KeyEsc))
	if !p.Closed() {
		t.Fatal("esc should close the panel")
	}
}

func TestSelectionScrollsIntoView(t *testing.T) {
	p := open(t)
	for range 40 {
		p.Update(key(tea.KeyDown))
	}
	lines := strings.Split(ansi.Strip(p.View(panelWidth, 8, true)), "\n")
	if len(lines) != 8 || p.selectedLineIndex() >= 8 {
		t.Fatalf("selected line %d not inside 8 rows", p.selectedLineIndex())
	}
}

func TestRecordingANewKeybinding(t *testing.T) {
	p := openKeybindings(t)
	click(t, p, "Go to definition")
	if !p.Recording() || !shows(p, "Press the new key") {
		t.Fatal("clicking a binding should start recording")
	}
	if !press(p, key(tea.KeyCtrlT)) {
		t.Fatal("recording should report a change")
	}
	global := p.Keymap().Global
	if global["ctrl+t"] != "goToDefinition" || global["ctrl+]"] != "" {
		t.Fatalf("global keymap %v", global)
	}
}

func TestClickBindingCyclesItsModifier(t *testing.T) {
	p := openKeybindings(t)
	for !strings.Contains(selectedLine(p), "ctrl+click") {
		press(p, key(tea.KeyDown))
	}
	if !press(p, key(tea.KeyRight)) || p.Keymap().Editor["alt+click"] != "goToDefinition" || p.Keymap().Editor["ctrl+click"] != "" {
		t.Fatalf("editor keymap %v", p.Keymap().Editor)
	}
}

func TestOptionsOfferEveryChoiceAndApplyThem(t *testing.T) {
	p := open(t)
	labels := map[string]Option{}
	for _, option := range p.Options() {
		labels[option.Label] = option
	}
	monokai, ok := labels["Syntax theme: monokai"]
	if !ok || labels["Tab width: 2"].Key != "tabWidth" || labels["Largest file to open: 16 MB"].Key != "maxFileBytes" {
		t.Fatalf("options %v", labels)
	}
	if p.With(monokai.Key, monokai.Value).SyntaxTheme != "monokai" {
		t.Fatal("applying an option should change the setting")
	}
}

func TestStatusBarLayoutChoicesApplyPresets(t *testing.T) {
	p := open(t)
	options := map[string]Option{}
	for _, option := range p.Options() {
		options[option.Label] = option
	}
	detailed, ok := options["Status bar: Detailed"]
	if !ok || detailed.Key != "statusBar" {
		t.Fatalf("the status bar should offer a Detailed preset, options: %v", options)
	}
	if got := p.With(detailed.Key, detailed.Value).StatusBar; got.Left == nil || !slices.Contains(got.Right, "clock") {
		t.Errorf("applying the Detailed preset should show the clock, got %+v", got)
	}
	p.SelectSection(4)
	if !shows(p, "Status bar") || !shows(p, "Quiet") {
		t.Errorf("the Layout section should offer the status bar and show its current preset")
	}
}

func TestValueSitsBesideItsLabelAndDescriptionBlock(t *testing.T) {
	p := open(t)
	p.SelectSection(1)
	lines := screen(p)
	label := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Hover delay") })
	descriptionEnd := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Double-click speed") }) - 2
	value := label + slices.IndexFunc(lines[label:], func(l string) bool { return strings.Contains(l, "400 ms") })
	if value < label || value > descriptionEnd {
		t.Fatalf("value row %d should be within the block %d..%d:\n%s", value, label, descriptionEnd, strings.Join(lines, "\n"))
	}
	valueColumn := len([]rune(lines[value][:strings.Index(lines[value], "400 ms")]))
	for _, l := range lines[label : descriptionEnd+1] {
		if text := strings.TrimRight(l, " "); len([]rune(text)) > valueColumn && !strings.Contains(l, "400 ms") {
			t.Fatalf("description runs under the value: %q", l)
		}
	}
}

func TestNothingIsSelectedUntilTheUserMoves(t *testing.T) {
	p := open(t)
	if p.hasSelection() || press(p, key(tea.KeyRight)) {
		t.Fatal("opening settings should not select or change anything")
	}
	p.SelectSection(1)
	if p.hasSelection() {
		t.Fatal("switching sections should not select an item")
	}
	press(p, key(tea.KeyDown))
	if !p.hasSelection() || p.rows()[p.selected].item.Key != "tabWidth" {
		t.Fatal("down should select the first item of the shown section")
	}
}

func TestKeybindingsAreSpacedAndAlignedWithTheirGroup(t *testing.T) {
	p := openKeybindings(t)
	lines := screen(p)
	group := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Global keys") })
	first := group + 1 + itemGap
	if strings.TrimSpace(lines[group+1]) != "" || !strings.Contains(lines[first+1], icons.UI().Rule) {
		t.Fatalf("expected a blank line under the group and a faint rule between keys:\n%s", strings.Join(lines[group:first+3], "\n"))
	}
	titleIndent := strings.Index(lines[group], "Global")
	itemIndent := len(lines[first]) - len(strings.TrimLeft(lines[first], " "))
	if itemIndent != titleIndent || strings.HasSuffix(lines[first], " ") {
		t.Fatalf("keys should align with their group title and end flush right: %q under %q", lines[first], lines[group])
	}
}

func TestSelectingASectionOutsideTheListIsIgnored(t *testing.T) {
	p := open(t)
	for _, section := range []int{-1, len(p.schema.Categories), len(p.schema.Categories) + 5} {
		p.SelectSection(section)
		p.View(panelWidth, panelHeight, true)
	}
	if p.section() != 0 {
		t.Fatalf("section %d", p.section())
	}
}

func TestNarrowPagesStackTheDescriptionUnderTheTitleAndValue(t *testing.T) {
	p := open(t)
	const narrow = 40
	lines := strings.Split(ansi.Strip(p.View(narrow, panelHeight, true)), "\n")
	title := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Syntax theme") })
	if !strings.Contains(lines[title], "auto") {
		t.Fatalf("value should share the title line when narrow: %q", lines[title])
	}
	if !strings.Contains(strings.Join(lines, "\n"), "Color scheme used to highlight") {
		t.Fatalf("description should wrap at full width:\n%s", strings.Join(lines, "\n"))
	}
}

func TestWheelScrollsThePage(t *testing.T) {
	p := openKeybindings(t)
	p.View(panelWidth, 10, true)
	p.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	p.View(panelWidth, 10, true)
	if p.top == 0 {
		t.Fatal("wheel down should scroll")
	}
	p.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress})
	p.View(panelWidth, 10, true)
	if p.top != 0 {
		t.Fatalf("wheel up should scroll back, top %d", p.top)
	}
}

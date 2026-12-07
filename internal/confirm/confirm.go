package confirm

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const (
	yesKey         = "y"
	noKey          = "n"
	buttonGap      = " "
	contentTop     = 2
	contentLeft    = 3
	maxTextWidth   = 72
	buttonsGapRows = 1
)

type Dialog struct {
	question, detail string
	choices          []config.MenuItem
	x, y             int
	hover            int
}

func New(question, detail string, choices []config.MenuItem) *Dialog {
	return &Dialog{question: question, detail: detail, choices: choices, hover: -1}
}

func (d *Dialog) Place(screenW, screenH int) {
	box := d.View()
	d.x = max(0, (screenW-lipgloss.Width(box))/2)
	d.y = max(0, (screenH-lipgloss.Height(box))/2)
}

func (d *Dialog) Position() (x, y int) { return d.x, d.y }

func (d *Dialog) Key(msg tea.KeyMsg) (action string, done bool) {
	if len(d.choices) == 0 {
		return "", false
	}
	switch msg.String() {
	case yesKey, "enter":
		return d.choices[0].Action, true
	case noKey, "esc":
		return "", true
	}
	return "", false
}

func (d *Dialog) Mouse(msg tea.MouseMsg) (action string, done bool) {
	d.hover = d.buttonAt(msg.X, msg.Y)
	if !ui.IsLeftClick(msg) || d.hover < 0 {
		return "", false
	}
	return d.choices[d.hover].Action, true
}

func (d *Dialog) text() []string {
	muted := lipgloss.NewStyle().Foreground(theme.Muted)
	return []string{wrap(d.question), muted.Render(wrap(d.detail))}
}

func wrap(s string) string { return ansi.Wrap(s, maxTextWidth, " ") }

func (d *Dialog) buttonsRow() int {
	return d.y + contentTop + lipgloss.Height(strings.Join(d.text(), "\n")) + buttonsGapRows
}

func (d *Dialog) buttonAt(x, y int) int {
	if y != d.buttonsRow() {
		return -1
	}
	for i, span := range d.buttonSpans() {
		if span.Contains(x) {
			return i
		}
	}
	return -1
}

func (d *Dialog) buttonSpans() []ui.Span {
	spans := make([]ui.Span, len(d.choices))
	x := d.x + contentLeft
	for i, choice := range d.choices {
		spans[i] = ui.Span{Start: x, End: x + lipgloss.Width(d.buttonStyle(i).Render(choice.Label))}
		x = spans[i].End + len(buttonGap)
	}
	return spans
}

func (d *Dialog) View() string {
	buttons := make([]string, len(d.choices))
	for i, choice := range d.choices {
		buttons[i] = d.buttonStyle(i).Render(choice.Label)
	}
	body := strings.Join(d.text(), "\n")
	if len(buttons) > 0 {
		body += strings.Repeat("\n", buttonsGapRows+1) + strings.Join(buttons, buttonGap)
	}
	return theme.Modal().Padding(1, 2).Render(body)
}

func (d *Dialog) buttonStyle(i int) lipgloss.Style {
	style := lipgloss.NewStyle().Foreground(theme.Muted)
	if i == 0 {
		style = lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	}
	if i == d.hover {
		style = style.Background(theme.SelBg)
	}
	return style.Padding(0, 1)
}

func (d *Dialog) HasButtonAt(x, y int) bool { return d.buttonAt(x, y) >= 0 }

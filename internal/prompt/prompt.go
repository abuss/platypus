package prompt

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/theme"
)

type Model struct {
	title string
	input textinput.Model
	done  bool
}

func New(title, initial string) *Model {
	input := textinput.New()
	input.Prompt = ""
	input.SetValue(initial)
	input.CursorEnd()
	input.Focus()
	return &Model{title: title, input: input}
}

func (p *Model) Done() bool { return p.done }

func (p *Model) Update(msg tea.Msg) (value string, submitted bool) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyEnter:
			p.done = true
			return p.input.Value(), true
		case tea.KeyEsc, tea.KeyCtrlC, tea.KeyCtrlG, tea.KeyCtrlQ:
			p.done = true
			return "", false
		}
	}
	p.input, _ = p.input.Update(msg)
	return "", false
}

func (p *Model) View(width int) string {
	return theme.Prompt.Width(width).MaxWidth(width).Render(" " + p.title + ": " + p.input.View())
}

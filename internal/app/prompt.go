package app

import (
	"platypus/internal/prompt"

	tea "github.com/charmbracelet/bubbletea"
)

// promptVisible reports whether a prompt (rename/command/etc.) is currently open.
func (m *Model) promptVisible() bool { return m.prompt != nil }

// openCommandPrompt opens the colon-command echo-line prompt.
func (m *Model) openCommandPrompt() tea.Cmd {
	m.prompt = prompt.New("", "")
	m.applyPrompt = func(_ string) tea.Cmd { return nil }
	return nil
}

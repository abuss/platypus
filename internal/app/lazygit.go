package app

import (
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/terminal"
)

// openLazygit starts the lazygit pane if not already running, then shows it.
// Returns a non-nil error when lazygit is not on PATH.
func (m *Model) openLazygit() error {
	if m.lazygitPane != nil {
		m.lazygitVisible = true
		m.lazygitCols, m.lazygitRows = 0, 0
		return nil
	}
	if _, err := exec.LookPath("lazygit"); err != nil {
		return err
	}
	cols := max(80, m.w)
	rows := max(10, m.bodyHeight())
	p, err := terminal.New("lazygit", m.tree.Root, cols, rows)
	if err != nil {
		return err
	}
	m.lazygitPane = p
	m.lazygitVisible = true
	m.lazygitCols, m.lazygitRows = 0, 0
	return nil
}

// closeLazygit kills the pane and hides the overlay.
func (m *Model) closeLazygit() {
	if m.lazygitPane != nil {
		m.lazygitPane.Close()
		m.lazygitPane = nil
	}
	m.lazygitVisible = false
}

// pumpLazygit reads output from the lazygit pane and auto-closes when it exits.
func (m *Model) pumpLazygit() {
	if m.lazygitPane == nil {
		return
	}
	_ = m.lazygitPane.Pump()
	if !m.lazygitPane.Alive() {
		m.lazygitPane = nil
		m.lazygitVisible = false
	}
}

func init() {
	// Override the no-op registered by the action-alias loop in input.go.
	commands["lazygit"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		if err := m.openLazygit(); err != nil {
			m.status = "lazygit: " + err.Error()
		}
		return nil
	}
}

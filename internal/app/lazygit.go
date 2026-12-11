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
	rows := max(10, m.h)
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

// paneOutputMsg wakes the app when a pane has produced output.
type paneOutputMsg struct{}

// pumpLazygit reads output from the lazygit pane, auto-closes when it exits,
// and returns a wake-up for output still on its way. Hidden lazygit keeps
// running and is pumped too, so its exit is noticed.
func (m *Model) pumpLazygit() tea.Cmd {
	if m.lazygitPane == nil {
		return nil
	}
	_ = m.lazygitPane.Pump()
	if !m.lazygitPane.Alive() {
		m.lazygitPane = nil
		m.lazygitVisible = false
		return nil
	}
	return wakeFor(m.lazygitPane)
}

// wakeFor completes when the pane writes output or dies, so panes repaint
// without waiting for the next user event.
func wakeFor(p *terminal.Pane) tea.Cmd {
	return func() tea.Msg {
		select {
		case <-p.Notify():
		case <-p.Done():
		}
		return paneOutputMsg{}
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

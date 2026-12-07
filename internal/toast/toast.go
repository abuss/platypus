package toast

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/theme"
)

const Lifetime = 2 * time.Second

type expiredMsg struct{ id int }

type Toast struct {
	text string
	id   int
	x, y int
}

func (t *Toast) Show(text string, x, y int) tea.Cmd {
	t.id++
	t.text, t.x, t.y = text, x, y
	id := t.id
	return tea.Tick(Lifetime, func(time.Time) tea.Msg { return expiredMsg{id} })
}

func (t *Toast) Update(msg tea.Msg) bool {
	expired, ok := msg.(expiredMsg)
	if ok && expired.id == t.id {
		t.text = ""
	}
	return ok
}

func (t *Toast) Visible() bool { return t.text != "" }

func (t *Toast) Anchor() (x, y int) { return t.x, t.y }

func (t *Toast) View() string {
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(theme.Border).
		Background(theme.PanelBg).Foreground(theme.Fg).Padding(0, 1).Render(t.text)
}

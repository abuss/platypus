package app

import (
	"fmt"
	"os"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
)

// defaultSuspend leaves the alternate screen, stops the process so the user
// gets a real shell, then re-enters the alternate screen on resume.
func defaultSuspend() {
	fmt.Fprint(os.Stdout, "\x1b[<u\x1b[?1049l")
	_ = syscall.Kill(os.Getpid(), syscall.SIGTSTP)
	fmt.Fprint(os.Stdout, "\x1b[?1049h\x1b[>9u")
}

func (m *Model) suspend() tea.Cmd {
	m.suspendFn()
	return func() tea.Msg { return tea.WindowSizeMsg{Width: m.w, Height: m.h} }
}

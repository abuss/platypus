package app

import (
	"fmt"
	"os"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
)

// suspendLeave pops the kitty keyboard protocol in case a child pushed it;
// suspendResume must not push one, because nothing decodes CSI-u input.
const (
	suspendLeave  = "\x1b[<u\x1b[?1049l"
	suspendResume = "\x1b[?1049h"
)

// defaultSuspend leaves the alternate screen, stops the process so the user
// gets a real shell, then re-enters the alternate screen on resume.
func defaultSuspend() {
	fmt.Fprint(os.Stdout, suspendLeave)
	_ = syscall.Kill(os.Getpid(), syscall.SIGTSTP)
	fmt.Fprint(os.Stdout, suspendResume)
}

func (m *Model) suspend() tea.Cmd {
	m.suspendFn()
	return func() tea.Msg { return tea.WindowSizeMsg{Width: m.w, Height: m.h} }
}

package langserver

import (
	"bytes"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/lsp"
)

func offerInstall(srv lsp.Server) tea.Cmd {
	if len(srv.Install) == 0 {
		return nil
	}
	return func() tea.Msg { return missingMsg{srv} }
}

func (s *Session) Install(srv lsp.Server) tea.Cmd {
	if len(srv.Install) == 0 {
		return nil
	}
	s.servers[srv.Key()] = server{status: installing}
	return tea.Batch(s.spinner.Tick, func() tea.Msg {
		out, err := exec.Command(srv.Install[0], srv.Install[1:]...).CombinedOutput()
		return installedMsg{srv, out, err}
	})
}

func (s *Session) installed(msg installedMsg) (tea.Cmd, Effect) {
	name := msg.srv.Cmd[0]
	if msg.err != nil {
		s.servers[msg.srv.Key()] = server{status: unavailable}
		return nil, Effect{Status: "installing " + name + " failed: " + lastLine(msg.out, msg.err)}
	}
	if _, err := lsp.Resolve(msg.srv.Root, name); err != nil {
		s.servers[msg.srv.Key()] = server{status: unavailable}
		return nil, Effect{Status: name + " installed, but it isn't on your PATH"}
	}
	return s.start(msg.srv), Effect{}
}

func lastLine(out []byte, err error) string {
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	if last := lines[len(lines)-1]; len(last) > 0 {
		return string(last)
	}
	return err.Error()
}

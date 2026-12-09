package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/confirm"
	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/langserver"
	"platypus/internal/lsp"
	"platypus/internal/media"
)

func (m *Model) updateLSP(msg tea.Msg) tea.Cmd {
	cmd, effect, _ := m.lsp.Update(msg, m.tabs.Editors, m.activeEditor())
	if _, diagnostics := msg.(langserver.DiagnosticsMsg); diagnostics {
		m.tree.SetProblems(m.lsp.Problems())
	}
	return tea.Batch(cmd, m.applyLSPEffect(effect))
}

func (m *Model) applyLSPEffect(effect langserver.Effect) tea.Cmd {
	if effect.Status != "" {
		m.status = effect.Status
	}
	if effect.Restarted != "" {
		return m.serverToast(icons.UI().Check + " " + restarted + effect.Restarted)
	}
	if effect.RestartFailed != "" {
		return m.serverToast(icons.UI().Errors + " " + restartFailed + effect.RestartFailed)
	}
	if effect.Symbols != nil {
		m.showSymbols(effect.Symbols)
	}
	if effect.Resolved != nil {
		if cmd := m.gotResolved(effect.Resolved); cmd != nil {
			return cmd
		}
	}
	if effect.Signature != nil {
		m.showSignature(effect.Signature)
	}
	if effect.Missing != nil {
		m.offerInstall(*effect.Missing)
	}
	if effect.Save != nil {
		return m.write(effect.Save)
	}
	if effect.Completions != nil {
		return m.showCompletions(effect.Completions)
	}
	return m.jumpTo(effect.Jump)
}

func (m *Model) offerInstall(srv lsp.Server) {
	if m.menu != nil || m.palette != nil || m.settings != nil {
		return
	}
	m.pendingInstall = srv
	question := fmt.Sprintf(installQuestion, srv.Cmd[0])
	m.confirm = confirm.New(question, strings.Join(srv.Install, " "), m.cfg.Menus.ConfirmInstall)
	m.confirm.Place(m.w, m.h)
}

const (
	installQuestion = "%s isn't installed. Install it now?"
	failedQuestion  = "%s couldn't start. Try again?"
)

func (m *Model) explainServer() tea.Cmd {
	e := m.activeEditor()
	if m.lsp.Running(e) {
		m.offerRestart(e)
		return nil
	}
	if cmd := m.lsp.Retry(e); cmd != nil {
		return cmd
	}
	srv, _ := lsp.ForPath(e.Path)
	if m.lsp.Missing(e) {
		m.offerInstall(srv)
	}
	if failure, failed := m.lsp.Failure(e); failed {
		m.confirm = confirm.New(fmt.Sprintf(failedQuestion, srv.Cmd[0]), failure, m.cfg.Menus.ServerFailed)
		m.confirm.Place(m.w, m.h)
		return nil
	}
	span, _ := m.statusBar.SpanOf("explainServer")
	return m.toast.Show(m.lsp.Name(e), span.Start, m.h-2)
}

const (
	restarting    = "Restarting "
	restarted     = "Restarted "
	restartFailed = "Couldn't restart "
)

// offerRestart opens a menu above the footer's LSP item, its items naming the running server.
func (m *Model) offerRestart(e *editor.Model) {
	var items []config.MenuItem
	for _, item := range m.cfg.Menus.ServerRunning {
		item.Label = icons.UI().Restart + " " + item.Label + " " + m.lsp.Name(e)
		items = append(items, item)
	}
	span, _ := m.statusBar.SpanOf("explainServer")
	m.openMenu(items, nil, "", span.Start, m.h)
}

func (m *Model) restartServer(e *editor.Model) tea.Cmd {
	return tea.Batch(m.lsp.Restart(e), m.serverToast(restarting+m.lsp.Name(e)))
}

func (m *Model) serverToast(text string) tea.Cmd {
	span, _ := m.statusBar.SpanOf("explainServer")
	return m.toast.Show(text, span.Start, m.h-2)
}

func (m *Model) confirmKey(msg tea.KeyMsg) tea.Cmd {
	return m.closeConfirmIfDone(m.confirm.Key(msg))
}

func (m *Model) confirmMouse(msg tea.MouseMsg) tea.Cmd {
	return m.closeConfirmIfDone(m.confirm.Mouse(msg))
}

func (m *Model) closeConfirmIfDone(action string, done bool) tea.Cmd {
	if !done {
		return nil
	}
	m.confirm = nil
	return m.runAction(action)
}

func (m *Model) installServer() tea.Cmd {
	srv := m.pendingInstall
	m.pendingInstall, m.status = lsp.Server{}, ""
	return m.lsp.Install(srv)
}

func (m *Model) jumpTo(target *lsp.Location) tea.Cmd {
	if target == nil {
		return nil
	}
	path := target.Path()
	cmd := m.Open(path)
	if e := m.activeEditor(); e != nil && e.Path == path {
		e.GoTo(langserver.JumpTarget(e, *target))
	}
	return cmd
}

func (m *Model) definition(e *editor.Model, p buffer.Pos) tea.Cmd {
	cmd, effect := m.lsp.Definition(e, p)
	return tea.Batch(cmd, m.applyLSPEffect(effect))
}

func (m *Model) hoverAt(e *editor.Model, p buffer.Pos, x, y int) tea.Cmd {
	return m.lsp.HoverAt(e, p, x, y, m.cfg.Settings.HoverDelay())
}

func (m *Model) hoverCursor() tea.Cmd {
	e := m.activeEditor()
	x, y := e.CursorScreen()
	return m.lsp.HoverNow(e, m.editorX()+x, editorTop+y)
}

func (m *Model) clearHover() { m.lsp.ClearHover() }

func (m *Model) Close() {
	if m.terminal != nil {
		m.terminal.Close()
	}
	if m.lazygitPane != nil {
		m.lazygitPane.Close()
		m.lazygitPane = nil
	}
	m.lsp.Close()
	m.watcher.Close()
	media.Cleanup()
}

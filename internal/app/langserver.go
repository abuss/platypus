package app

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/completion"
	"platypus/internal/confirm"
	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/langserver"
	"platypus/internal/lsp"
	"platypus/internal/media"
	"platypus/internal/palette"
)

func (m *Model) updateLSP(msg tea.Msg) tea.Cmd {
	cmd, effect, _ := m.lsp.Update(msg, m.tabs.Editors, m.activeEditor())
	if _, diagnostics := msg.(langserver.DiagnosticsMsg); diagnostics {
		m.tree.SetProblems(m.lsp.Problems())
		if e := m.activeEditor(); e != nil && m.pickerDiags != nil {
			m.showDiagnostics(e)
		}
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
	if effect.Actions != nil {
		m.showCodeActions(effect.Actions)
	}
	if effect.WorkspaceEdit != nil {
		return m.applyWorkspaceEdits(effect.WorkspaceEdit.Edits)
	}
	if effect.Workspace != nil {
		m.showWorkspaceSymbols(effect.Workspace)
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
	if e := m.activeEditor(); e != nil {
		jump := navJump{path: e.Path, from: e.Buf.Cursor}
		if a, z, sel := e.Buf.Selection(); sel {
			jump.hadSelection, jump.selectionStart, jump.selectionEnd = true, a, z
		}
		m.navStack = append(m.navStack, jump)
	}
	path := target.Path()
	cmd := m.Open(path)
	if e := m.activeEditor(); e != nil && e.Path == path {
		e.GoTo(langserver.JumpTarget(e, *target))
	}
	return cmd
}

// jumpBack returns to the location the last definition or symbol jump left.
func (m *Model) jumpBack() tea.Cmd {
	if len(m.navStack) == 0 {
		m.status = "nothing to jump back to"
		return nil
	}
	jump := m.navStack[len(m.navStack)-1]
	m.navStack = m.navStack[:len(m.navStack)-1]
	cmd := m.Open(jump.path)
	e := m.activeEditor()
	if e != nil && e.Path == jump.path {
		e.GoTo(jump.from)
		if jump.hadSelection {
			e.Buf.Select(jump.selectionStart, jump.selectionEnd)
		}
	}
	return cmd
}

func (m *Model) codeActions(e *editor.Model) tea.Cmd {
	cmd, effect := m.lsp.CodeActions(e)
	return tea.Batch(cmd, m.applyLSPEffect(effect))
}

func (m *Model) showCodeActions(found *langserver.Actions) {
	items := make([]lsp.CompletionItem, len(found.Items))
	for i, action := range found.Items {
		items[i] = lsp.CompletionItem{Label: action.Title, Kind: "action"}
	}
	if completion.New(items, "") == nil {
		m.status = "no code actions"
		return
	}
	m.pickerActions = found.Items
	m.openPicker(items)
}

// openPicker shows a completion-styled list whose Enter runs the chosen item,
// used for code actions and the diagnostics list.
func (m *Model) openPicker(items []lsp.CompletionItem) {
	m.completion, m.completionStart = completion.New(items, ""), m.activeEditor().Buf.Cursor
	if cmd := m.describeChosen(); cmd != nil {
		_ = cmd
	}
}

func (m *Model) choosePickerAction(label string) tea.Cmd {
	actions := m.pickerActions
	m.completion, m.pickerActions = nil, nil
	for _, action := range actions {
		if action.Title == label {
			if action.Edit == nil {
				return m.lsp.ResolveAction(m.activeEditor(), action)
			}
			return m.applyWorkspaceEdits(action.Edits())
		}
	}
	return nil
}

func (m *Model) showDiagnostics(e *editor.Model) tea.Cmd {
	items := make([]lsp.CompletionItem, len(e.Diags))
	for i, d := range e.Diags {
		items[i] = lsp.CompletionItem{Label: d.Message, Detail: fmt.Sprintf("%s:%d", filepath.Base(e.Path), d.Row+1), Kind: "diagnostic"}
	}
	if completion.New(items, "") == nil {
		m.status = "no diagnostics"
		return nil
	}
	m.pickerDiags = e.Diags
	m.openPicker(items)
	return nil
}

func (m *Model) chooseDiagnostic(label string) tea.Cmd {
	diags := m.pickerDiags
	m.completion, m.pickerDiags = nil, nil
	for _, d := range diags {
		if d.Message == label {
			e := m.activeEditor()
			e.GoTo(buffer.Pos{Row: d.Row, Col: d.Start})
			return nil
		}
	}
	return nil
}

func (m *Model) renameCursor(e *editor.Model) tea.Cmd {
	initial := ""
	if start, end, ok := e.Buf.WordAt(e.Buf.Cursor); ok {
		initial = e.Buf.Text(start, end)
	}
	m.ask("Rename", initial, func(value string) tea.Cmd {
		if value == "" {
			return nil
		}
		return m.lsp.Rename(e, value)
	})
	return nil
}

// applyWorkspaceEdits writes server-provided edits into open buffers, opening
// files that are not open yet, and saves them.
func (m *Model) applyWorkspaceEdits(edits map[string][]buffer.Edit) tea.Cmd {
	var saved []tea.Cmd
	for path, fileEdits := range edits {
		e, open := m.editorFor(path)
		if e == nil {
			continue
		}
		converted := make([]buffer.Edit, len(fileEdits))
		for i, ed := range fileEdits {
			converted[i] = buffer.Edit{
				From: buffer.Pos{Row: ed.From.Row, Col: e.Buf.RuneCol(ed.From.Row, ed.From.Col)},
				To:   buffer.Pos{Row: ed.To.Row, Col: e.Buf.RuneCol(ed.To.Row, ed.To.Col)},
				Text: ed.Text,
			}
		}
		e.Buf.ApplyEdits(converted)
		if !open {
			m.lsp.Sync(m.tabs.Editors)
		}
		if cmd := m.save(e); cmd != nil {
			saved = append(saved, cmd)
		}
	}
	return tea.Batch(saved...)
}

// editorFor returns the editor for path, opening it when needed.
func (m *Model) editorFor(path string) (*editor.Model, bool) {
	if i, open := m.tabs.Find(path); open {
		return m.tabs.Editors[i], true
	}
	m.Open(path)
	if i, open := m.tabs.Find(path); open {
		return m.tabs.Editors[i], false
	}
	return nil, false
}

// showWorkspaceSymbols merges the server's answer into the palette's "@" list,
// as long as the query it answered is still the one on screen.
func (m *Model) showWorkspaceSymbols(found *langserver.WorkspaceSymbols) {
	if m.palette == nil {
		return
	}
	entries := make([]palette.Entry, len(found.Items))
	for i, s := range found.Items {
		rel := s.Path
		if r, err := filepath.Rel(m.tree.Root, s.Path); err == nil {
			rel = r
		}
		entries[i] = palette.Entry{Label: s.Name, Hint: s.Kind, Path: rel, Line: s.Position.Line + 1, Col: s.Position.Character}
	}
	m.palette.SetWorkspaceSymbols(found.Query, entries)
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

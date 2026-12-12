package app

import (
	"path/filepath"
	"time"

	"platypus/internal/ui"
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/lsp"
)

type command func(m *Model, e *editor.Model, pending string) tea.Cmd

func withEditor(f func(m *Model, e *editor.Model) tea.Cmd) command {
	return func(m *Model, e *editor.Model, _ string) tea.Cmd {
		if e == nil {
			return nil
		}
		return f(m, e)
	}
}

var commands = map[string]command{
	"installServer":     func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.installServer() },
	"installUpdate":     func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.installUpdate() },
	"explainServer":     withEditor(func(m *Model, _ *editor.Model) tea.Cmd { return m.explainServer() }),
	"restartServer":     withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.restartServer(e) }),
	"quit":              func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.quit() },
	"saveAndQuit":       func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.saveAndQuit() },
	"quitWithoutSaving": func(*Model, *editor.Model, string) tea.Cmd { return tea.Quit },
	"externalChangeReload": func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		return m.externalChangeReload()
	},
	"keepMine": func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.keepMine() },
	"closeTab": func(m *Model, e *editor.Model, pending string) tea.Cmd {
		if e != nil {
			m.closeTab(m.tabs.Active, pending)
		}
		return nil
	},
	"save":       withEditor((*Model).save),
	"toggleTree": func(m *Model, _ *editor.Model, _ string) tea.Cmd { m.toggleTreeFocus(); return nil },
	"nextTab": withEditor(func(m *Model, _ *editor.Model) tea.Cmd {
		m.tabs.Active = (m.tabs.Active + 1) % len(m.tabs.Editors)
		return nil
	}),
	"find": withEditor(func(m *Model, e *editor.Model) tea.Cmd {
		m.focus = focusFind
		m.findBar.Open(e.Buf.SelectedText())
		e.Query = m.findBar.Query
		return nil
	}),
	"copy":             withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.copy(e, false); return nil }),
	"cut":              withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.copy(e, true); return nil }),
	"paste":            withEditor(func(m *Model, e *editor.Model) tea.Cmd { m.paste(e); return nil }),
	"hover":            withEditor(func(m *Model, _ *editor.Model) tea.Cmd { return m.hoverCursor() }),
	"settings":         func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.openSettings() },
	"help":             func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.showKeybindings() },
	"showDiff":         withEditor((*Model).showDiff),
	"nextDiagnostic":   withEditor(func(_ *Model, e *editor.Model) tea.Cmd { e.NextDiagnostic(); return nil }),
	"complete":         withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.openSuggestions(e) }),
	"nextError":        withEditor(func(_ *Model, e *editor.Model) tea.Cmd { e.NextOf(editor.SevError); return nil }),
	"nextWarning":      withEditor(func(_ *Model, e *editor.Model) tea.Cmd { e.NextOf(editor.SevWarning); return nil }),
	"toggleLineEnding": withEditor(func(_ *Model, e *editor.Model) tea.Cmd { e.Buf.SetCRLF(!e.Buf.UsesCRLF()); return nil }),
	"openFile":         func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.openPalette("") },
	"palette":          func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.openPalette(">") },
	"globalSearch":     func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.openGlobalSearch() },
	"goToLine":         withEditor(func(m *Model, _ *editor.Model) tea.Cmd { return m.openPalette(":") }),
	"togglePreview":    withEditor((*Model).togglePreview),
	"toggleComment":    withEditor((*Model).toggleComment),
	"copyBranch": func(m *Model, _ *editor.Model, _ string) tea.Cmd {
		return m.copyFromFooter(copiedBranch, m.gitBranch, "copyBranch")
	},
	"copyFilePath": withEditor(func(m *Model, e *editor.Model) tea.Cmd {
		return m.copyFromFooter(copiedRelativePath, m.rel(e.Path), "copyFilePath")
	}),
	"goToDefinition": withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.definition(e, e.Buf.Cursor) }),
	"codeAction":     withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.codeActions(e) }),
	"diagnostics":    withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.showDiagnostics(e) }),
	"rename":         withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.renameCursor(e) }),
	"prevDiagnostic": withEditor(func(_ *Model, e *editor.Model) tea.Cmd { e.PrevDiagnostic(); return nil }),
	"jump_back":      func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.jumpBack() },
}

func init() {
	// Registered separately to avoid init cycle (commandMode → openCommandPrompt → runColonCommand → commands).
	commands["commandMode"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.openCommandPrompt() }

	// REFERENCE-canonical aliases. These point to the same underlying function as the
	// existing camelCase names so old references continue to work.
	alias := func(canonical, existing string) {
		if f, ok := commands[existing]; ok {
			commands[canonical] = f
		}
	}
	alias("close_buffer", "closeTab")
	alias("next_buffer", "nextTab")
	alias("open_file", "openFile")
	alias("global_search", "globalSearch")
	alias("code_action", "codeAction")
	alias("goto_definition", "goToDefinition")
	alias("next_diagnostic", "nextDiagnostic")
	alias("prev_diagnostic", "prevDiagnostic")

	// recent_files opens the recent-files palette.
	commands["recent_files"] = func(m *Model, _ *editor.Model, _ string) tea.Cmd { return m.openRecentPalette() }
	// save_as opens a save-as prompt (reuses the ask mechanism).
	commands["save_as"] = withEditor(func(m *Model, e *editor.Model) tea.Cmd {
		m.ask("Save as", e.Path, func(path string) tea.Cmd { return m.saveAs(e, path) })
		return nil
	})
	// prev_buffer cycles backwards.
	commands["prev_buffer"] = withEditor(func(m *Model, _ *editor.Model) tea.Cmd {
		n := len(m.tabs.Editors)
		if n > 0 {
			m.tabs.Active = (m.tabs.Active + n - 1) % n
		}
		return nil
	})
	// Editor-action aliases: passed through runEditorAction → e.Run().
	for _, name := range []string{
		"undo", "redo", "select_all", "selectAll",
		"cursorUp", "cursorDown", "cursorLeft", "cursorRight",
		"selectUp", "selectDown", "selectLeft", "selectRight",
		"lineStart", "selectLineStart", "lineEnd", "selectLineEnd",
		"pageUp", "pageDown", "documentStart", "documentEnd",
		"selectPageUp", "selectPageDown",
		"format_document", "goto_definition",
		"next_diagnostic", "prev_diagnostic",
		"refresh_syntax", "restart_lsp",
	} {
		n := name // capture
		if _, already := commands[n]; !already {
			commands[n] = func(m *Model, e *editor.Model, _ string) tea.Cmd {
				if e != nil {
					e.Run(n)
				}
				return nil
			}
		}
	}
}

func (m *Model) toggleComment(e *editor.Model) tea.Cmd {
	if prefix, known := m.cfg.Languages.Comments[filepath.Ext(e.Path)]; known {
		e.Buf.ToggleComment(prefix)
	}
	return nil
}

func (m *Model) key(msg tea.KeyMsg) tea.Cmd {
	if m.keyDebug {
		m.status = msg.String()
	}
	if cmd, handled := m.modalKey(msg); handled {
		return cmd
	}
	return m.routeKey(msg)
}

func (m *Model) actionKey(msg tea.KeyMsg, e *editor.Model) tea.Cmd {
	if consumed, cmd := m.pendingAction(msg, e); consumed {
		return cmd
	}
	if action, bound := m.cfg.Keymap.Action[msg.String()]; bound {
		if command, ok := commands[action]; ok {
			m.completion, m.snippet = nil, nil
			return command(m, e, m.pending)
		}
	}
	return nil
}

var actionsOverSettings = map[string]bool{"settings": true, "quit": true, "palette": true}

func (m *Model) modalKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.completion != nil {
		if cmd, handled := m.completionKey(msg); handled {
			return cmd, true
		}
	}
	switch {
	case m.snippet != nil && m.snippetKey(msg):
		return nil, true
	case m.confirm != nil:
		return m.confirmKey(msg), true
	case m.menu != nil:
		return m.menuKey(msg), true
	case m.palette != nil:
		return m.paletteInput(msg), true
	case m.prompt != nil:
		return m.promptKey(msg), true
	case m.focus == focusFind:
		m.findKey(msg)
		return nil, true
	case m.settings != nil && m.settings.Recording():
		return m.updateSettings(msg), true
	default:
		return nil, false
	}
}

func (m *Model) focusedKey(msg tea.KeyMsg) tea.Cmd {
	switch {
	case m.settings != nil:
		return m.updateSettings(msg)
	case m.focus == focusTree:
		return m.treeKey(msg)
	case m.viewer(m.activeEditor()) != nil:
		return m.mediaKey(m.viewer(m.activeEditor()), msg)
	case m.preview(m.activeEditor()) != nil:
		m.previewKey(m.preview(m.activeEditor()), msg)
		return nil
	}
	e := m.activeEditor()
	e.Key(msg)
	return m.afterTyping(e, msg)
}

func (m *Model) takeConfirmation() string {
	pending := m.awaitingConfirmation
	m.awaitingConfirmation = ""
	return pending
}

func (m *Model) openIfFile(path string) tea.Cmd {
	if path == "" {
		return nil
	}
	return m.Open(path)
}

func (m *Model) treeKey(msg tea.KeyMsg) tea.Cmd {
	// Esc: first clears filter, second leaves tree (two-stage per REFERENCE).
	if msg.Type == tea.KeyEsc {
		if m.treeFilter != "" {
			m.treeFilter = ""
			m.tree.SetFilter("")
			return nil
		}
		// No buffer to hand focus to: Esc still enters action mode (REFERENCE).
		if m.activeEditor() == nil {
			m.Mode = ModeAction
			return nil
		}
		m.setFocus(focusEditor)
		return nil
	}
	action := m.cfg.Keymap.Tree[msg.String()]
	if action == "focusEditor" {
		m.setFocus(focusEditor)
		return nil
	}
	// REFERENCE: Backspace only edits the filter; an empty filter makes it a
	// no-op, so it can never reach the delete action.
	if msg.Type == tea.KeyBackspace {
		if runes := []rune(m.treeFilter); len(runes) > 0 {
			m.treeFilter = string(runes[:len(runes)-1])
			m.tree.SetFilter(m.treeFilter)
		}
		return nil
	}
	// Printable chars set the filter.
	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && !msg.Alt {
		m.treeFilter += string(msg.Runes)
		m.tree.SetFilter(m.treeFilter)
		return nil
	}
	if run, ok := explorerActions[action]; ok {
		return run(m, m.tree.CurrentPath())
	}
	return m.openIfFile(m.tree.Key(msg.String()))
}

func (m *Model) paste(e *editor.Model) {
	s, err := m.clip.ReadAll()
	if err != nil {
		m.status = "paste failed: " + err.Error()
		return
	}
	e.Buf.Insert(s)
}

func (m *Model) copy(ed *editor.Model, cut bool) {
	s := ed.Buf.SelectedText()
	if p := m.preview(ed); p != nil {
		s, cut = p.SelectedText(), false
	}
	if s == "" {
		return
	}
	if err := m.clip.WriteAll(s); err != nil {
		m.status = "copy failed: " + err.Error()
		return
	}
	if cut {
		ed.Buf.DeleteSelection()
	}
}

type region int

const (
	regionStatusBar region = iota
	regionMenuBar
	regionTree
	regionTabBar
	regionEditor
	regionTerminal
	regionEmpty
	regionGap
	regionEchoLine
)

func (m *Model) regionAt(x, y int) region {
	switch {
	case y == m.h-1:
		return regionEchoLine
	case y == m.h-2:
		return regionStatusBar
	case m.onGap(x, y):
		return regionGap
	case y < menuBarHeight:
		return m.topRegion(x)
	case y < bodyTop, y >= m.h-1-footerGap-1:
		return regionEmpty
	}
	return m.bodyRegion(x, y)
}

func (m *Model) onGap(x, y int) bool {
	return x >= m.sidebarWidth() && x < m.editorX() && y >= m.handleTop() && y < m.handleBottom()
}

func (m *Model) topRegion(x int) region {
	if x >= m.tabsX() {
		return regionTabBar
	}
	return regionMenuBar
}

func (m *Model) bodyRegion(x, y int) region {
	switch {
	case x < m.editorX():
		return regionTree
	case m.inTerminalPane(y):
		return regionTerminal
	case m.activeEditor() != nil:
		return regionEditor
	}
	return regionEmpty
}

// inTerminalPane reports whether the terminal pane paints the given point.
// The lazygit overlay covers the whole window, so the pane is off-screen then.
func (m *Model) inTerminalPane(y int) bool {
	if m.lazygitVisible {
		return false
	}
	bodyH := m.bodyHeight()
	paneH := m.terminalPaneHeight(bodyH)
	return paneH > 0 && y >= bodyTop+bodyH-paneH
}

func (m *Model) isDefinitionClick(msg tea.MouseMsg) bool {
	return ui.IsLeftClick(msg) && m.definitionModifierHeld(msg)
}

func (m *Model) definitionModifierHeld(msg tea.MouseMsg) bool {
	held := map[string]bool{"ctrl": msg.Ctrl, "alt": msg.Alt, "shift": msg.Shift}
	for key, action := range m.cfg.Keymap.Editor {
		if modifier, isClick := strings.CutSuffix(key, "+click"); isClick && action == "goToDefinition" && held[modifier] {
			return true
		}
	}
	return false
}

func (m *Model) showDefinitionLink(e *editor.Model, p buffer.Pos) {
	if _, hasServer := lsp.ForPath(e.Path); !hasServer {
		return
	}
	if start, end, ok := definitionTarget(e, p); ok {
		e.SetLink(start, end)
	}
}

func definitionTarget(e *editor.Model, p buffer.Pos) (start, end buffer.Pos, ok bool) {
	if start, end, isImport := importPathAt(e.Buf.Lines[p.Row], p); isImport {
		return start, end, true
	}
	return e.Buf.WordAt(p)
}

var importLine = regexp.MustCompile(`^\s*(import\b.*|[\w.]+\s+)?["'` + "`" + `]`)

func importPathAt(line []rune, p buffer.Pos) (start, end buffer.Pos, ok bool) {
	if !isImportLine(string(line)) {
		return p, p, false
	}
	return quotedAt(line, p)
}

func isImportLine(text string) bool {
	return importLine.MatchString(text) || strings.Contains(text, " from ")
}

func quotedAt(line []rune, p buffer.Pos) (start, end buffer.Pos, ok bool) {
	open := -1
	for i, r := range line {
		switch {
		case !strings.ContainsRune(`"'`+"`", r):
		case open < 0:
			open = i
		case r == line[open] && open < p.Col && p.Col < i:
			return buffer.Pos{Row: p.Row, Col: open + 1}, buffer.Pos{Row: p.Row, Col: i}, true
		case r == line[open]:
			open = -1
		}
	}
	return p, p, false
}

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	defer func() { m.pointer = m.pointerAt(msg.X, msg.Y) }()
	if ui.IsClick(msg) {
		m.completion, m.snippet, m.signature = nil, nil, nil
	}
	if cmd, handled := m.modalMouse(msg); handled {
		return cmd
	}
	pending := m.takePendingConfirmation(msg)
	m.tree.Hover, m.menuBar.Hover, m.gapHover, m.paletteButtonHover = -1, -1, false, false
	m.tabs.ClearHover()
	m.statusBar.ClearHover()
	where := m.regionAt(msg.X, msg.Y)
	if where != regionEditor {
		m.clearHover()
	}
	return m.routeMouse(where, msg, pending)
}

func (m *Model) modalMouse(msg tea.MouseMsg) (tea.Cmd, bool) {
	switch {
	case m.confirm != nil:
		return m.confirmMouse(msg), true
	case m.menu != nil && m.isMenuBarClick(msg):
		m.switchMenuBar(msg)
		return nil, true
	case m.menu != nil:
		return m.menuMouse(msg), true
	case m.palette != nil:
		return m.paletteInput(msg), true
	case m.settings != nil:
		return m.settingsModalMouse(msg), true
	case m.continueDrag(msg):
		return nil, true
	default:
		return nil, false
	}
}

func (m *Model) continueDrag(msg tea.MouseMsg) bool {
	e := m.activeEditor()
	switch {
	case ui.IsClick(msg):
		m.tabs.StopDrag()
		return false
	case m.tabs.Dragging():
		m.dragTab(msg)
		return true
	case m.sidebarDrag >= 0:
		m.dragSidebar(msg)
		return true
	case e != nil && e.Dragging():
		e.Mouse(m.local(msg))
		return true
	default:
		return false
	}
}

func (m *Model) takePendingConfirmation(msg tea.MouseMsg) string {
	if !ui.IsClick(msg) {
		return ""
	}
	return m.takeConfirmation()
}

func (m *Model) routeMouse(where region, msg tea.MouseMsg, pending string) tea.Cmd {
	switch where {
	case regionEchoLine:
		if m.focus == focusFind {
			m.findBarMouse(msg)
		}
		return nil
	case regionStatusBar:
		return m.statusBarMouse(msg)
	case regionMenuBar:
		return m.menuBarMouse(msg)
	case regionTree:
		return m.treeMouse(msg)
	case regionTabBar:
		m.tabMouse(msg, pending)
	case regionGap:
		m.gapHover = true
		m.startSidebarDrag(msg)
	case regionEditor:
		if m.viewer(m.activeEditor()) != nil {
			return nil
		}
		if p := m.preview(m.activeEditor()); p != nil {
			return m.previewMouse(p, msg)
		}
		return m.editorMouse(m.activeEditor(), msg)
	case regionTerminal:
		if ui.IsWheel(msg) {
			m.terminal.Scroll(-ui.WheelDelta(msg))
		}
	}
	return nil
}

func (m *Model) treeMouse(msg tea.MouseMsg) tea.Cmd {
	row := msg.Y - treeTop
	m.tree.Hover = m.tree.NodeAt(row)
	switch {
	case ui.IsWheel(msg):
		m.tree.Scroll(ui.WheelDelta(msg))
	case ui.IsClick(msg) && msg.Button == tea.MouseButtonRight:
		m.openExplorerMenu(msg)
	case ui.IsLeftClick(msg):
		m.setFocus(focusTree)
		node := m.tree.NodeAt(row)
		double := m.treeClicks.Register(node, time.Now(), m.cfg.Settings.MultiClick())
		if path := m.tree.Activate(node); path != "" {
			return m.open(path, !double)
		}
	}
	return nil
}

func (m *Model) editorMouse(e *editor.Model, msg tea.MouseMsg) tea.Cmd {
	local := m.local(msg)
	p, onText := e.TextPosAt(local.X, local.Y)
	e.ClearLink()
	switch {
	case ui.IsPointerMove(msg) && onText && m.definitionModifierHeld(msg):
		m.clearHover()
		m.showDefinitionLink(e, p)
	case ui.IsPointerMove(msg) && onText:
		return m.hoverAt(e, p, msg.X, msg.Y)
	case ui.IsPointerMove(msg):
		m.clearHover()
	case m.isDefinitionClick(msg) && onText:
		m.clearHover()
		return m.jumpToDefinitionFromClick(e, p)
	default:
		m.clearHover()
		e.Mouse(local)
		m.focusEditorOnClick(msg)
	}
	return nil
}

func (m *Model) focusEditorOnClick(msg tea.MouseMsg) {
	if ui.IsClick(msg) {
		m.setFocus(focusEditor)
	}
}

func (m *Model) jumpToDefinitionFromClick(e *editor.Model, p buffer.Pos) tea.Cmd {
	e.GoTo(p)
	m.setFocus(focusEditor)
	return m.definition(e, p)
}

func (m *Model) local(msg tea.MouseMsg) tea.MouseMsg {
	msg.X -= m.editorX()
	msg.Y -= editorTop
	return msg
}

func (m *Model) toggleTreeFocus() {
	m.sidebarVisible = !m.sidebarVisible
	if m.sidebarVisible {
		m.setFocus(focusTree)
	} else {
		m.setFocus(focusEditor)
	}
	m.resize()
}

func (m *Model) startSidebarDrag(msg tea.MouseMsg) {
	if ui.IsLeftClick(msg) {
		m.sidebarDrag = msg.X - m.sidebarWidth()
	}
}

func (m *Model) dragSidebar(msg tea.MouseMsg) {
	m.cfg.Settings.SidebarWidth = msg.X - m.sidebarDrag
	m.cfg.Settings.SidebarWidth = m.sidebarWidth()
	m.resize()
	if msg.Action == tea.MouseActionRelease {
		m.sidebarDrag = -1
		m.saveSettings(m.cfg.Settings)
	}
}

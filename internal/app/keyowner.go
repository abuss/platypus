package app

import (
	"platypus/internal/terminal"

	tea "github.com/charmbracelet/bubbletea"
)

// KeyOwner identifies which UI layer receives keyboard input.
type KeyOwner int

const (
	OwnerEdit       KeyOwner = iota // normal editor typing
	OwnerAction                     // action mode (no-insert)
	OwnerSidebar                    // file explorer / search focused
	OwnerTerminal                   // terminal pane
	OwnerLazygit                    // lazygit inside the terminal
	OwnerPalette                    // command / file palette
	OwnerCompletion                 // inline completion popup
	OwnerPopup                      // confirm / menu overlay
	OwnerPrompt                     // rename / input prompt
)

// keyOwner returns the owner for the current UI state. Priority (highest first):
// confirm/menu → prompt → palette → completion → sidebar → lazygit → terminal → mode.
func (m *Model) keyOwner(_ tea.KeyMsg) KeyOwner {
	switch {
	case m.confirm != nil || m.menu != nil:
		return OwnerPopup
	case m.prompt != nil:
		return OwnerPrompt
	case m.palette != nil:
		return OwnerPalette
	case m.completion != nil:
		return OwnerCompletion
	case m.focus == focusTree:
		return OwnerSidebar
	case m.lazygitVisible:
		return OwnerLazygit
	case m.terminalVisible:
		return OwnerTerminal
	case m.Mode == ModeAction:
		return OwnerAction
	default:
		return OwnerEdit
	}
}

// globalEditorChords are editor-table actions that keep working on the active
// buffer whatever has focus.
var globalEditorChords = map[string]bool{
	"undo": true, "redo": true, "select_all": true, "selectAll": true,
}

// isCUAChord reports whether msg is a global CUA copy/cut/paste chord.
func isCUAChord(msg tea.KeyMsg) bool {
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyCtrlX, tea.KeyCtrlV:
		return true
	}
	return false
}

// cuaAction returns the commands map key for a CUA chord, or "".
func cuaAction(msg tea.KeyMsg) string {
	switch msg.Type {
	case tea.KeyCtrlC:
		return "copy"
	case tea.KeyCtrlX:
		return "cut"
	case tea.KeyCtrlV:
		return "paste"
	}
	return ""
}

// routeKey dispatches msg after modal keys have been handled.
// CUA chords (Ctrl-C/X/V) run first regardless of owner, then terminal
// passthrough or editor/action routing follows.
func (m *Model) routeKey(msg tea.KeyMsg) tea.Cmd {
	// CUA global priority: copy/cut/paste bypass every owner.
	if action := cuaAction(msg); action != "" {
		if cmd, ok := commands[action]; ok {
			return cmd(m, m.activeEditor(), "")
		}
	}

	// Lazygit overlay owns all keys except the reserved trio.
	if m.lazygitVisible && m.lazygitPane != nil {
		switch msg.String() {
		case "ctrl+\\":
			m.lazygitVisible = false
			return nil
		case "ctrl+q", "ctrl+o":
			// Fall through to global handling.
		default:
			_ = m.lazygitPane.Write(terminal.EncodeKey(msg, m.lazygitPane.Keypad()))
			return nil
		}
	}

	// Terminal passthrough (after CUA is handled above).
	if m.terminalVisible && m.terminal != nil {
		switch msg.Type {
		case tea.KeyPgUp:
			return commands["terminalScrollUp"](m, m.activeEditor(), "")
		case tea.KeyPgDown:
			return commands["terminalScrollDown"](m, m.activeEditor(), "")
		}
		switch msg.String() {
		case "alt+up":
			return commands["resizeTerminalUp"](m, m.activeEditor(), "")
		case "alt+down":
			return commands["resizeTerminalDown"](m, m.activeEditor(), "")
		case "ctrl+\\", "ctrl+q", "ctrl+o":
			// Reserved app controls — fall through to global keymap.
		default:
			_ = m.terminal.Write(terminal.EncodeKey(msg, m.terminal.Keypad()))
			return nil
		}
	}

	// Ctrl-G second key: dispatch goto prefix actions from any mode.
	if m.pending == "ctrl+g" {
		m.pending = ""
		switch msg.String() {
		case "g":
			if cmd, ok := commands["lazygit"]; ok {
				return cmd(m, m.activeEditor(), "")
			}
		case "d":
			if cmd, ok := commands["goToDefinition"]; ok {
				return cmd(m, m.activeEditor(), "")
			}
		case "o":
			if cmd, ok := commands["jump_back"]; ok {
				return cmd(m, m.activeEditor(), "")
			}
		}
		return nil
	}

	// Esc routing (mode transitions, settings guard).
	if msg.Type == tea.KeyEsc && m.settings == nil {
		// Sidebar gets Esc first (two-stage: clear filter, then close).
		if m.focus == focusTree {
			return m.treeKey(msg)
		}
		m.signature = nil
		e := m.activeEditor()
		if m.Mode == ModeEdit {
			m.Mode = ModeAction
		} else if e != nil {
			if _, _, ok := e.Buf.Selection(); ok {
				e.Buf.HasSel = false
			} else {
				m.Mode = ModeEdit
			}
		}
		m.pending = ""
		return nil
	}

	pending := m.takeConfirmation()
	m.clearHover()
	action := m.cfg.Keymap.Global[msg.String()]
	// REFERENCE: "Global Ctrl chords still work with the sidebar up", so
	// undo/redo/select-all route to the active buffer from any owner.
	if action == "" && m.focus != focusEditor {
		if editorAction := m.cfg.Keymap.Editor[msg.String()]; globalEditorChords[editorAction] {
			action = editorAction
		}
	}
	if command, bound := commands[action]; bound && (m.settings == nil || actionsOverSettings[action]) {
		m.completion, m.snippet = nil, nil
		return command(m, m.activeEditor(), pending)
	}
	if m.Mode == ModeAction {
		return m.actionKey(msg, m.activeEditor())
	}
	return m.focusedKey(msg)
}

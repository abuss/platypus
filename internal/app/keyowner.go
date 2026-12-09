package app

import tea "github.com/charmbracelet/bubbletea"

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
// confirm/menu → prompt → palette → completion → sidebar-focused → terminal → mode.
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
	case m.terminalVisible:
		return OwnerTerminal
	case m.Mode == ModeAction:
		return OwnerAction
	default:
		return OwnerEdit
	}
}

// isCUAChord reports whether msg is a global CUA copy/cut/paste chord.
func isCUAChord(msg tea.KeyMsg) bool {
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyCtrlX, tea.KeyCtrlV:
		return true
	}
	return false
}

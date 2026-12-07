package terminal

import tea "github.com/charmbracelet/bubbletea"

// EncodeKey turns a key message into the bytes a shell expects. Arrows use SS3
// in application-keypad mode and CSI otherwise.
func EncodeKey(msg tea.KeyMsg, applicationKeypad bool) []byte {
	switch msg.Type {
	case tea.KeyUp, tea.KeyDown, tea.KeyRight, tea.KeyLeft, tea.KeyHome, tea.KeyEnd:
		code := map[tea.KeyType]string{
			tea.KeyUp: "A", tea.KeyDown: "B", tea.KeyRight: "C", tea.KeyLeft: "D",
			tea.KeyHome: "H", tea.KeyEnd: "F",
		}[msg.Type]
		if applicationKeypad {
			return []byte("\x1bO" + code)
		}
		return []byte("\x1b[" + code)
	case tea.KeyPgUp:
		return []byte("\x1b[5~")
	case tea.KeyPgDown:
		return []byte("\x1b[6~")
	case tea.KeyDelete:
		return []byte("\x1b[3~")
	case tea.KeyEnter:
		return []byte("\r")
	case tea.KeyTab:
		return []byte("\t")
	case tea.KeyBackspace:
		return []byte("\x7f")
	case tea.KeyEsc:
		return []byte("\x1b")
	case tea.KeyRunes:
		return []byte(string(msg.Runes))
	case tea.KeySpace:
		return []byte(" ")
	}
	name := msg.String()
	if len(name) == 1 {
		return []byte(name)
	}
	if len(name) == 6 && name[:5] == "ctrl+" {
		return []byte{byte(name[5] - 'a' + 1)}
	}
	return nil
}

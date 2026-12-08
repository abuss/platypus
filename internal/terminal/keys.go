package terminal

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// EncodeKey turns a key message into the bytes a shell expects. Arrows use SS3
// in application-keypad mode and CSI otherwise.
func EncodeKey(msg tea.KeyMsg, applicationKeypad bool) []byte {
	modifier := 1
	if msg.Alt {
		modifier += 2
	}
	base := map[tea.KeyType]string{
		tea.KeyUp: "A", tea.KeyDown: "B", tea.KeyRight: "C", tea.KeyLeft: "D",
		tea.KeyShiftUp: "A", tea.KeyShiftDown: "B", tea.KeyShiftRight: "C", tea.KeyShiftLeft: "D",
		tea.KeyCtrlUp: "A", tea.KeyCtrlDown: "B", tea.KeyCtrlRight: "C", tea.KeyCtrlLeft: "D",
		tea.KeyCtrlShiftUp: "A", tea.KeyCtrlShiftDown: "B", tea.KeyCtrlShiftRight: "C", tea.KeyCtrlShiftLeft: "D",
		tea.KeyHome: "H", tea.KeyEnd: "F", tea.KeyShiftHome: "H", tea.KeyShiftEnd: "F",
		tea.KeyCtrlHome: "H", tea.KeyCtrlEnd: "F", tea.KeyCtrlShiftHome: "H", tea.KeyCtrlShiftEnd: "F",
	}
	if code, ok := base[msg.Type]; ok {
		modifier = 1
		switch msg.Type {
		case tea.KeyShiftUp, tea.KeyShiftDown, tea.KeyShiftRight, tea.KeyShiftLeft, tea.KeyShiftHome, tea.KeyShiftEnd:
			modifier = 2
		case tea.KeyCtrlUp, tea.KeyCtrlDown, tea.KeyCtrlRight, tea.KeyCtrlLeft, tea.KeyCtrlHome, tea.KeyCtrlEnd:
			modifier = 5
		case tea.KeyCtrlShiftUp, tea.KeyCtrlShiftDown, tea.KeyCtrlShiftRight, tea.KeyCtrlShiftLeft, tea.KeyCtrlShiftHome, tea.KeyCtrlShiftEnd:
			modifier = 6
		}
		if msg.Alt {
			modifier += 2
		}
		if modifier == 1 && applicationKeypad {
			return []byte("\x1bO" + code)
		}
		if modifier == 1 {
			return []byte("\x1b[" + code)
		}
		return []byte("\x1b[1;" + strconv.Itoa(modifier) + code)
	}
	switch msg.Type {
	case tea.KeyPgUp:
		modifier = 1
		if msg.Alt {
			modifier = 3
		}
		return modifiedTilde(modifier, 5)
	case tea.KeyCtrlPgUp:
		modifier = 5
		if msg.Alt {
			modifier = 7
		}
		return modifiedTilde(modifier, 5)
	case tea.KeyPgDown:
		modifier = 1
		if msg.Alt {
			modifier = 3
		}
		return modifiedTilde(modifier, 6)
	case tea.KeyCtrlPgDown:
		modifier = 5
		if msg.Alt {
			modifier = 7
		}
		return modifiedTilde(modifier, 6)
	case tea.KeyDelete:
		if msg.Alt {
			return []byte("\x1b[3;3~")
		}
		return []byte("\x1b[3~")
	case tea.KeyF1, tea.KeyF2, tea.KeyF3, tea.KeyF4:
		codes := map[tea.KeyType]string{tea.KeyF1: "P", tea.KeyF2: "Q", tea.KeyF3: "R", tea.KeyF4: "S"}
		if msg.Alt {
			return []byte("\x1b[1;3" + codes[msg.Type])
		}
		return []byte("\x1bO" + codes[msg.Type])
	case tea.KeyF5, tea.KeyF6, tea.KeyF7, tea.KeyF8, tea.KeyF9, tea.KeyF10, tea.KeyF11, tea.KeyF12,
		tea.KeyF13, tea.KeyF14, tea.KeyF15, tea.KeyF16, tea.KeyF17, tea.KeyF18, tea.KeyF19, tea.KeyF20:
		codes := map[tea.KeyType]int{
			tea.KeyF5: 15, tea.KeyF6: 17, tea.KeyF7: 18, tea.KeyF8: 19, tea.KeyF9: 20,
			tea.KeyF10: 21, tea.KeyF11: 23, tea.KeyF12: 24, tea.KeyF13: 25, tea.KeyF14: 26,
			tea.KeyF15: 28, tea.KeyF16: 29, tea.KeyF17: 31, tea.KeyF18: 32, tea.KeyF19: 33, tea.KeyF20: 34,
		}
		modifier := 1
		if msg.Alt {
			modifier = 3
		}
		return modifiedTilde(modifier, codes[msg.Type])
	case tea.KeyEnter:
		return []byte("\r")
	case tea.KeyTab:
		return []byte("\t")
	case tea.KeyBackspace:
		return []byte("\x7f")
	case tea.KeyEsc:
		return []byte("\x1b")
	case tea.KeyRunes:
		encoded := []byte(string(msg.Runes))
		if msg.Alt {
			return append([]byte("\x1b"), encoded...)
		}
		return encoded
	case tea.KeySpace:
		return []byte(" ")
	}
	name := msg.String()
	if len(name) == 1 {
		if msg.Alt {
			return append([]byte("\x1b"), name...)
		}
		return []byte(name)
	}
	if strings.HasPrefix(name, "ctrl+") && len(name) == len("ctrl+")+1 {
		ch := name[len("ctrl+")]
		if ch >= 'a' && ch <= 'z' {
			return []byte{byte(ch - 'a' + 1)}
		}
	}
	if msg.Alt {
		return append([]byte("\x1b"), []byte(name)...)
	}
	return nil
}

func modifiedTilde(modifier, number int) []byte {
	if modifier == 1 {
		return []byte("\x1b[" + strconv.Itoa(number) + "~")
	}
	return []byte("\x1b[" + strconv.Itoa(number) + ";" + strconv.Itoa(modifier) + "~")
}

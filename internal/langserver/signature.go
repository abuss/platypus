package langserver

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/editor"
	"platypus/internal/lsp"
	"platypus/internal/theme"
)

type SignatureMsg struct {
	path string
	help *lsp.Signature
}

// Signature is the call being typed in Path, or nil Help once the cursor has left it.
type Signature struct {
	Path string
	Help *lsp.Signature
}

func (s *Session) SignatureHelp(e *editor.Model) tea.Cmd {
	c := s.client(e)
	if c == nil {
		return nil
	}
	path, pos := e.Path, lspPos(e, e.Buf.Cursor)
	return func() tea.Msg {
		help, _ := c.SignatureHelp(path, pos)
		return SignatureMsg{path, help}
	}
}

// callKeys are the keys that open, move through or close a call's arguments.
const callKeys = "(,)"

// signatureFrame is the box's border and padding, left and right.
const signatureFrame = 4

func IsCallKey(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && strings.ContainsRune(callKeys, msg.Runes[0])
}

// Hint is a call's signature shown while the cursor stays on the line it was asked on.
type Hint struct {
	path string
	row  int
	help *lsp.Signature
}

func NewHint(found *Signature, row int) *Hint { return &Hint{found.Path, row, found.Help} }

func (h *Hint) ShowsAt(e *editor.Model) bool {
	return h != nil && e != nil && e.Path == h.path && e.Buf.Cursor.Row == h.row
}

// Box is the signature with the argument being typed highlighted, at most width wide.
func (h *Hint) Box(width int) string {
	start, end := h.help.Active[0], h.help.Active[1]
	label := h.help.Label[:start] + lipgloss.NewStyle().Foreground(theme.Accent).Bold(true).Render(h.help.Label[start:end]) + h.help.Label[end:]
	return popupBox().Render(ansi.Truncate(label, width-signatureFrame, "…"))
}

// Centre is how far left of the cursor the box starts, so the cursor sits inside its frame.
func (h *Hint) Centre() int { return signatureFrame / 2 }

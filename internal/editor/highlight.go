package editor

import (
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// backgroundColoringChars is about 40 ms of lexing; larger files are coloured off the UI.
const backgroundColoringChars = 64 << 10

// coloring keeps one byte per character, an index into its palette.
type coloring struct {
	ver     int
	palette []lipgloss.Color
	shades  [][]uint8
}

type highlighter struct {
	style   *chroma.Style
	lexer   chroma.Lexer
	colors  coloring
	working bool
}

type highlightedMsg struct {
	h      *highlighter
	colors coloring
}

// IsTextFormat says whether platypus opens path as text: it can colour the format, or the
// config's plain text list names the file or its extension.
func IsTextFormat(path string, plainText []string) bool {
	name := filepath.Base(path)
	return lexers.Match(name) != nil || slices.Contains(plainText, name) || slices.Contains(plainText, filepath.Ext(name))
}

func newHighlighter(path, styleName string) *highlighter {
	h := &highlighter{colors: coloring{ver: -1}, style: styles.Get(styleName)}
	if l := lexers.Match(path); l != nil {
		h.lexer = chroma.Coalesce(l)
	}
	return h
}

func (h *highlighter) stale(ver int) bool { return h.lexer != nil && h.colors.ver != ver }

func (h *highlighter) update(text func() string, lines [][]rune, ver int) {
	if h.stale(ver) && characters(lines) <= backgroundColoringChars {
		h.colors = h.colorize(text(), len(lines), ver)
	}
}

func (h *highlighter) background(text func() string, lines [][]rune, ver int) tea.Cmd {
	if !h.stale(ver) || h.working || characters(lines) <= backgroundColoringChars {
		return nil
	}
	h.working = true
	source, lineCount := text(), len(lines)
	return func() tea.Msg { return highlightedMsg{h, h.colorize(source, lineCount, ver)} }
}

func characters(lines [][]rune) int {
	count := 0
	for _, line := range lines {
		count += len(line) + 1
	}
	return count
}

// Highlighted takes colours worked out in the background; it reports whether msg carried them.
func Highlighted(msg tea.Msg) bool {
	done, ok := msg.(highlightedMsg)
	if ok {
		done.h.colors, done.h.working = done.colors, false
	}
	return ok
}

func (h *highlighter) tokens(text string) []chroma.Token {
	it, err := h.lexer.Tokenise(nil, text)
	if err != nil {
		return nil
	}
	return refineNames(it.Tokens())
}

func refineNames(tokens []chroma.Token) []chroma.Token {
	for i, tok := range tokens {
		if tok.Type != chroma.Name && tok.Type != chroma.NameOther {
			continue
		}
		switch {
		case strings.HasPrefix(neighbour(tokens, i, 1), "("):
			tokens[i].Type = chroma.NameFunction
		case strings.HasSuffix(neighbour(tokens, i, -1), "."):
			tokens[i].Type = chroma.NameProperty
		default:
			tokens[i].Type = chroma.Name
		}
	}
	return tokens
}

func neighbour(tokens []chroma.Token, i, step int) string {
	for j := i + step; j >= 0 && j < len(tokens); j += step {
		if text := strings.TrimSpace(tokens[j].Value); text != "" {
			return text
		}
	}
	return ""
}

func (h *highlighter) colorize(text string, lineCount, ver int) coloring {
	c := coloring{ver: ver, palette: []lipgloss.Color{""}, shades: make([][]uint8, lineCount+1)}
	shadeOf := map[chroma.TokenType]uint8{}
	row := 0
	for _, tok := range h.tokens(text) {
		shade, known := shadeOf[tok.Type]
		if !known {
			shade = c.add(h.tokenColor(tok.Type))
			shadeOf[tok.Type] = shade
		}
		for _, r := range tok.Value {
			if r == '\n' {
				row++
				continue
			}
			c.shades[row] = append(c.shades[row], shade)
		}
	}
	c.shades = c.shades[:lineCount]
	return c
}

func (c *coloring) add(color lipgloss.Color) uint8 {
	if color == "" || len(c.palette) > math.MaxUint8 {
		return 0
	}
	c.palette = append(c.palette, color)
	return uint8(len(c.palette) - 1)
}

func (h *highlighter) tokenColor(t chroma.TokenType) lipgloss.Color {
	entry := h.style.Get(t)
	if !entry.Colour.IsSet() {
		return ""
	}
	return lipgloss.Color(entry.Colour.String())
}

func (h *highlighter) color(row, col int) lipgloss.Color {
	if row < len(h.colors.shades) && col < len(h.colors.shades[row]) {
		return h.colors.palette[h.colors.shades[row][col]]
	}
	return ""
}

func (h *highlighter) language() string {
	if h.lexer == nil {
		return "plaintext"
	}
	return h.lexer.Config().Name
}

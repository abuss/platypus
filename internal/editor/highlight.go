package editor

import (
	"math"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/syntax"
	"platypus/internal/theme"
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
	chosen  bool
	lexer   chroma.Lexer
	tree    *syntax.Highlighter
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

// autoSyntaxTheme keeps tree-sitter files on the theme's own scope colours.
const autoSyntaxTheme = "auto"

func newHighlighter(path, syntaxTheme string) *highlighter {
	chosen := syntaxTheme != "" && syntaxTheme != autoSyntaxTheme
	name := syntaxTheme
	if !chosen {
		name = theme.StyleName()
	}
	h := &highlighter{colors: coloring{ver: -1}, style: chromaStyle(name), chosen: chosen}
	if t := syntax.New(filepath.Base(path)); t != nil {
		h.tree = t
	} else if l := lexers.Match(path); l != nil {
		h.lexer = chroma.Coalesce(l)
	}
	return h
}

func chromaStyle(name string) *chroma.Style {
	if s := styles.Get(name); s != nil {
		return s
	}
	return styles.Fallback
}

func (h *highlighter) Close() {
	if h.tree != nil {
		h.tree.Close()
	}
}

func (h *highlighter) stale(ver int) bool {
	return (h.tree != nil || h.lexer != nil) && h.colors.ver != ver
}

func (h *highlighter) update(text func() string, lines [][]rune, ver int) {
	if h.stale(ver) && !h.working && characters(lines) <= backgroundColoringChars {
		h.colors = h.colorize(text(), runeCounts(lines), ver)
	}
}

func (h *highlighter) background(text func() string, lines [][]rune, ver int) tea.Cmd {
	if !h.stale(ver) || h.working || characters(lines) <= backgroundColoringChars {
		return nil
	}
	h.working = true
	source, counts := text(), runeCounts(lines)
	return func() tea.Msg { return highlightedMsg{h, h.colorize(source, counts, ver)} }
}

// runeCounts snapshots line lengths so background colouring never touches live buffer rows.
func runeCounts(lines [][]rune) []int {
	counts := make([]int, len(lines))
	for i, line := range lines {
		counts[i] = len(line)
	}
	return counts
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

func (h *highlighter) colorize(text string, counts []int, ver int) coloring {
	if h.tree != nil {
		return h.colorizeTree(text, counts, ver)
	}
	return h.colorizeChroma(text, len(counts), ver)
}

func (h *highlighter) colorizeChroma(text string, lineCount, ver int) coloring {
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

func (h *highlighter) colorizeTree(text string, counts []int, ver int) coloring {
	c := coloring{ver: ver, palette: []lipgloss.Color{""}, shades: make([][]uint8, len(counts))}
	for i, width := range counts {
		c.shades[i] = make([]uint8, width)
	}
	shadeOf := map[string]uint8{}
	offsets := lineOffsets(text, len(counts))
	for _, span := range h.tree.Highlight([]byte(text)) {
		shade, known := shadeOf[span.Scope]
		if !known {
			shade = c.add(h.scopeColor(span.Scope))
			shadeOf[span.Scope] = shade
		}
		if shade == 0 {
			continue
		}
		paint(&c, text, offsets, span, shade)
	}
	return c
}

// scopeToken maps tree-sitter scope names onto chroma token types, so a
// style chosen in Settings also colours files with a tree-sitter grammar.
var scopeToken = map[string]chroma.TokenType{
	"keyword":      chroma.Keyword,
	"conditional":  chroma.Keyword,
	"repeat":       chroma.Keyword,
	"boolean":      chroma.KeywordConstant,
	"comment":      chroma.Comment,
	"string":       chroma.LiteralString,
	"char":         chroma.LiteralStringChar,
	"number":       chroma.LiteralNumber,
	"constant":     chroma.NameConstant,
	"function":     chroma.NameFunction,
	"method":       chroma.NameFunction,
	"type":         chroma.NameClass,
	"type.builtin": chroma.NameBuiltin,
	"variable":     chroma.NameVariable,
	"parameter":    chroma.NameVariable,
	"property":     chroma.NameProperty,
	"field":        chroma.NameProperty,
	"namespace":    chroma.NameNamespace,
	"tag":          chroma.NameTag,
	"attribute":    chroma.NameAttribute,
	"label":        chroma.NameLabel,
	"operator":     chroma.Operator,
	"punctuation":  chroma.Punctuation,
	"error":        chroma.Error,
}

// scopeColor takes the chosen style's colour for a scope, by longest prefix
// match, and falls back to the theme's own scope colours.
func (h *highlighter) scopeColor(scope string) lipgloss.Color {
	if h.chosen {
		for s := scope; ; {
			if token, known := scopeToken[s]; known {
				if color := h.tokenColor(token); color != "" {
					return color
				}
			}
			dot := strings.LastIndex(s, ".")
			if dot < 0 {
				break
			}
			s = s[:dot]
		}
	}
	return theme.SyntaxColor(scope)
}

// lineOffsets gives the byte offset of each line's first character, so paint
// can walk spans against one pass instead of re-splitting the text per span.
func lineOffsets(text string, rows int) []int {
	offsets := make([]int, 0, rows)
	for offset := 0; len(offsets) < rows; offset++ {
		offsets = append(offsets, offset)
		newline := strings.IndexByte(text[offset:], '\n')
		if newline < 0 {
			break
		}
		offset += newline
	}
	return offsets
}

// paint shades the part of each line the span covers.
func paint(c *coloring, text string, offsets []int, span syntax.Span, shade uint8) {
	for row, start := range offsets {
		if start >= span.End {
			break
		}
		width := len(text) - start
		if row+1 < len(offsets) {
			width = offsets[row+1] - start - 1
		}
		from, to := clamp(span.Start-start, 0, width), clamp(span.End-start, 0, width)
		col := utf8.RuneCountInString(text[start : start+from])
		for range text[start+from : start+to] {
			c.shades[row][col] = shade
			col++
		}
	}
}

func clamp(v, low, high int) int { return min(max(v, low), high) }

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
	if h.tree != nil {
		return h.tree.Language()
	}
	if h.lexer == nil {
		return "plaintext"
	}
	return h.lexer.Config().Name
}

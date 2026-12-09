// Package syntax highlights source with tree-sitter grammars.
package syntax

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
	"unsafe"

	tslua "github.com/tree-sitter-grammars/tree-sitter-lua/bindings/go"
	tsmd "github.com/tree-sitter-grammars/tree-sitter-markdown/bindings/go"
	tstoml "github.com/tree-sitter-grammars/tree-sitter-toml/bindings/go"
	ts "github.com/tree-sitter/go-tree-sitter"
	tsbash "github.com/tree-sitter/tree-sitter-bash/bindings/go"
	tsc "github.com/tree-sitter/tree-sitter-c/bindings/go"
	tsgo "github.com/tree-sitter/tree-sitter-go/bindings/go"
	tsjson "github.com/tree-sitter/tree-sitter-json/bindings/go"
	tspy "github.com/tree-sitter/tree-sitter-python/bindings/go"
	tsrust "github.com/tree-sitter/tree-sitter-rust/bindings/go"
)

// Span is one colored range of the source.
type Span struct {
	Start, End int
	Scope      string
}

// Highlighter parses one file, reusing its parse tree across edits.
type Highlighter struct {
	parser *ts.Parser
	name   string
	tree   *ts.Tree
	src    []byte
	err    error
	// mu serializes the C parser with Close, which can run while a
	// background colouring parse is still in flight.
	mu     sync.Mutex
	closed bool
}

var languages = map[string]struct {
	name string
	ptr  unsafe.Pointer
}{
	".rs":       {"Rust", tsrust.Language()},
	".toml":     {"TOML", tstoml.Language()},
	".md":       {"Markdown", tsmd.Language()},
	".markdown": {"Markdown", tsmd.Language()},
	".json":     {"JSON", tsjson.Language()},
	".c":        {"C", tsc.Language()},
	".h":        {"C", tsc.Language()},
	".sh":       {"Bash", tsbash.Language()},
	".bash":     {"Bash", tsbash.Language()},
	".py":       {"Python", tspy.Language()},
	".pyi":      {"Python", tspy.Language()},
	".go":       {"Go", tsgo.Language()},
	".lua":      {"Lua", tslua.Language()},
}

// New returns a highlighter for the file name's language, or nil when no
// tree-sitter grammar covers it.
func New(filename string) *Highlighter {
	lang, ok := languages[strings.ToLower(filepath.Ext(filename))]
	if !ok {
		return nil
	}
	parser := ts.NewParser()
	if err := parser.SetLanguage(ts.NewLanguage(lang.ptr)); err != nil {
		parser.Close()
		return nil
	}
	return &Highlighter{parser: parser, name: lang.name}
}

// Language names the grammar for the status line.
func (h *Highlighter) Language() string { return h.name }

// Whole throws the old tree away and parses the text from scratch.
func (h *Highlighter) Whole(text []byte) []Span {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	if h.tree != nil {
		h.tree.Close()
		h.tree = nil
	}
	return h.highlight(text)
}

// Highlight parses text against the previous tree and returns colored spans.
func (h *Highlighter) Highlight(text []byte) []Span {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	return h.highlight(text)
}

func (h *Highlighter) highlight(text []byte) []Span {
	if string(h.src) == string(text) && h.tree != nil {
		return h.spans()
	}
	if h.tree != nil {
		h.tree.Edit(editBetween(h.src, text))
	}
	parsed := h.parser.Parse(text, h.tree)
	if h.tree != nil {
		h.tree.Close()
	}
	h.tree, h.src = parsed, text
	root := parsed.RootNode()
	switch {
	case root.HasError():
		h.err = errors.New(h.name + ": tree-sitter found ERROR nodes")
	case root.IsMissing():
		h.err = errors.New(h.name + ": tree-sitter found a missing node")
	default:
		h.err = nil
	}
	return h.spans()
}

// LastError reports the parse problems of the most recent Highlight.
func (h *Highlighter) LastError() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.err
}

// Close releases the parse tree and the parser, waiting for any parse in
// flight so no C free races a parse.
func (h *Highlighter) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	if h.tree != nil {
		h.tree.Close()
		h.tree = nil
	}
	h.parser.Close()
}

// editBetween describes the change between two texts as the single edit a
// tree-sitter tree needs: one replacement covering everything between the
// common prefix and suffix.
func editBetween(oldText, newText []byte) *ts.InputEdit {
	start := 0
	for start < len(oldText) && start < len(newText) && oldText[start] == newText[start] {
		start++
	}
	oldEnd, newEnd := len(oldText), len(newText)
	for oldEnd > start && newEnd > start && oldText[oldEnd-1] == newText[newEnd-1] {
		oldEnd--
		newEnd--
	}
	return &ts.InputEdit{
		StartByte:      uint(start),
		OldEndByte:     uint(oldEnd),
		NewEndByte:     uint(newEnd),
		StartPosition:  positionAt(oldText, start),
		OldEndPosition: positionAt(oldText, oldEnd),
		NewEndPosition: positionAt(newText, newEnd),
	}
}

func positionAt(text []byte, offset int) ts.Point {
	row, col := uint(0), uint(0)
	for i := range offset {
		if text[i] == '\n' {
			row++
			col = 0
		} else {
			col++
		}
	}
	return ts.Point{Row: row, Column: col}
}

func (h *Highlighter) spans() []Span {
	var spans []Span
	cursor := h.tree.Walk()
	defer cursor.Close()
	var visit func(parentKind string)
	visit = func(parentKind string) {
		node := cursor.Node()
		if scope := scopeOf(*node, cursor.FieldName(), parentKind, h.src); scope != "" {
			spans = append(spans, Span{Start: int(node.StartByte()), End: int(node.EndByte()), Scope: scope})
		}
		kind := node.Kind()
		if cursor.GotoFirstChild() {
			for {
				visit(kind)
				if !cursor.GotoNextSibling() {
					break
				}
			}
			cursor.GotoParent()
		}
	}
	visit("")
	return spans
}

var kindScopes = map[string]string{
	"comment":                    "comment",
	"line_comment":               "comment",
	"block_comment":              "comment",
	"string":                     "string",
	"raw_string":                 "string",
	"string_content":             "string",
	"interpreted_string_literal": "string",
	"string_literal":             "string",
	"character":                  "char",
	"char":                       "char",
	"escape_sequence":            "constant",
	"integer":                    "number",
	"float":                      "number",
	"number":                     "number",
	"int":                        "number",
	"true":                       "boolean",
	"false":                      "boolean",
	"null":                       "constant",
	"nil":                        "constant",
	"none":                       "constant",
	"constant":                   "constant",
	"type_identifier":            "type",
	"primitive_type":             "type.builtin",
	"builtin_type":               "type.builtin",
	"predefined_type":            "type.builtin",
	"boolean_type":               "type.builtin",
	"float_type":                 "type.builtin",
	"int_type":                   "type.builtin",
	"string_type":                "type.builtin",
	"directive":                  "keyword",
	"preproc_include":            "keyword",
	"field":                      "field",
	"pairs":                      "property",
	"pair":                       "property",
	"entry":                      "property",
	"heading":                    "markup.heading",
	"emphasis":                   "markup.italic",
	"strong_emphasis":            "markup.bold",
	"link_text":                  "markup.link",
	"fenced_code_block":          "markup.raw",
	"block_quote":                "markup.quote",
	"paragraph":                  "markup.paragraph",
}

var identifierKinds = map[string]bool{
	"identifier": true, "field_identifier": true, "property_identifier": true,
	"attribute": true, "variable_name": true, "name": true, "identifier_token": true,
}

var functionParents = []string{"function", "method", "constructor", "procedure"}
var typeParents = []string{"class", "struct", "enum", "union", "interface", "trait", "impl", "type_definition", "type_alias", "typedef", "record"}

// scopeOf maps one node to a theme scope name, or "" for the default color.
func scopeOf(node ts.Node, field, parentKind string, src []byte) string {
	kind := node.Kind()
	if scope, known := kindScopes[kind]; known {
		return scope
	}
	if identifierKinds[kind] {
		return identifierScope(kind, field, parentKind)
	}
	if isKeywordWord(node, src) {
		return "keyword"
	}
	if field == "type" {
		return "type"
	}
	return ""
}

func identifierScope(kind, field, parentKind string) string {
	switch field {
	case "function":
		if kind == "field_identifier" || kind == "property_identifier" {
			return "function.method"
		}
		return "function"
	case "property", "field", "attribute", "argument":
		return "property"
	case "parameter":
		return "parameter"
	case "name":
		for _, word := range functionParents {
			if strings.Contains(parentKind, word) {
				return "function"
			}
		}
		for _, word := range typeParents {
			if strings.Contains(parentKind, word) {
				return "type"
			}
		}
	}
	for _, word := range typeParents {
		if strings.HasPrefix(parentKind, word) {
			return "type"
		}
	}
	if strings.HasPrefix(parentKind, "parameter") {
		return "parameter"
	}
	return ""
}

func isKeywordWord(node ts.Node, src []byte) bool {
	if node.ChildCount() > 0 {
		return false
	}
	word := string(src[node.StartByte():node.EndByte()])
	if word == "" || !unicode.IsLetter(rune(word[0])) && word[0] != '_' {
		return false
	}
	return keywords[word]
}

var keywords = map[string]bool{}

func init() {
	for _, word := range strings.Fields(`
		abstract and any as assert async await break case catch chan class const constexpr
		continue def defer del dynamic elif else elseif end enum except exec export extends
		extern false fi final finally fn for foreach fun func function global go goto if impl
		implements import in inline instanceof int interface is lambda let local macro match
		mod module move mut namespace new nil none not null override package pass pub public
		pure raise readonly rec ref repeat return self static struct super template then this
		throw trait try type typedef typename union unless until use using var vec void where
		while with xor yield
	`) {
		keywords[word] = true
	}
}

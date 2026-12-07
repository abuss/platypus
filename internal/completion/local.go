package completion

import (
	"maps"
	"slices"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/lsp"
	"platypus/internal/snippet"
)

const (
	SuggestWhileTyping = "typing"
	SuggestAfterDot    = "dot"
)

// StartsCompletion says whether a typed key opens the list: in "typing" on a
// dot and every word but numbers, in "dot" on a dot and the word after it.
func StartsCompletion(e *editor.Model, msg tea.KeyMsg, when string) bool {
	if msg.Type != tea.KeyRunes || msg.Paste || len(msg.Runes) != 1 {
		return false
	}
	start, word := e.WordBeforeCursor()
	typed := msg.Runes[0]
	inWord := editor.IsIdentifierRune(typed) && word != "" && !unicode.IsDigit([]rune(word)[0])
	switch when {
	case SuggestWhileTyping:
		return typed == '.' || inWord
	case SuggestAfterDot:
		return typed == '.' || inWord && AfterMemberAccess(e, start)
	}
	return false
}

func AfterMemberAccess(e *editor.Model, start buffer.Pos) bool {
	return start.Col > 0 && e.Buf.Lines[start.Row][start.Col-1] == '.'
}

const (
	snippetKind   = "snippet"
	wordKind      = "text"
	minWordLength = 3
	// wordScanLines bounds the scan for words around the cursor so large files stay quick to type in.
	wordScanLines = 2000
)

const (
	FileWordsAlways   = "always"
	FileWordsFallback = "fallback"
	FileWordsOff      = "off"
)

// LocalItems are the snippets and, when the file words setting allows, the file's
// own words minus what the server already offers; in fallback only when the
// server has nothing.
func LocalItems(e *editor.Model, server []lsp.CompletionItem, serverHasNothing bool, fileWordsSetting string, snippets map[string]config.Snippet) []lsp.CompletionItem {
	offered := map[string]bool{}
	for _, item := range server {
		offered[item.Label] = true
	}
	items := snippetItems(snippets)
	if words := fileWordsSetting; words != FileWordsAlways && (words != FileWordsFallback || !serverHasNothing) {
		return items
	}
	for _, word := range fileWords(e) {
		if !offered[word] {
			items = append(items, lsp.CompletionItem{Label: word, Kind: wordKind, Insert: word})
		}
	}
	return items
}

// fileWords lists the words near the cursor, leaving out the one being typed.
func fileWords(e *editor.Model) []string {
	typing, _ := e.WordBeforeCursor()
	seen := map[string]bool{}
	var words []string
	first := max(0, typing.Row-wordScanLines)
	last := min(len(e.Buf.Lines), typing.Row+wordScanLines)
	for row := first; row < last; row++ {
		line := e.Buf.Lines[row]
		for col := 0; col < len(line); {
			end := col
			for end < len(line) && editor.IsIdentifierRune(line[end]) {
				end++
			}
			word := string(line[col:end])
			if end-col >= minWordLength && !unicode.IsDigit(line[col]) && !seen[word] && (buffer.Pos{Row: row, Col: col}) != typing {
				seen[word] = true
				words = append(words, word)
			}
			col = max(end, col+1)
		}
	}
	return words
}

func snippetItems(named map[string]config.Snippet) []lsp.CompletionItem {
	var items []lsp.CompletionItem
	for _, name := range slices.Sorted(maps.Keys(named)) {
		body := strings.Join(named[name].Body, "\n")
		text, _, _ := snippet.Parse(body)
		firstLine, _, _ := strings.Cut(text, "\n")
		prefixes := named[name].Prefix
		if len(prefixes) == 0 {
			prefixes = []string{name}
		}
		for _, prefix := range prefixes {
			items = append(items, lsp.CompletionItem{Label: prefix, Kind: snippetKind, Detail: firstLine, Insert: body, Snippet: true})
		}
	}
	return items
}

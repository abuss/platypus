package app

import (
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/buffer"
	"platypus/internal/completion"
	"platypus/internal/editor"
	"platypus/internal/langserver"
	"platypus/internal/lsp"
	"platypus/internal/snippet"
	"platypus/internal/ui"
)

func (m *Model) completionKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch m.completion.Key(msg) {
	case completion.Moved:
		return m.describeChosen(), true
	case completion.Accepted:
		if m.pickerActions != nil {
			return m.choosePickerAction(m.completion.Chosen().Label), true
		}
		if m.pickerDiags != nil {
			return m.chooseDiagnostic(m.completion.Chosen().Label), true
		}
		if chosen, typed := m.completion.Chosen(), m.typedPrefix(); !chosen.Snippet && chosen.Insert == typed {
			m.completion = nil
			return nil, false
		}
		return m.acceptCompletion(), true
	case completion.Dismissed:
		m.completion, m.pickerActions, m.pickerDiags = nil, nil, nil
		return nil, true
	case completion.ToggleDetails:
		m.completionDocsHidden = !m.completionDocsHidden
		return m.describeChosen(), true
	}
	return nil, false
}

func (m *Model) typedPrefix() string {
	_, prefix := m.activeEditor().WordBeforeCursor()
	return prefix
}

type pendingAccept struct {
	path    string
	label   string
	start   buffer.Pos
	version int
}

func (m *Model) acceptCompletion() tea.Cmd {
	e, item := m.activeEditor(), m.completion.Chosen()
	m.completion = nil
	if item.NeedsResolve() {
		if cmd := m.lsp.Resolve(e, item); cmd != nil {
			m.pendingAccept = pendingAccept{e.Path, item.Label, m.completionStart, e.Buf.Version}
			return cmd
		}
	}
	m.insertCompletion(e, m.completionStart, item)
	return m.hintAfterAccept(e, item)
}

// hintAfterAccept shows a function's signature once it is accepted with its
// parentheses, as the cursor then sits on its first argument.
func (m *Model) hintAfterAccept(e *editor.Model, item lsp.CompletionItem) tea.Cmd {
	if !m.cfg.Settings.ArgumentHints || !item.Snippet || !strings.Contains(item.Insert, "(") {
		return nil
	}
	return m.lsp.SignatureHelp(e)
}

func (m *Model) finishAccept(resolved *langserver.Resolved) tea.Cmd {
	accepted, e := m.pendingAccept, m.activeEditor()
	if accepted.label != resolved.Item.Label {
		return nil
	}
	m.pendingAccept = pendingAccept{}
	if e != nil && e.Path == resolved.Path && accepted.path == e.Path && accepted.version == e.Buf.Version {
		m.insertCompletion(e, accepted.start, resolved.Item)
		return m.hintAfterAccept(e, resolved.Item)
	}
	return nil
}

func (m *Model) insertCompletion(e *editor.Model, start buffer.Pos, item lsp.CompletionItem) {
	if from := item.From; from != nil && from.Line == e.Buf.Cursor.Row {
		start.Col = min(e.Buf.RuneCol(from.Line, from.Character), e.Buf.Cursor.Col)
	}
	e.Buf.Select(start, e.Buf.Cursor)
	if !item.Snippet {
		e.Buf.Insert(item.Insert)
		return
	}
	text, stops, mirrors := snippet.Parse(strings.ReplaceAll(item.Insert, "\n", "\n"+e.Indentation()))
	e.Buf.Insert(text)
	if len(stops) > 0 {
		m.snippet = snippet.NewSession(start, text, stops, mirrors)
		m.enterStop(e, m.snippet.Current())
	}
}

func (m *Model) nextSnippetStop() {
	e := m.activeEditor()
	if stop, more := m.snippet.Next(e.Buf); more {
		m.enterStop(e, stop)
		return
	}
	m.snippet = nil
}

func (m *Model) enterStop(e *editor.Model, stop snippet.Range) {
	e.GoTo(stop.Start)
	if stop.Start != stop.End {
		e.Buf.Select(stop.Start, stop.End)
	}
	if m.snippet.AtFinalStop() {
		m.snippet = nil
	}
}

func (m *Model) snippetKey(msg tea.KeyMsg) bool {
	switch msg.String() {
	case "tab":
		m.nextSnippetStop()
		return true
	case "esc":
		m.snippet.Finish(m.activeEditor().Buf)
		m.snippet = nil
	}
	return false
}

func (m *Model) afterTyping(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	return tea.Batch(m.suggest(e, msg), m.askSignature(e, msg), m.formatTyped(e, msg))
}

// ghostText is the rest of the chosen suggestion, shown dimmed after the cursor.
func (m *Model) ghostText(e *editor.Model) string {
	if m.completion == nil || e != m.activeEditor() || !m.cfg.Settings.SuggestionPreview {
		return ""
	}
	item := m.completion.Chosen()
	text := item.Insert
	if item.Snippet {
		text, _, _ = snippet.Parse(text)
	}
	_, prefix := e.WordBeforeCursor()
	firstLine, _, _ := strings.Cut(text, "\n")
	rest, _ := strings.CutPrefix(firstLine, prefix)
	if rest == firstLine && prefix != "" {
		return ""
	}
	return rest
}

func (m *Model) formatTyped(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	typed := string(msg.Runes)
	if msg.Type == tea.KeyEnter {
		typed = "\n"
	}
	if !m.cfg.Settings.FormatOnType || msg.Paste || typed == "" {
		return nil
	}
	return m.lsp.FormatTyped(e, typed, m.cfg.Settings.TabWidth)
}

func (m *Model) suggest(e *editor.Model, msg tea.KeyMsg) tea.Cmd {
	if m.completion != nil {
		if start, prefix := e.WordBeforeCursor(); start == m.completionStart && m.completion.Filter(prefix) {
			return m.describeChosen()
		}
		m.completion = nil
	}
	if !completion.StartsCompletion(e, msg, m.cfg.Settings.Suggestions) {
		return nil
	}
	return m.openSuggestions(e)
}

// openSuggestions shows the snippets and file words at once and asks the
// language server for its suggestions.
func (m *Model) openSuggestions(e *editor.Model) tea.Cmd {
	ask := m.lsp.Complete(e)
	if start, prefix := e.WordBeforeCursor(); prefix != "" && !completion.AfterMemberAccess(e, start) {
		m.completion, m.completionStart = completion.New(m.localItems(e, nil, ask == nil), prefix), start
	}
	return tea.Batch(m.describeChosen(), ask)
}

func (m *Model) showCompletions(found *langserver.Completions) tea.Cmd {
	e := m.activeEditor()
	if e == nil || e.Path != found.Path {
		return nil
	}
	start, prefix := e.WordBeforeCursor()
	if prefix == "" && !completion.AfterMemberAccess(e, start) {
		return nil
	}
	items := found.Items
	if !completion.AfterMemberAccess(e, start) {
		items = append(slices.Clone(items), m.localItems(e, items, len(items) == 0)...)
	}
	m.completion, m.completionStart = completion.New(items, prefix), start
	return m.describeChosen()
}

func (m *Model) describeChosen() tea.Cmd {
	if m.completion == nil || !m.completion.Chosen().NeedsResolve() {
		return nil
	}
	return m.lsp.Resolve(m.activeEditor(), m.completion.Chosen())
}

func (m *Model) gotResolved(resolved *langserver.Resolved) tea.Cmd {
	if m.completion != nil && m.activeEditor() != nil && m.activeEditor().Path == resolved.Path {
		m.completion.Describe(resolved.Item)
	}
	return m.finishAccept(resolved)
}

// placeCompletion lines the list's labels up with the word being typed and
// puts the chosen item's docs beside it.
func (m *Model) placeCompletion(screen string) string {
	x, y := m.activeEditor().CursorScreen()
	listX := m.editorX() + x - ansi.StringWidth(m.typedPrefix()) - completion.LabelInset
	list, docs, chosen := m.completion.View(), "", m.completion.Chosen()
	if m.cfg.Settings.SuggestionDocs && !m.completionDocsHidden && !completion.RowSaysItAll(chosen) {
		room := ui.SideRoom(list, listX, m.w)
		docs = completion.Docs(m.lsp.Describe(chosen, room), room)
	}
	return ui.PlaceWithSide(screen, list, docs, listX, editorTop+y, m.w, menuBarHeight, m.h-1-footerGap-1)
}

func (m *Model) localItems(e *editor.Model, server []lsp.CompletionItem, serverHasNothing bool) []lsp.CompletionItem {
	snippets := m.cfg.Snippets[m.cfg.Languages.Extensions[filepath.Ext(e.Path)].LanguageID]
	return completion.LocalItems(e, server, serverHasNothing, m.cfg.Settings.SuggestFileWords, snippets)
}

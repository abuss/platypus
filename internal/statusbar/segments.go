package statusbar

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"platypus/internal/editor"
	"platypus/internal/icons"
	"platypus/internal/theme"
)

const clockFormat = "15:04"

const (
	settingsAction    = "settings"
	paletteAction     = "palette"
	nextErrorAction   = "nextError"
	nextWarningAction = "nextWarning"
	lineEndingAction  = "toggleLineEnding"
	copyPathAction    = "copyFilePath"
	copyBranchAction  = "copyBranch"
	serverAction      = "explainServer"
)

func Settings() Segment {
	return Clickable(icons.UI().Settings, settingsAction, theme.Status)
}

func Palette() Segment {
	return Clickable(icons.Label(icons.UI().Palette, "Palette"), paletteAction, theme.StatusMuted)
}

func Clock(now time.Time) Segment {
	return Plain(icons.Label(icons.UI().Clock, now.Format(clockFormat)))
}

func Branch(name string, ahead, behind, changed int) Segment {
	if name == "" {
		return Segment{}
	}
	var counts []Part
	for _, count := range []struct {
		glyph, gitColor string
		n               int
	}{{icons.UI().Ahead, "added", ahead}, {icons.UI().Behind, "", behind}, {icons.UI().Changed, "modified", changed}} {
		if count.n > 0 {
			counts = append(counts, Part{Text: " "}, Part{Text: icons.Label(count.glyph, fmt.Sprint(count.n)), Color: gitColor(count.gitColor)})
		}
	}
	segment := copyable(icons.UI().Branch, []Part{{Text: name, Link: true}}, copyBranchAction, counts...)
	segment.Shrink = func(overflow int) Segment {
		if squeezed, ok := squeeze(name, overflow); ok {
			return Branch(squeezed, ahead, behind, changed)
		}
		if len(counts) > 0 {
			return Branch(name, 0, 0, 0)
		}
		return Segment{}
	}
	return segment
}

func gitColor(status string) lipgloss.TerminalColor {
	if status == "" {
		return theme.Accent
	}
	style, _ := theme.GitStatus(status)
	return style.GetForeground()
}

func copyable(glyph string, name []Part, action string, after ...Part) Segment {
	parts := append(append([]Part{{Text: glyph + " ", HoverText: icons.UI().Copy + " "}}, name...), after...)
	var text strings.Builder
	for _, p := range parts {
		text.WriteString(p.Text)
	}
	segment := Clickable(text.String(), action, dim())
	segment.Parts = parts
	return segment
}

func File(e *editor.Model, relativePath string) Segment {
	folder, name := filepath.Split(relativePath)
	path := []Part{{Text: folder, Link: true}, {Text: name, Link: true, Bold: true, Color: theme.Fg}}
	segment := copyable(icons.For(e.Path, false, false).Glyph, path, copyPathAction, Part{Text: editor.UnsavedMark(e.Buf.Dirty) + readOnlyMark(e.Buf.ReadOnly)})
	segment.Shrink = func(int) Segment { return File(e, shorterPath(relativePath)) }
	return segment
}

func readOnlyMark(readOnly bool) string {
	if readOnly {
		return " [RO]"
	}
	return ""
}

func Cursor(e *editor.Model) Segment {
	c := e.Buf.Cursor
	return Plain(fmt.Sprintf("%d:%d", c.Row+1, c.Col+1))
}

func Position(e *editor.Model) Segment { return Plain(e.DocPosition()) }

func Buffers(n int) Segment {
	if n == 1 {
		return Plain("1 buffer")
	}
	return Plain(fmt.Sprintf("%d buffers", n))
}

func Selected(n int) Segment {
	if n == 0 {
		return Segment{}
	}
	return Plain(fmt.Sprintf("%d selected", n))
}

func Symbol(e *editor.Model) Segment {
	scope, inside := e.ScopeAtCursor()
	if !inside {
		return Segment{}
	}
	return Plain(icons.Label(icons.UI().Symbol, scope.Name))
}

const (
	maxCrumbs     = 3
	maxPathCrumbs = 2
)

// Breadcrumb is the centered path and symbol chain, clipped from the head in
// narrow terminals so the innermost symbol survives.
func Breadcrumb(e *editor.Model, relativePath string) Segment {
	if relativePath == "" {
		return Segment{}
	}
	parts := strings.Split(relativePath, "/")
	if len(parts) > maxPathCrumbs {
		parts = parts[len(parts)-maxPathCrumbs:]
	}
	return crumb(append(parts, symbolCrumbs(e)...))
}

func crumb(crumbs []string) Segment {
	if len(crumbs) == 0 {
		return Segment{}
	}
	segment := Clickable(strings.Join(crumbs, " "+icons.UI().Breadcrumb+" "), copyPathAction, dim())
	segment.HoverIcon = icons.UI().Copy
	for i, text := range crumbs {
		if i > 0 {
			text = " " + icons.UI().Breadcrumb + " " + text
		}
		segment.Parts = append(segment.Parts, Part{Text: text})
	}
	segment.Shrink = func(overflow int) Segment {
		if len(crumbs) > 1 {
			return crumb(crumbs[1:])
		}
		return crumb([]string{clipHead(crumbs[0], lipgloss.Width(crumbs[0])-overflow)})
	}
	return segment
}

func symbolCrumbs(e *editor.Model) []string {
	row := e.Buf.Cursor.Row
	var inside []editor.Scope
	for _, s := range e.Scopes {
		if s.FirstRow <= row && row <= s.LastRow {
			inside = append(inside, s)
		}
	}
	slices.SortFunc(inside, func(a, b editor.Scope) int {
		return (a.LastRow - a.FirstRow) - (b.LastRow - b.FirstRow)
	})
	innermost := inside[:min(maxCrumbs, len(inside))]
	slices.Reverse(innermost)
	var names []string
	for _, s := range innermost {
		if len(names) == 0 || names[len(names)-1] != s.Name {
			names = append(names, s.Name)
		}
	}
	return names
}

func clipHead(text string, keep int) string {
	text = strings.TrimPrefix(text, ellipsis)
	if keep < 2 || lipgloss.Width(text) <= keep {
		return text
	}
	runes := []rune(text)
	total := 0
	for i := len(runes) - 1; i >= 0; i-- {
		total += runewidth.RuneWidth(runes[i])
		if total > keep-1 {
			return ellipsis + string(runes[i+1:])
		}
	}
	return text
}

func Diagnostics(e *editor.Model) Segment {
	var parts []Part
	var text strings.Builder
	for _, severity := range editor.Problems {
		index, total := e.ProblemPosition(severity)
		if total == 0 {
			continue
		}
		if len(parts) > 0 {
			parts = append(parts, Part{Text: " "})
		}
		parts = append(parts, Part{Text: icons.Label(severity.Glyph(), problemCount(index, total)), Color: severity.Color(), Action: nextActions[severity]})
	}
	if len(parts) == 0 {
		return Segment{}
	}
	for _, p := range parts {
		text.WriteString(p.Text)
	}
	return Segment{Text: text.String(), Style: theme.StatusMuted, Parts: parts, HoverIcon: icons.UI().Jump}
}

var nextActions = map[editor.Severity]string{editor.SevError: nextErrorAction, editor.SevWarning: nextWarningAction}

func problemCount(index, total int) string {
	if index == 0 {
		return fmt.Sprint(total)
	}
	return fmt.Sprintf("%0*d/%d", len(fmt.Sprint(total)), index, total)
}

func LineEnding(e *editor.Model) Segment {
	label := "LF"
	if e.Buf.UsesCRLF() {
		label = "CRLF"
	}
	return Clickable(label, lineEndingAction, theme.StatusMuted)
}

const serverLabel = "LSP"

func Server(state string, color lipgloss.TerminalColor) Segment {
	if state == "" {
		return Segment{}
	}
	segment := Clickable(serverLabel+" "+state, serverAction, dim())
	segment.Parts = []Part{{Text: serverLabel, Link: true}, {Text: " "}, {Text: state, Color: color}}
	return segment
}

func Language(e *editor.Model) Segment { return Plain(e.Language()) }

func Encoding(*editor.Model) Segment { return Plain("UTF-8") }

func ForEditor(active func() *editor.Model, segment func(*editor.Model) Segment) Source {
	return func() Segment {
		if e := active(); e != nil {
			return segment(e)
		}
		return Segment{}
	}
}

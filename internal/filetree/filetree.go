package filetree

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"platypus/internal/editor"
	"platypus/internal/git"
	"platypus/internal/icons"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

type Node struct {
	Path  string
	Depth int
	Dir   bool
}

type Model struct {
	Root         string
	ShowHidden   bool
	ShowIgnored  bool
	Nodes        []Node
	Cursor       int
	FirstVisible int
	Hover        int
	Active       string
	expanded     map[string]bool
	keymap       map[string]string
	gitStatuses  map[string]git.FileStatus
	problems     map[string]editor.ProblemCount
	worstInside  map[string]editor.Severity
	ignored      map[string]bool
	w, h         int
	filter       string
	allNodes     []Node // unfiltered; Nodes is the filtered view
}

func New(root string, showHidden bool, keymap map[string]string) *Model {
	m := &Model{Root: root, ShowHidden: showHidden, keymap: keymap, expanded: map[string]bool{}, Hover: -1}
	m.Refresh()
	return m
}

func (m *Model) isHidden(name, path string) bool {
	return !m.ShowHidden && strings.HasPrefix(name, ".") || !m.ShowIgnored && m.ignored[path]
}

func (m *Model) SetIgnored(ignored map[string]bool) {
	m.ignored = ignored
	m.Refresh()
}

func (m *Model) SetKeymap(keymap map[string]string) { m.keymap = keymap }

func (m *Model) SetSize(w, h int) { m.w, m.h = w, h }

func (m *Model) visibleRows() int { return max(1, m.h) }

func (m *Model) Refresh() {
	selected := m.CurrentPath()
	m.Nodes = nil
	m.walk(m.Root, 0)
	m.allNodes = slices.Clone(m.Nodes)
	m.Nodes = m.applyFilter(m.allNodes)
	if i := slices.IndexFunc(m.Nodes, func(n Node) bool { return n.Path == selected }); i >= 0 {
		m.Cursor = i
	}
	m.Cursor = max(0, min(m.Cursor, len(m.Nodes)-1))
}

// SetFilter sets a live filter string. Nodes is rebuilt to show only files
// whose base name contains the filter (case-insensitive) plus their ancestors.
// SetFilter("") restores the full view.
func (m *Model) SetFilter(s string) {
	m.filter = s
	selected := m.CurrentPath()
	m.Nodes = m.applyFilter(m.allNodes)
	if i := slices.IndexFunc(m.Nodes, func(n Node) bool { return n.Path == selected }); i >= 0 {
		m.Cursor = i
	}
	m.Cursor = max(0, min(m.Cursor, len(m.Nodes)-1))
	m.follow()
}

// Filter returns the active filter string.
func (m *Model) Filter() string { return m.filter }

// applyFilter returns allNodes unchanged when filter is empty; otherwise it
// returns only file nodes whose base name contains the filter
// (case-insensitive) together with every ancestor directory needed to show them.
func (m *Model) applyFilter(all []Node) []Node {
	if m.filter == "" {
		return all
	}
	lower := strings.ToLower(m.filter)
	// Mark ancestors of matching files.
	keep := make(map[string]bool)
	for _, n := range all {
		if !n.Dir && strings.Contains(strings.ToLower(filepath.Base(n.Path)), lower) {
			keep[n.Path] = true
			for dir := filepath.Dir(n.Path); strings.HasPrefix(dir, m.Root); dir = filepath.Dir(dir) {
				keep[dir] = true
				if dir == m.Root {
					break
				}
			}
		}
	}
	out := make([]Node, 0, len(keep))
	for _, n := range all {
		if keep[n.Path] {
			out = append(out, n)
		}
	}
	return out
}

func (m *Model) OpenDirs() []string {
	dirs := []string{m.Root}
	for _, n := range m.Nodes {
		if n.Dir && m.expanded[n.Path] {
			dirs = append(dirs, n.Path)
		}
	}
	return dirs
}

func (m *Model) walk(dir string, depth int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].IsDir() && !entries[j].IsDir() })
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		if m.isHidden(e.Name(), p) {
			continue
		}
		m.Nodes = append(m.Nodes, Node{p, depth, e.IsDir()})
		if e.IsDir() && m.expanded[p] {
			m.walk(p, depth+1)
		}
	}
}

func (m *Model) follow() {
	if m.Cursor < m.FirstVisible {
		m.FirstVisible = m.Cursor
	} else if m.Cursor >= m.FirstVisible+m.visibleRows() {
		m.FirstVisible = m.Cursor - m.visibleRows() + 1
	}
}

func (m *Model) Scroll(d int) {
	m.FirstVisible = max(0, min(m.FirstVisible+d, len(m.Nodes)-m.visibleRows()))
}

func (m *Model) Activate(i int) (open string) {
	if i < 0 || i >= len(m.Nodes) {
		return ""
	}
	m.Cursor = i
	n := m.Nodes[i]
	if !n.Dir {
		return n.Path
	}
	m.expanded[n.Path] = !m.expanded[n.Path]
	m.Refresh()
	return ""
}

var actions = map[string]func(m *Model) (open string){
	"up":               func(m *Model) string { return m.moveCursor(-1) },
	"down":             func(m *Model) string { return m.moveCursor(1) },
	"pageUp":           func(m *Model) string { return m.moveCursor(-m.visibleRows()) },
	"pageDown":         func(m *Model) string { return m.moveCursor(m.visibleRows()) },
	"toggleOrOpen":     (*Model).toggleOrOpen,
	"expandOrOpen":     (*Model).expandOrOpen,
	"collapseOrParent": (*Model).collapseOrParent,
	"reroot":           (*Model).reroot,
}

func (m *Model) Key(k string) (open string) {
	action, bound := actions[m.keymap[k]]
	if !bound || len(m.Nodes) == 0 {
		return ""
	}
	open = action(m)
	m.follow()
	return open
}

func (m *Model) current() Node { return m.Nodes[m.Cursor] }

func (m *Model) CurrentPath() string {
	if len(m.Nodes) == 0 {
		return m.Root
	}
	return m.current().Path
}

func (m *Model) CursorRow() int { return m.Cursor - m.FirstVisible }

func (m *Model) Reveal(path string) {
	for dir := filepath.Dir(path); strings.HasPrefix(dir, m.Root) && dir != m.Root; dir = filepath.Dir(dir) {
		m.expanded[dir] = true
	}
	m.Refresh()
	if i := slices.IndexFunc(m.Nodes, func(n Node) bool { return n.Path == path }); i >= 0 {
		m.Cursor = i
	}
	m.follow()
}

func (m *Model) moveCursor(delta int) string {
	m.Cursor = max(0, min(m.Cursor+delta, len(m.Nodes)-1))
	return ""
}

func (m *Model) toggleOrOpen() string {
	return m.Activate(m.Cursor)
}

func (m *Model) expandOrOpen() string {
	if m.current().Dir && m.expanded[m.current().Path] {
		return ""
	}
	return m.Activate(m.Cursor)
}

func (m *Model) collapseOrParent() string {
	if m.current().Dir && m.expanded[m.current().Path] {
		return m.Activate(m.Cursor)
	}
	if parent := m.parent(m.Cursor); parent >= 0 {
		m.Cursor = parent
	}
	return ""
}

// reroot makes the selected dir the new tree root, like :cd (REFERENCE).
func (m *Model) reroot() string {
	dir := m.CurrentPath()
	if !m.current().Dir {
		dir = filepath.Dir(dir)
	}
	m.Root = dir
	m.Cursor = 0
	m.Refresh()
	return ""
}

func (m *Model) parent(i int) int {
	for j := i - 1; j >= 0; j-- {
		if m.Nodes[j].Depth < m.Nodes[i].Depth {
			return j
		}
	}
	return -1
}

func (m *Model) NodeAt(y int) int {
	i := m.FirstVisible + y
	if y < 0 || i >= len(m.Nodes) {
		return -1
	}
	return i
}

const noChevron = "  "

func (m *Model) View(focused bool) string {
	var lines []string
	for i := m.FirstVisible; i < len(m.Nodes) && len(lines) < m.h; i++ {
		lines = append(lines, m.row(i, focused))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) row(i int, focused bool) string {
	n := m.Nodes[i]
	style, bg := m.rowStyle(i, focused)
	gitName, gitBadge := m.gitStyle(n, m.dimmed(n, style))
	badges := m.badges(n, style, gitName.Render(gitBadge))
	prefix := strings.Repeat("  ", n.Depth) + " " + m.chevron(n)
	icon := icons.For(n.Path, n.Dir, m.expanded[n.Path])
	nameWidth := m.w - lipgloss.Width(prefix) - 3 - lipgloss.Width(badges) - 1
	name := truncate(filepath.Base(n.Path), nameWidth)
	nameRendered := m.renderName(name, n.Dir, m.problemColor(n, gitName))
	gap := strings.Repeat(" ", max(1, nameWidth-lipgloss.Width(name)+1))
	return style.Render(prefix) + icon.Render(bg) + nameRendered + style.Render(gap) + badges + style.Render(" ")
}

// renderName renders the filename, underlining the filter match when active.
func (m *Model) renderName(name string, isDir bool, nameStyle lipgloss.Style) string {
	if m.filter == "" || isDir {
		return nameStyle.Render(" " + name)
	}
	lower := strings.ToLower(name)
	idx := strings.Index(lower, strings.ToLower(m.filter))
	if idx < 0 {
		return nameStyle.Render(" " + name)
	}
	pre := " " + name[:idx]
	hit := name[idx : idx+len(m.filter)]
	post := name[idx+len(m.filter):]
	return nameStyle.Render(pre) + nameStyle.Underline(true).Render(hit) + nameStyle.Render(post)
}

func (m *Model) dimmed(n Node, style lipgloss.Style) lipgloss.Style {
	if strings.HasPrefix(filepath.Base(n.Path), ".") || m.ignored[n.Path] {
		return style.Foreground(theme.Muted).Italic(true)
	}
	return style
}

func (m *Model) gitStyle(n Node, row lipgloss.Style) (lipgloss.Style, string) {
	status := m.gitStatuses[n.Path]
	if status == git.Unmodified {
		return row, ""
	}
	color, badge := theme.GitStatus(status.String())
	if n.Dir {
		badge = ""
	}
	return row.Foreground(color.GetForeground()), badge
}

func (m *Model) problemColor(n Node, name lipgloss.Style) lipgloss.Style {
	if worst := m.worstInside[n.Path]; worst != 0 {
		return name.Foreground(worst.Color())
	}
	return name
}

func (m *Model) badges(n Node, row lipgloss.Style, gitBadge string) string {
	var parts []string
	for _, severity := range editor.Problems {
		if count := m.problems[n.Path].Of(severity); count > 0 {
			parts = append(parts, ui.Count(severity.Glyph(), fmt.Sprint(count), severity.Color(), row))
		}
	}
	if gitBadge != "" {
		parts = append(parts, gitBadge)
	}
	return strings.Join(parts, row.Render(" "))
}

func (m *Model) SetProblems(problems map[string]editor.ProblemCount) {
	m.problems, m.worstInside = map[string]editor.ProblemCount{}, map[string]editor.Severity{}
	for path, count := range problems {
		m.problems[path] = count
		worst := count.Worst()
		for at := path; strings.HasPrefix(at, m.Root) && at != m.Root; at = filepath.Dir(at) {
			if seen := m.worstInside[at]; seen == 0 || worst < seen {
				m.worstInside[at] = worst
			}
		}
	}
}

func (m *Model) SetGitStatuses(statuses map[string]git.FileStatus) {
	m.gitStatuses = map[string]git.FileStatus{}
	for path, status := range statuses {
		m.gitStatuses[path] = status
		m.markParents(path, status)
	}
}

func (m *Model) markParents(path string, status git.FileStatus) {
	for dir := filepath.Dir(path); strings.HasPrefix(dir, m.Root) && dir != m.Root; dir = filepath.Dir(dir) {
		m.gitStatuses[dir] = max(m.gitStatuses[dir], status)
	}
}

func (m *Model) chevron(n Node) string {
	switch {
	case !n.Dir:
		return noChevron
	case m.expanded[n.Path]:
		return icons.UI().Expanded + " "
	default:
		return icons.UI().Collapsed + " "
	}
}

func (m *Model) rowStyle(i int, focused bool) (lipgloss.Style, lipgloss.TerminalColor) {
	switch {
	case i == m.Cursor && focused, m.Nodes[i].Path == m.Active:
		return theme.TreeSel, theme.SelBg
	case i == m.Cursor || i == m.Hover:
		return theme.TreeHover, theme.HoverBg
	default:
		return lipgloss.NewStyle(), lipgloss.NoColor{}
	}
}

func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > w-1 {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

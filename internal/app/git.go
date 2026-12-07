package app

import (
	"maps"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/git"
)

type (
	gitStatusMsg struct {
		statuses map[string]git.FileStatus
		ignored  map[string]bool
		branch   string
		ahead    int
		behind   int
		err      error
	}
	gitLinesMsg struct {
		path  string
		lines map[int]git.LineChange
	}
	diffMsg struct {
		path, text string
		err        error
	}
)

func (m *Model) refreshGitStatus() tea.Cmd {
	root := m.tree.Root
	return func() tea.Msg {
		statuses, err := git.Statuses(root)
		ahead, behind := git.AheadBehind(root)
		return gitStatusMsg{statuses, git.Ignored(root), git.Branch(root), ahead, behind, err}
	}
}

func refreshGitLines(e *editor.Model) tea.Cmd {
	if e == nil || e.Buf.ReadOnly {
		return nil
	}
	path := e.Path
	return func() tea.Msg {
		lines, _ := git.LineChanges(path)
		return gitLinesMsg{path, lines}
	}
}

func (m *Model) refreshGit() tea.Cmd {
	return tea.Batch(m.refreshGitStatus(), refreshGitLines(m.activeEditor()))
}

func (m *Model) gotGitStatus(msg gitStatusMsg) {
	m.gitBranch = msg.branch
	m.gitAhead, m.gitBehind, m.gitChanged = msg.ahead, msg.behind, len(msg.statuses)
	if !maps.Equal(msg.ignored, m.lastIgnored) {
		m.lastIgnored = msg.ignored
		m.tree.SetIgnored(msg.ignored)
	}
	if msg.err == nil {
		m.tree.SetGitStatuses(msg.statuses)
	}
}

func (m *Model) gotGitLines(msg gitLinesMsg) {
	for _, e := range m.tabs.Editors {
		if e.Path == msg.path {
			e.GitLines = msg.lines
		}
	}
}

func (m *Model) showDiff(e *editor.Model) tea.Cmd {
	path := e.Path
	return func() tea.Msg {
		text, err := git.Diff(path)
		return diffMsg{path, text, err}
	}
}

func (m *Model) gotDiff(msg diffMsg) {
	if msg.err != nil {
		m.status = msg.err.Error()
		return
	}
	m.openReadOnly(msg.path+".diff", msg.text)
}

func (m *Model) openReadOnly(name, content string) {
	m.closeTabNamed(name)
	e := editor.New(name, content, m.cfg.ResolvedSettings(), m.cfg.Keymap.Editor)
	e.Buf.ReadOnly = true
	m.tabs.Add(e)
	m.resize()
	m.setFocus(focusEditor)
}

func (m *Model) closeTabNamed(name string) {
	if i, open := m.tabs.Find(name); open {
		m.closeTab(i, "")
	}
}

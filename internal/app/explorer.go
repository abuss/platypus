package app

import (
	"path/filepath"
	"slices"
	"platypus/internal/preview"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/files"
	"platypus/internal/filetree"
	"platypus/internal/menu"
	"platypus/internal/palette"
	"platypus/internal/prompt"
)

type explorerAction func(m *Model, target string) tea.Cmd

var explorerActions = map[string]explorerAction{
	"newFile":       (*Model).askNewFile,
	"newFolder":     (*Model).askNewFolder,
	"rename":        (*Model).askRename,
	"delete":        (*Model).askDelete,
	"confirmDelete": (*Model).moveToTrash,
	"copyPath":      func(m *Model, target string) tea.Cmd { return m.copyFromTree(copiedFullPath, target, target) },
	"copyRelativePath": func(m *Model, target string) tea.Cmd {
		return m.copyFromTree(copiedRelativePath, m.rel(target), target)
	},
	"findInFolder": func(m *Model, target string) tea.Cmd {
		return m.openPaletteIn(palette.SearchPrefix, files.FolderOf(target))
	},
	"findInFiles":  func(m *Model, _ string) tea.Cmd { return m.openPaletteIn(palette.SearchPrefix, m.tree.Root) },
	"toggleHidden": func(m *Model, _ string) tea.Cmd { m.toggleHiddenFiles(); return nil },
}

func (m *Model) openMenu(items []config.MenuItem, shortcuts map[string]string, target string, x, y int) {
	m.explorerTarget = target
	m.menu = menu.New(items, shortcuts, x, y)
	m.menu.SetChecked(m.menuToggles())
	m.menu.X = max(0, min(x, m.w-m.menu.Width()))
	m.menu.Y = max(0, min(y, m.h-1-m.menu.Height()))
}

func (m *Model) openExplorerMenu(msg tea.MouseMsg) {
	i := m.tree.NodeAt(msg.Y - treeTop)
	if i < 0 {
		m.openMenu(m.cfg.Menus.ExplorerEmpty, m.shortcuts(m.cfg.Keymap.Tree), m.tree.Root, msg.X, msg.Y)
		return
	}
	m.tree.Cursor = i
	m.openMenu(m.cfg.Menus.ExplorerItem, m.shortcuts(m.cfg.Keymap.Tree), m.tree.Nodes[i].Path, msg.X, msg.Y)
}

func (m *Model) menuKey(msg tea.KeyMsg) tea.Cmd {
	return m.closeMenuIfDone(m.menu.Key(msg))
}

func (m *Model) menuMouse(msg tea.MouseMsg) tea.Cmd {
	return m.closeMenuIfDone(m.menu.Mouse(msg))
}

func (m *Model) closeMenuIfDone(action string, done bool) tea.Cmd {
	if !done {
		return nil
	}
	if m.menu.IsToggle(action) {
		cmd := m.runAction(action)
		m.menu.SetChecked(m.menuToggles())
		return cmd
	}
	m.menu = nil
	m.menuBar.Close()
	return m.runAction(action)
}

func (m *Model) menuToggles() map[string]bool {
	toggles := map[string]bool{"toggleHidden": m.cfg.Settings.ShowHiddenFiles}
	if e := m.activeEditor(); e != nil {
		toggles["toggleLineEnding"] = e.Buf.UsesCRLF()
	}
	if e := m.activeEditor(); e != nil && preview.Supports(e.Path) {
		toggles["togglePreview"] = m.preview(e) != nil
	}
	return toggles
}

func (m *Model) runAction(action string) tea.Cmd {
	if run, ok := explorerActions[action]; ok {
		return run(m, m.explorerTarget)
	}
	if command, ok := commands[action]; ok {
		return command(m, m.activeEditor(), "")
	}
	return m.runEditorAction(action)
}

func (m *Model) runEditorAction(action string) tea.Cmd {
	if e := m.activeEditor(); e != nil {
		e.Run(action)
	}
	return nil
}

func (m *Model) ask(title, initial string, apply func(value string) tea.Cmd) {
	m.prompt, m.applyPrompt = prompt.New(title, initial), apply
}

func (m *Model) promptKey(msg tea.KeyMsg) tea.Cmd {
	value, submitted := m.prompt.Update(msg)
	if !m.prompt.Done() {
		return nil
	}
	apply := m.applyPrompt
	m.prompt, m.applyPrompt = nil, nil
	if !submitted {
		return nil
	}
	return apply(value)
}

func (m *Model) askNewFile(target string) tea.Cmd {
	m.ask("New file", "", func(name string) tea.Cmd { return m.createFile(files.FolderOf(target), name) })
	return nil
}

func (m *Model) askNewFolder(target string) tea.Cmd {
	m.ask("New folder", "", func(name string) tea.Cmd { return m.createFolder(files.FolderOf(target), name) })
	return nil
}

func (m *Model) askRename(target string) tea.Cmd {
	m.ask("Rename", filepath.Base(target), func(name string) tea.Cmd { return m.rename(target, name) })
	return nil
}

func (m *Model) askDelete(target string) tea.Cmd {
	x, y := m.sidebarWidth()/2, treeTop+m.tree.CursorRow()
	m.openMenu(m.cfg.Menus.ConfirmDelete, nil, target, x, y)
	return nil
}

func (m *Model) createFile(dir, name string) tea.Cmd {
	path, err := files.CreateFile(dir, name)
	if err != nil {
		m.status = err.Error()
		return nil
	}
	m.tree.Reveal(path)
	return tea.Batch(m.Open(path), m.refreshGit())
}

func (m *Model) createFolder(dir, name string) tea.Cmd {
	path, err := files.CreateFolder(dir, name)
	if err != nil {
		m.status = err.Error()
		return nil
	}
	m.tree.Reveal(path)
	return nil
}

func (m *Model) rename(target, name string) tea.Cmd {
	renamed, err := files.Rename(target, name)
	if err != nil {
		m.status = err.Error()
		return nil
	}
	m.retargetTabs(target, renamed)
	m.tree.Reveal(renamed)
	return m.refreshGit()
}

func (m *Model) retargetTabs(from, to string) {
	for _, e := range m.tabs.Editors {
		if moved, ok := files.Moved(e.Path, from, to); ok {
			m.lsp.Forget(e)
			e.Path = moved
		}
	}
}

func (m *Model) moveToTrash(target string) tea.Cmd {
	if err := files.MoveToTrash(target, m.trashDir); err != nil {
		m.status = err.Error()
		return nil
	}
	m.tree.Refresh()
	m.status = ""
	return m.refreshGit()
}

const (
	copiedFullPath     = "Copied full path"
	copiedCode         = "Copied code"
	copiedRelativePath = "Copied relative path"
	copiedBranch       = "Copied branch name"
)

func (m *Model) copyText(label, text string, x, y int) tea.Cmd {
	if err := m.clip.WriteAll(text); err != nil {
		m.status = "copy failed: " + err.Error()
		return nil
	}
	return m.toast.Show(label, x, y)
}

func (m *Model) copyFromTree(label, text, target string) tea.Cmd {
	row := max(0, slices.IndexFunc(m.tree.Nodes, func(n filetree.Node) bool { return n.Path == target }))
	return m.copyText(label, text, sidebarPadding, treeTop+row-m.tree.FirstVisible)
}

func (m *Model) copyFromFooter(label, text, action string) tea.Cmd {
	span, shown := m.statusBar.SpanOf(action)
	if !shown {
		return m.copyText(label, text, barPadding, m.h-1)
	}
	return m.copyText(label, text, span.Start+1, m.h-1)
}

func (m *Model) toggleHiddenFiles() {
	s := m.cfg.Settings
	s.ShowHiddenFiles = !s.ShowHiddenFiles
	m.applySettings(s)
}

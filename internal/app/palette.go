package app

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/buffer"
	"platypus/internal/langserver"
	"platypus/internal/palette"
	"platypus/internal/recent"
	"platypus/internal/search"
	"platypus/internal/settings"
	"platypus/internal/ui"
)

const (
	settingHint   = "setting"
	paletteMargin = 4
	paletteWidth  = 80
	paletteHeight = 18
)

func (m *Model) openPalette(prefix string) tea.Cmd {
	return m.openPaletteIn(prefix, m.tree.Root)
}

// openPaletteIn opens the palette with its text search looking in folder.
func (m *Model) openPaletteIn(prefix, folder string) tea.Cmd {
	m.clearHover()
	m.search = search.New(m.tree.Root, folder)
	m.palette = palette.New(palette.Sources{
		Files:       palette.ProjectFiles(m.tree.Root, m.skipInPalette),
		Recent:      m.shownRecents(),
		Commands:    m.paletteCommands(),
		Buffers:     m.openBuffers(),
		SearchScope: m.folderName(folder),
	}, prefix)
	if e := m.activeEditor(); e != nil {
		return m.lsp.Symbols(e)
	}
	return nil
}

func (m *Model) folderName(folder string) string {
	if folder == m.tree.Root {
		return filepath.Base(folder) + "/"
	}
	return m.rel(folder) + "/"
}

func (m *Model) showFound(found search.FoundMsg) {
	if m.palette == nil {
		return
	}
	if m.foundFor != found.Query {
		m.foundFor, m.foundMatches = found.Query, nil
	}
	m.foundMatches = append(m.foundMatches, found.Matches...)
	entries := make([]palette.Entry, len(m.foundMatches))
	for i, match := range m.foundMatches {
		entries[i] = palette.Entry{Label: fmt.Sprintf("%s:%d  %s", match.Path, match.Line, match.Text), Path: match.Path, Line: match.Line, Col: match.Col}
	}
	m.palette.SetFound(found.Query, entries)
}

// openRecentPalette opens the palette showing only recent files.
func (m *Model) openRecentPalette() tea.Cmd {
	m.clearHover()
	m.search = search.New(m.tree.Root, m.tree.Root)
	m.palette = palette.New(palette.Sources{
		Files:       m.shownRecents(),
		Recent:      m.shownRecents(),
		Commands:    m.paletteCommands(),
		Buffers:     m.openBuffers(),
		SearchScope: m.folderName(m.tree.Root),
	}, "")
	return nil
}

func (m *Model) openGlobalSearch() tea.Cmd {
	return m.openPaletteIn(palette.SearchPrefix, m.tree.Root)
}

func (m *Model) paletteButtonMouse(msg tea.MouseMsg) tea.Cmd {
	m.paletteButtonHover = true
	if ui.IsLeftClick(msg) {
		return m.openPalette("")
	}
	return nil
}

func (m *Model) skipInPalette(name, path string) bool {
	return name == ".git" || strings.HasPrefix(name, ".") && !m.cfg.Settings.ShowHiddenFiles || m.lastIgnored[path] && !m.cfg.Settings.ShowIgnored
}

func (m *Model) paletteCommands() []palette.Entry {
	hints := m.commandKeyHints()
	toggles := m.menuToggles()
	var entries []palette.Entry
	for _, item := range m.cfg.Menus.Palette {
		checked, toggle := toggles[item.Action]
		hint := hints[item.Action]
		entries = append(entries, palette.Entry{Label: item.Label, Hint: hint, Action: item.Action, Toggle: toggle, Checked: checked})
	}
	for _, option := range settings.New(m.settingsConfig(), m.settingChoiceSets()).Options() {
		entries = append(entries, palette.Entry{Label: option.Label, Hint: settingHint, Setting: option.Key, Value: option.Value, Toggle: option.Toggle, Checked: option.On})
	}
	return entries
}

// commandKeyHints builds an inverted map from action name to display key hint,
// merging the global and editor keymaps (global takes priority).
func (m *Model) commandKeyHints() map[string]string {
	hints := make(map[string]string)
	// Editor keymap first (lower priority).
	for k, action := range m.cfg.Keymap.Editor {
		if _, exists := hints[action]; !exists {
			hints[action] = formatKeyHint(k)
		}
	}
	// Global keymap overrides editor keymap.
	for k, action := range m.cfg.Keymap.Global {
		hints[action] = formatKeyHint(k)
	}
	return hints
}

// formatKeyHint converts a keymap key string like "ctrl+s" to a display form like "C-s".
func formatKeyHint(k string) string {
	k = strings.ReplaceAll(k, "ctrl+", "C-")
	k = strings.ReplaceAll(k, "alt+", "A-")
	k = strings.ReplaceAll(k, "shift+", "S-")
	return k
}

func (m *Model) openBuffers() []string {
	buffers := make([]string, len(m.tabs.Editors))
	for i, e := range m.tabs.Editors {
		buffers[i] = m.rel(e.Path)
	}
	return buffers
}

func (m *Model) rememberRecent(path string) {
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	// REFERENCE: recents store canonical paths, so a file and its symlink share one entry.
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	m.recent = recent.Remember(m.recent, path)
	if m.recentPath != "" {
		recent.Save(m.recentPath, m.recent)
	}
}

// shownRecents lists the recent files relative to the folder, like the palette's file list.
func (m *Model) shownRecents() []string {
	shown := make([]string, len(m.recent))
	for i, path := range m.recent {
		shown[i] = m.rel(path)
	}
	return shown
}

func (m *Model) showSymbols(found *langserver.Symbols) {
	e := m.activeEditor()
	if m.palette == nil || e == nil || e.Path != found.Path {
		return
	}
	entries := make([]palette.Entry, len(found.Items))
	for i, s := range found.Items {
		entries[i] = palette.Entry{Label: s.Name, Hint: s.Kind, Line: s.Position.Line + 1, Col: s.Position.Character}
	}
	m.palette.SetSymbols(entries)
}

func (m *Model) paletteInput(msg tea.Msg) tea.Cmd {
	chosen, done := m.palette.Update(msg)
	if !done {
		query, _ := m.palette.SearchQuery()
		if symbols, ok := m.palette.SymbolsQuery(); ok && symbols != "" {
			if e := m.activeEditor(); e != nil {
				return tea.Batch(m.search.For(query), m.lsp.WorkspaceSymbols(e, symbols))
			}
		}
		return m.search.For(query)
	}
	m.palette = nil
	m.search.Stop()
	return m.runPaletteEntry(chosen)
}

func (m *Model) runPaletteEntry(e palette.Entry) tea.Cmd {
	switch {
	case e.Path != "":
		opened := m.Open(m.absolute(e.Path))
		if e.Line > 0 {
			m.goTo(e.Line, e.Col)
		}
		return opened
	case e.Action != "":
		m.explorerTarget = m.tree.CurrentPath()
		return m.runAction(e.Action)
	case e.Buffer != "":
		return m.Open(m.absolute(e.Buffer))
	case e.Setting != "":
		before := m.cfg.Settings
		m.applySettings(settings.New(m.settingsConfig(), m.settingChoiceSets()).With(e.Setting, e.Value))
		return repaintIfRecolored(before, m.cfg.Settings)
	case e.Line > 0:
		m.goTo(e.Line, e.Col)
	}
	return nil
}

// absolute anchors a palette path at the folder, unless it is already absolute.
func (m *Model) absolute(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(m.tree.Root, path)
}

func (m *Model) goTo(line, utf16Col int) {
	if e := m.activeEditor(); e != nil {
		row := line - 1
		e.GoTo(buffer.Pos{Row: row, Col: e.Buf.RuneCol(row, utf16Col)})
		m.setFocus(focusEditor)
	}
}

func (m *Model) placePalette(screen string) string {
	width := min(paletteWidth, m.w-paletteMargin)
	x, y := (m.w-width)/2, menuBarHeight
	m.palette.SetBounds(x, y, width, min(paletteHeight, m.h-menuBarHeight-footerGap-1))
	return ui.Overlay(screen, m.palette.View(), x, y)
}

package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"platypus/internal/app/menubar"
	"platypus/internal/ui"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/completion"
	"platypus/internal/confirm"
	"platypus/internal/editor"
	"platypus/internal/files"
	"platypus/internal/filetree"
	"platypus/internal/findbar"
	"platypus/internal/git"
	"platypus/internal/icons"
	"platypus/internal/langserver"
	"platypus/internal/lsp"
	"platypus/internal/media"
	"platypus/internal/menu"
	"platypus/internal/palette"
	"platypus/internal/preview"
	"platypus/internal/prompt"
	"platypus/internal/recent"
	"platypus/internal/search"
	"platypus/internal/settings"
	"platypus/internal/snippet"
	"platypus/internal/statusbar"
	"platypus/internal/tabs"
	"platypus/internal/terminal"
	"platypus/internal/theme"
	"platypus/internal/toast"
	"platypus/internal/update"
	"platypus/internal/watch"
)

type focus int

const (
	focusTree focus = iota
	focusEditor
	focusFind
)

// Mode is the editing state: typing is always insert-in-place in Edit mode;
// Action mode dispatches selection and range commands.
type Mode int

const (
	ModeEdit Mode = iota
	ModeAction
)

func (m Mode) String() string {
	if m == ModeAction {
		return "ACTION"
	}
	return "EDIT"
}

type Clipboard interface {
	ReadAll() (string, error)
	WriteAll(string) error
}

type Model struct {
	Mode      Mode
	pending   string
	keyDebug  bool
	suspendFn func()

	terminal        *terminal.Pane
	terminalVisible bool
	sidebarVisible  bool
	terminalHeight  int
	terminalCols    int
	terminalRows    int

	tree                   *filetree.Model
	tabs                   *tabs.Bar
	focus                  focus
	findBar                findbar.Bar
	lastFind               string
	status                 string
	awaitingConfirmation   string
	clip                   Clipboard
	w, h                   int
	menuBar                menubar.Bar
	statusBar              statusbar.Bar
	gitBranch              string
	gitAhead, gitBehind    int
	gitChanged             int
	lastIgnored            map[string]bool
	previews               *preview.Set
	sidebarDrag            int
	gapHover               bool
	paletteButtonHover     bool
	settingsBackHover      bool
	pointer                string
	pointerNames           map[string]string
	plainGlyphs            func(string) string
	recent                 []string
	recentPath             string
	toast                  toast.Toast
	treeClicks             ui.DoubleClick
	launch                 func(target string) error
	viewers                map[*editor.Model]*media.Viewer
	tabClicks              ui.DoubleClick
	cfg                    *config.Config
	startup                tea.Cmd
	settings               *settings.Panel
	menu                   *menu.Model
	palette                *palette.Model
	mediaFiles             bool
	search                 *search.Search
	walk                   *walk
	foundFor               string
	foundMatches           []search.Match
	prompt                 *prompt.Model
	applyPrompt            func(value string) tea.Cmd
	explorerTarget         string
	trashDir               string
	lsp                    *langserver.Session
	watcher                *watch.Watcher
	gitDirs                []string
	pendingInstall         lsp.Server
	version                string
	pendingUpdate          *update.AvailableMsg
	chosenUpdate           *update.AvailableMsg
	installingUpdate       bool
	confirm                *confirm.Dialog
	completion             *completion.Model
	completionStart        buffer.Pos
	snippet                *snippet.Session
	pendingAccept          pendingAccept
	completionDocsHidden   bool
	signature              *langserver.Hint
	lazygitVisible         bool
	lazygitPane            *terminal.Pane
	lazygitCols            int
	lazygitRows            int
	treeFilter             string
	pendingExternalChange  *editor.Model
	pendingExternalContent string
	pickerActions          []lsp.CodeAction
	pickerDiags            []editor.Diag
	navStack               []navJump
	pickerTitle            string
}

type navJump struct {
	path           string
	from, to       buffer.Pos
	hadSelection   bool
	selectionStart buffer.Pos
	selectionEnd   buffer.Pos
}

// UsePlainGlyphs draws every Nerd Font icon as a plain symbol, for terminals that lack them.
func (m *Model) UsePlainGlyphs() { m.plainGlyphs = icons.PlainGlyphs(m.cfg.PlainGlyphs) }

func New(root string, clip Clipboard, cfg *config.Config) *Model {
	m := &Model{tree: filetree.New(root, cfg.Settings.ShowHiddenFiles, cfg.Keymap.Tree), clip: clip, cfg: cfg, lsp: langserver.New(root), tabs: tabs.New(), menuBar: menubar.New(menuTitles(cfg)), previews: preview.NewSet(), sidebarDrag: -1, trashDir: files.TrashDir(), launch: launchWithSystem, viewers: map[*editor.Model]*media.Viewer{}, watcher: watch.New(), gitDirs: git.WatchDirs(root), mediaFiles: media.ShowsMediaFiles(), terminalHeight: 10, sidebarVisible: true, Mode: ModeEdit, suspendFn: defaultSuspend, keyDebug: os.Getenv("PLATYPUS_KEYDEBUG") == "1"}
	m.tree.ShowIgnored = cfg.Settings.ShowIgnored
	theme.Apply(cfg.Theme)
	m.status = cfg.ThemeWarning
	icons.Configure(cfg.Icons)
	lsp.Configure(cfg.Languages)
	media.SetQuality(cfg.Settings.MediaQuality)
	m.watcher.Watch(append(m.tree.OpenDirs(), m.gitDirs...))
	return m
}

const minEditorWidth = 30

func (m *Model) sidebarWidth() int {
	if !m.sidebarVisible {
		return 0
	}
	return max(m.minSidebarWidth(), min(m.cfg.Settings.SidebarWidth, m.w-paneGap-minEditorWidth))
}

const (
	sidebarPadding      = barPadding + menuTitlePadding
	paneGap             = 3
	headerGap           = 1
	footerGap           = 1
	bodyTop             = menuBarHeight + headerGap
	sidebarHeaderHeight = 2
	treeTop             = bodyTop + sidebarHeaderHeight
	editorTop           = bodyTop
)

func (m *Model) editorX() int {
	if !m.sidebarVisible {
		return 0
	}
	return m.sidebarWidth() + paneGap
}

func (m *Model) bodyHeight() int { return max(0, m.h-bodyTop-footerGap-2) }

func (m *Model) activeEditor() *editor.Model {
	return m.tabs.Current()
}

func (m *Model) setFocus(f focus) {
	if f != focusTree && m.activeEditor() == nil {
		f = focusTree
	}
	if m.focus == focusFind && f != focusFind {
		m.endWalk()
	}
	m.focus = f
}

func (m *Model) terminalPaneHeight(bodyH int) int {
	if !m.terminalVisible || m.terminal == nil {
		return 0
	}
	return max(3, min(m.terminalHeight, bodyH-3))
}

func (m *Model) resize() {
	m.tree.SetSize(m.sidebarWidth()-sidebarPadding, m.bodyHeight()-sidebarHeaderHeight)
	bodyH := m.bodyHeight()
	editorH := bodyH
	if paneH := m.terminalPaneHeight(bodyH); paneH > 0 {
		editorH = max(1, bodyH-paneH-1)
	}
	for _, t := range m.tabs.Editors {
		t.SetSize(m.w-m.editorX(), editorH)
	}
}

func (m *Model) Open(path string) tea.Cmd { return m.open(path, false) }

func (m *Model) open(path string, preview bool) tea.Cmd {
	m.settings = nil
	if i, open := m.tabs.Find(path); open {
		m.tabs.Active = i
		if !preview {
			m.tabs.Pin(i)
		}
		m.setFocus(focusEditor)
		m.rememberRecent(path)
		return nil
	}
	loaded, err := m.load(path, preview)
	if err != nil {
		m.status = err.Error()
		return nil
	}
	m.rememberRecent(path)
	m.status = ""
	e := m.activeEditor()
	return tea.Batch(m.lsp.Opened(e), refreshGitLines(e), loaded)
}

func (m *Model) load(path string, preview bool) (tea.Cmd, error) {
	if media.IsMedia(path) {
		return m.openMedia(path, preview), nil
	}
	if !editor.IsTextFormat(path, m.cfg.Languages.PlainText) {
		m.openViewer(path, media.Unsupported(path), preview)
		return nil, nil
	}
	data, err := m.readOpenable(path)
	if err != nil {
		return nil, err
	}
	if isBinary(data) {
		m.openViewer(path, media.Unsupported(path), preview)
		return nil, nil
	}
	e := editor.New(path, string(data), m.cfg.Settings, m.cfg.Keymap.Editor)
	m.addTab(e, preview)
	m.previews.Opened(e)
	m.resize()
	m.setFocus(focusEditor)
	return nil, nil
}

const binarySniffBytes = 8000

func (m *Model) readOpenable(path string) ([]byte, error) {
	if err := m.checkSize(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func isBinary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), binarySniffBytes)], 0) >= 0
}

func (m *Model) checkSize(path string) error {
	info, err := os.Stat(path)
	if err == nil && info.Size() > m.cfg.Settings.MaxFileBytes {
		err = fmt.Errorf("%s is too large to open", filepath.Base(path))
	}
	return err
}

func (m *Model) addTab(e *editor.Model, preview bool) {
	if !preview {
		m.tabs.Add(e)
		return
	}
	if replaced := m.tabs.AddPreview(e); replaced != nil {
		m.forget(replaced)
	}
}

func (m *Model) pinEditedPreview() {
	if e := m.activeEditor(); e != nil && e.Buf.Dirty {
		m.tabs.Pin(m.tabs.Active)
	}
}

func (m *Model) save(e *editor.Model) tea.Cmd {
	if e.Buf.ReadOnly {
		m.status = "read-only view, nothing to save"
		return nil
	}
	if m.cfg.Settings.FormatOnSave {
		if cmd := m.lsp.FormatForSave(e, m.cfg.Settings.TabWidth); cmd != nil {
			return cmd
		}
	}
	return m.write(e)
}

func (m *Model) write(e *editor.Model) tea.Cmd {
	if err := os.WriteFile(e.Path, []byte(e.Buf.String()), 0o644); err != nil {
		m.status = "save failed: " + err.Error()
		return nil
	}
	e.Buf.Dirty, m.status = false, ""
	return m.refreshGit()
}

func (m *Model) guard(dirty bool, action, pending, msg string) bool {
	if !dirty || pending == action {
		return true
	}
	m.awaitingConfirmation, m.status = action, msg
	return false
}

func (m *Model) closeTab(i int, pending string) {
	if !m.guard(m.tabs.Editors[i].Buf.Dirty, "close:"+m.tabs.Editors[i].Path, pending, "unsaved changes — close again to discard") {
		return
	}
	m.forget(m.tabs.Editors[i])
	m.tabs.Remove(i)
	m.setFocus(m.focus)
}

const quitQuestion = "%d unsaved buffers"

func (m *Model) quit() tea.Cmd {
	var unsaved []string
	for _, e := range m.tabs.Editors {
		if e.Buf.Dirty {
			unsaved = append(unsaved, m.rel(e.Path))
		}
	}
	if len(unsaved) == 0 {
		return tea.Quit
	}
	question := fmt.Sprintf(quitQuestion, len(unsaved))
	m.confirm = confirm.New(question, strings.Join(unsaved, ", "), m.cfg.Menus.ConfirmQuit)
	m.confirm.Place(m.w, m.h)
	return nil
}

func (m *Model) saveAndQuit() tea.Cmd {
	for _, e := range m.tabs.Editors {
		if !e.Buf.Dirty || e.Buf.ReadOnly {
			continue
		}
		if err := os.WriteFile(e.Path, []byte(e.Buf.String()), 0o644); err != nil {
			m.status = "save failed: " + err.Error()
			return nil
		}
		e.Buf.Dirty = false
	}
	if m.anyDirty() {
		return nil
	}
	return tea.Quit
}

func (m *Model) anyDirty() bool {
	for _, t := range m.tabs.Editors {
		if t.Buf.Dirty {
			return true
		}
	}
	return false
}

func (m *Model) rel(p string) string {
	if r, err := filepath.Rel(m.tree.Root, p); err == nil {
		if !strings.HasPrefix(r, "..") {
			return r
		}
		// p is outside the root; recents store canonical paths, so when the
		// root is reached through a symlink, retry against the canonical root.
		if root, err := filepath.EvalSymlinks(m.tree.Root); err == nil {
			if r2, err := filepath.Rel(root, p); err == nil && !strings.HasPrefix(r2, "..") {
				return r2
			}
		}
		return r
	}
	return p
}

func (m *Model) OpenOnStart(path string) {
	if path != "" {
		m.startup = m.Open(path)
	}
}

// TrackRecents keeps the recent-files list in path, keeping what is already stored.
func (m *Model) TrackRecents(path string) {
	m.recentPath = path
	if stored, err := recent.Load(path); err == nil {
		m.recent = stored
	}
}

// NoArgsStart applies REFERENCE's no-args startup: the tree sidebar stays
// closed and the recent files are offered when history exists, else the
// empty state — browsing a tree is what the <dir> argument is for.
func (m *Model) NoArgsStart() {
	if m.sidebarVisible {
		m.toggleTreeFocus()
	}
	if len(m.recent) > 0 {
		m.startup = m.openRecentPalette()
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.startup, m.refreshGit(), m.watcher.Wait(), m.checkForUpdate())
}

// pumpPanes draws pane output that is ready now and schedules wake-ups for
// output still on its way, so panes repaint without waiting for a keypress.
func (m *Model) pumpPanes() tea.Cmd {
	wakes := []tea.Cmd{m.pumpLazygit()}
	if m.terminalVisible && m.terminal != nil {
		_ = m.terminal.Pump()
		wakes = append(wakes, wakeFor(m.terminal))
	}
	return tea.Batch(wakes...)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	wake := m.pumpPanes()
	cmd := tea.Batch(m.update(msg), m.showActiveViewer())
	m.pinEditedPreview()
	m.lsp.Sync(m.tabs.Editors)
	m.followActiveTab()
	m.watcher.Watch(append(m.tree.OpenDirs(), m.gitDirs...))
	m.offerUpdate()
	return m, tea.Batch(cmd, m.highlightActive(), wake)
}

func (m *Model) highlightActive() tea.Cmd {
	if e := m.activeEditor(); e != nil {
		return e.Highlight()
	}
	return nil
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.resize()
		if m.confirm != nil {
			m.confirm.Place(m.w, m.h)
		}
	case tea.KeyMsg:
		return m.key(msg)
	case tea.MouseMsg:
		return m.mouse(msg)
	}
	return m.updateBackground(msg)
}

func (m *Model) updateBackground(msg tea.Msg) tea.Cmd {
	if m.toast.Update(msg) {
		return nil
	}
	if editor.Highlighted(msg) {
		return nil
	}
	if cmd, handled := m.updateMedia(msg); handled {
		return cmd
	}
	switch msg := msg.(type) {
	case gitStatusMsg:
		m.gotGitStatus(msg)
	case gitLinesMsg:
		m.gotGitLines(msg)
	case watch.ChangedMsg:
		m.tree.Refresh()
		m.reloadChangedFiles()
		return tea.Batch(m.refreshGit(), m.watcher.Wait())
	case tea.FocusMsg:
		return m.refreshGit()
	case diffMsg:
		m.gotDiff(msg)
	case search.FoundMsg:
		m.showFound(msg)
		if !msg.Done {
			return m.search.Next(msg.Query)
		}
	case update.AvailableMsg, update.InstalledMsg, update.FailedMsg:
		m.gotUpdate(msg)
	default:
		return m.updateLSP(msg)
	}
	return nil
}

// reloadChangedFiles prompts for dirty buffers that changed on disk and
// silently reloads clean ones.
func (m *Model) reloadChangedFiles() {
	for _, e := range m.tabs.Editors {
		if m.viewers[e] != nil {
			continue
		}
		onDisk, err := os.ReadFile(e.Path)
		if err != nil || string(onDisk) == e.Buf.String() {
			continue
		}
		if e.Buf.Dirty {
			// Store the pending on-disk content and prompt; show only the
			// first conflict to avoid stacking dialogs.
			m.pendingExternalChange = e
			m.pendingExternalContent = string(onDisk)
			m.confirm = confirm.New(
				"File changed on disk",
				m.rel(e.Path),
				m.cfg.Menus.ConfirmExternalChange,
			)
			m.confirm.Place(m.w, m.h)
			return
		}
		e.Buf.Reload(string(onDisk))
	}
}

func (m *Model) externalChangeReload() tea.Cmd {
	if m.pendingExternalChange != nil {
		m.pendingExternalChange.Buf.Reload(m.pendingExternalContent)
		m.pendingExternalChange = nil
		m.pendingExternalContent = ""
	}
	return nil
}

func (m *Model) keepMine() tea.Cmd {
	m.pendingExternalChange = nil
	m.pendingExternalContent = ""
	return nil
}

func (m *Model) followActiveTab() {
	e := m.activeEditor()
	if e == nil || e.Path == m.tree.Active {
		return
	}
	m.tree.Active = e.Path
	m.tabs.FollowActive()
	m.tree.Reveal(e.Path)
}

// menuTitles is empty when the menu bar is hidden: the tabs then start at the
// left edge and the narrowest explorer is just wide enough for the palette button.
func menuTitles(cfg *config.Config) []string {
	if !cfg.Settings.MenuBar {
		return nil
	}
	titles := make([]string, len(cfg.Menus.MenuBar))
	for i, menu := range cfg.Menus.MenuBar {
		titles[i] = menu.Title
	}
	return titles
}

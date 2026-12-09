package app

import (
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/editor"
	"platypus/internal/prompt"
)

// promptVisible reports whether a prompt (rename/command/etc.) is currently open.
func (m *Model) promptVisible() bool { return m.prompt != nil }

// openCommandPrompt opens the colon-command echo-line prompt.
func (m *Model) openCommandPrompt() tea.Cmd {
	m.prompt = prompt.New("", "")
	m.applyPrompt = m.runColonCommand
	return nil
}

// runColonCommand dispatches a colon command typed at the : prompt.
// Must not call runAction (init cycle); call command funcs directly.
func (m *Model) runColonCommand(input string) tea.Cmd {
	input = strings.TrimSpace(input)
	cmd, rest, _ := strings.Cut(input, " ")
	rest = strings.TrimSpace(rest)
	e := m.activeEditor()

	switch cmd {
	case "q":
		if e != nil {
			m.closeTab(m.tabs.Active, "")
		}
		return nil
	case "w":
		if e == nil {
			return nil
		}
		if rest != "" {
			return m.saveAs(e, expandPath(rest))
		}
		return m.save(e)
	case "wq":
		if e == nil {
			return nil
		}
		saveCmd := m.save(e)
		m.closeTab(m.tabs.Active, "")
		return saveCmd
	case "e":
		if rest != "" {
			return m.Open(expandPath(rest))
		}
		return nil
	case "cd":
		if rest == "" {
			m.status = m.tree.Root
			return nil
		}
		dir := expandPath(rest)
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			m.status = "not a directory: " + rest
			return nil
		}
		m.tree.Root = dir
		m.tree.Refresh()
		return nil
	case "term":
		return colonDispatch(m, e, "toggleTerminal", "")
	case "git":
		return colonDispatch(m, e, "lazygit", "lazygit: not yet implemented")
	case "preview":
		if e == nil {
			return nil
		}
		return m.togglePreview(e)
	case "format":
		return colonDispatch(m, e, "formatDocument", "format: not yet implemented")
	case "codeaction":
		return colonDispatch(m, e, "codeAction", "codeaction: not yet implemented")
	case "diagnostics":
		return colonDispatch(m, e, "diagnostics", "diagnostics: not yet implemented")
	case "recent":
		return m.openRecentPalette()
	case "help":
		return colonDispatch(m, e, "help", "")
	default:
		m.status = "unknown command: " + cmd
		return nil
	}
}

// saveAs writes the buffer to path and updates the editor's path.
func (m *Model) saveAs(e *editor.Model, path string) tea.Cmd {
	if err := os.WriteFile(path, []byte(e.Buf.String()), 0o644); err != nil {
		m.status = "save failed: " + err.Error()
		return nil
	}
	e.Path = path
	e.Buf.Dirty = false
	m.status = ""
	return m.refreshGit()
}

// colonDispatch looks up a command by name and runs it, or sets a fallback status.
// It uses a direct map lookup at call time (not init time) to avoid init cycles.
func colonDispatch(m *Model, e *editor.Model, action, fallbackMsg string) tea.Cmd {
	f := lookupCommand(action)
	if f != nil {
		return f(m, e, "")
	}
	if fallbackMsg != "" {
		m.status = fallbackMsg
	}
	return nil
}

// lookupCommand returns a registered command by name. It is called at runtime,
// not at package init, so it does not create an initialization cycle.
func lookupCommand(name string) command { return commands[name] }

// expandPath expands ~ in a path.
func expandPath(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

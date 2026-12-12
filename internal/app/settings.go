package app

import (
	"strings"

	"github.com/alecthomas/chroma/v2/styles"
	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/app/menubar"
	"platypus/internal/editor"
	"platypus/internal/media"
	"platypus/internal/settings"
	"platypus/internal/theme"
)

func (m *Model) openSettings() tea.Cmd {
	if m.settings != nil {
		m.settings = nil
		return nil
	}
	m.clearHover()
	m.settings = settings.New(m.settingsConfig(), m.settingChoiceSets())
	m.settings.SetPreview(m.codePreview)
	m.setFocus(focusTree)
	return nil
}

func (m *Model) codePreview(width int) string {
	sample := config.PreviewSample()
	e := editor.New(config.PreviewSampleName, sample, m.settings.Settings(), nil)
	e.SetSize(width, strings.Count(sample, "\n"))
	return e.View(false)
}

const mediaQualityKey = "mediaQuality"

// showKeybindings is the reference's help: the settings page that lists the
// bindings for the current context.
func (m *Model) showKeybindings() tea.Cmd {
	if m.settings == nil {
		m.openSettings()
	}
	for section, category := range m.cfg.Schema.Categories {
		if category.Keybindings {
			m.settings.SelectSection(section)
			break
		}
	}
	return nil
}

// settingsConfig is the config the settings panel and palette offer, without settings this terminal cannot use.
func (m *Model) settingsConfig() *config.Config {
	cfg := *m.cfg
	if !m.mediaFiles {
		cfg.Schema = cfg.Schema.Without(mediaQualityKey)
	}
	return &cfg
}

func (m *Model) settingChoiceSets() map[string][]string {
	return map[string][]string{
		"syntaxThemes": append([]string{autoSyntaxTheme}, styles.Names()...),
	}
}

const autoSyntaxTheme = "auto"

func (m *Model) updateSettings(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	if m.settings.Update(msg) && !m.settings.Choosing() {
		before := m.cfg.Settings
		m.applyKeymap(m.settings.Keymap())
		m.applySettings(m.settings.Settings())
		cmd = repaintIfRecolored(before, m.cfg.Settings)
	}
	if m.settings.Closed() {
		m.settings = nil
	}
	return cmd
}

func repaintIfRecolored(before, after config.Settings) tea.Cmd {
	if before.SyntaxTheme != after.SyntaxTheme {
		return tea.ClearScreen
	}
	return nil
}

func (m *Model) applySettings(s config.Settings) {
	m.cfg.Settings = s
	media.SetQuality(s.MediaQuality)
	theme.Apply(m.cfg.Theme)
	for _, e := range m.tabs.Editors {
		e.ApplySettings(m.cfg.Settings)
	}
	m.tree.ShowHidden, m.tree.ShowIgnored = s.ShowHiddenFiles, s.ShowIgnored
	m.tree.Refresh()
	m.menuBar = menubar.New(menuTitles(m.cfg))
	m.resize()
	m.saveSettings(s)
}

func (m *Model) applyKeymap(k config.Keymap) {
	m.cfg.Keymap = k
	for _, e := range m.tabs.Editors {
		e.SetKeymap(k.Editor)
	}
	m.tree.SetKeymap(k.Tree)
	if m.cfg.Dir == "" {
		return
	}
	if err := config.SaveKeymap(m.cfg.Dir, k); err != nil {
		m.status = "keybindings not saved: " + err.Error()
	}
}

func (m *Model) saveSettings(s config.Settings) {
	if m.cfg.Dir == "" {
		return
	}
	if err := config.SaveSettings(m.cfg.Dir, s); err != nil {
		m.status = "settings not saved: " + err.Error()
	}
}

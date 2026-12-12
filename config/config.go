package config

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

//go:embed *.json samples/* snippets/*
var defaults embed.FS

type Settings struct {
	TabWidth        int    `json:"tabWidth"`
	WordWrap        bool   `json:"wordWrap"`
	MediaQuality    int    `json:"mediaQuality"`
	SidebarWidth    int    `json:"sidebarWidth"`
	SyntaxTheme     string `json:"syntaxTheme"`
	HoverDelayMs    int    `json:"hoverDelayMs"`
	MultiClickMs    int    `json:"multiClickMs"`
	MaxFileBytes    int64  `json:"maxFileBytes"`
	ShowHiddenFiles bool   `json:"showHiddenFiles"`
	ShowIgnored     bool   `json:"showIgnoredFiles"`
	CheckUpdates    bool   `json:"checkForUpdates"`
	FormatOnSave    bool   `json:"formatOnSave"`
	FormatOnType    bool   `json:"formatOnType"`
	// Suggestions is when the list opens by itself: "typing", "dot" or "off".
	Suggestions       string `json:"suggestions"`
	SuggestionDocs    bool   `json:"suggestionDocs"`
	SuggestionPreview bool   `json:"suggestionPreview"`
	// SuggestFileWords is when the file's words are offered: "always", "fallback" or "off".
	SuggestFileWords string `json:"fileWords"`
	// LineNumbers shows the line number gutter.
	LineNumbers   bool `json:"lineNumbers"`
	ArgumentHints bool `json:"argumentHints"`
	// MenuBar shows the File/Edit/View/Go titles in the top row.
	MenuBar   bool      `json:"menuBar"`
	StatusBar StatusBar `json:"statusBar"`
}

type StatusBar struct {
	Left   []string `json:"left"`
	Center []string `json:"center"`
	Right  []string `json:"right"`
	Drop   []string `json:"drop"`
}

func (s Settings) HoverDelay() time.Duration { return time.Duration(s.HoverDelayMs) * time.Millisecond }
func (s Settings) MultiClick() time.Duration { return time.Duration(s.MultiClickMs) * time.Millisecond }

type Theme struct {
	Name            string            `json:"name"`
	SyntaxTheme     string            `json:"syntaxTheme"`
	Background      string            `json:"background"`
	PanelBackground string            `json:"panelBackground"`
	Border          string            `json:"border"`
	Foreground      string            `json:"foreground"`
	Muted           string            `json:"muted"`
	Accent          string            `json:"accent"`
	ModalBorder     string            `json:"modalBorder"`
	Success         string            `json:"success"`
	Selection       string            `json:"selection"`
	SearchMatch     string            `json:"searchMatch"`
	CursorLine      string            `json:"cursorLine"`
	Error           string            `json:"error"`
	Warning         string            `json:"warning"`
	StatusBar       string            `json:"statusBar"`
	BrightText      string            `json:"brightText"`
	DarkText        string            `json:"darkText"`
	Git             map[string]Marker `json:"git"`
	// Syntax maps tree-sitter scope names to color specs; longest prefix wins.
	Syntax map[string]string `json:"syntax"`
}

type Marker struct {
	Color string `json:"color"`
	Badge string `json:"badge"`
}

type Icon struct {
	Glyph string `json:"glyph"`
	Color string `json:"color"`
}

type Icons struct {
	Folder      Icon            `json:"folder"`
	FolderOpen  Icon            `json:"folderOpen"`
	File        Icon            `json:"file"`
	ByName      map[string]Icon `json:"byName"`
	ByExtension map[string]Icon `json:"byExtension"`
	UI          UIIcons         `json:"ui"`
}

type UIIcons struct {
	Files        string            `json:"files"`
	Settings     string            `json:"settings"`
	Close        string            `json:"close"`
	Palette      string            `json:"palette"`
	Clock        string            `json:"clock"`
	Errors       string            `json:"errors"`
	Warnings     string            `json:"warnings"`
	Branch       string            `json:"branch"`
	Resize       string            `json:"resize"`
	Grip         string            `json:"grip"`
	Running      string            `json:"running"`
	TabClose     string            `json:"tabClose"`
	FindPrevious string            `json:"findPrevious"`
	FindNext     string            `json:"findNext"`
	Check        string            `json:"check"`
	Unchecked    string            `json:"unchecked"`
	Preview      string            `json:"preview"`
	Code         string            `json:"code"`
	Back         string            `json:"back"`
	Dropdown     string            `json:"dropdown"`
	Rule         string            `json:"rule"`
	Copy         string            `json:"copy"`
	Restart      string            `json:"restart"`
	Loading      string            `json:"loading"`
	Alerts       map[string]string `json:"alerts"`
	PreviewTab   string            `json:"previewTab"`
	Jump         string            `json:"jump"`
	Separator    string            `json:"separator"`
	Symbol       string            `json:"symbol"`
	Breadcrumb   string            `json:"breadcrumb"`
	Problem      string            `json:"problem"`
	Ahead        string            `json:"ahead"`
	Behind       string            `json:"behind"`
	Changed      string            `json:"changed"`
	Collapsed    string            `json:"collapsed"`
	Expanded     string            `json:"expanded"`
	Kinds        map[string]Icon   `json:"kinds"`
	GutterRule   string            `json:"gutterRule"`
	Caret        string            `json:"caret"`
}

type FileType struct {
	Server     string `json:"server"`
	LanguageID string `json:"languageId"`
}

type Languages struct {
	Servers    map[string][]string        `json:"servers"`
	Formatting map[string][]string        `json:"formatting"`
	Install    map[string][]string        `json:"install"`
	Fallback   map[string][]string        `json:"fallback"`
	Roots      map[string][]string        `json:"roots"`
	Extensions map[string]FileType        `json:"extensions"`
	Comments   map[string]string          `json:"comments"`
	PlainText  []string                   `json:"plainText"`
	Snippets   map[string][]string        `json:"snippets"`
	Settings   map[string]json.RawMessage `json:"settings"`
}

// LookupServer returns the server binary and its arguments for a language.
func (l Languages) LookupServer(lang string) (string, []string, bool) {
	command := l.Servers[lang]
	if len(command) == 0 {
		return "", nil, false
	}
	return command[0], command[1:], true
}

type Keymap struct {
	Global map[string]string `json:"global"`
	Editor map[string]string `json:"editor"`
	Tree   map[string]string `json:"tree"`
	Action map[string]string `json:"action"`
	Edit   map[string]string `json:"edit"`
}

type MenuItem struct {
	Label  string `json:"label"`
	Action string `json:"action"`
}

func (i MenuItem) IsSeparator() bool { return i.Label == "-" }

type Menu struct {
	Title string     `json:"title"`
	Items []MenuItem `json:"items"`
}

type Menus struct {
	MenuBar               []Menu     `json:"menuBar"`
	ExplorerItem          []MenuItem `json:"explorerItem"`
	ExplorerEmpty         []MenuItem `json:"explorerEmpty"`
	ConfirmDelete         []MenuItem `json:"confirmDelete"`
	ConfirmQuit           []MenuItem `json:"confirmQuit"`
	ConfirmExternalChange []MenuItem `json:"confirmExternalChange"`
	ConfirmInstall        []MenuItem `json:"confirmInstall"`
	ConfirmUpdate         []MenuItem `json:"confirmUpdate"`
	ServerFailed          []MenuItem `json:"serverFailed"`
	ServerRunning         []MenuItem `json:"serverRunning"`
	Palette               []MenuItem `json:"palette"`
}

type SettingItem struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Choices     []any    `json:"choices"`
	ChoicesFrom string   `json:"choicesFrom"`
	Labels      []string `json:"labels"`
	Unit        string   `json:"unit"`
}

type SettingCategory struct {
	Name        string        `json:"name"`
	Items       []SettingItem `json:"items"`
	Keybindings bool          `json:"keybindings"`
	Preview     bool          `json:"preview"`
	Icon        string        `json:"icon"`
}

type SettingsSchema struct {
	Categories []SettingCategory `json:"categories"`
}

// Without is a copy of the schema lacking the setting with this key.
func (s SettingsSchema) Without(key string) SettingsSchema {
	var kept SettingsSchema
	for _, category := range s.Categories {
		category.Items = slices.DeleteFunc(slices.Clone(category.Items), func(item SettingItem) bool { return item.Key == key })
		kept.Categories = append(kept.Categories, category)
	}
	return kept
}

type Config struct {
	Dir string
	// ThemeWarning reports a theme file that could not be used; the built-in base stays.
	ThemeWarning string
	Settings     Settings
	Theme        Theme
	Icons        Icons
	Languages    Languages
	Keymap       Keymap
	Menus        Menus
	Schema       SettingsSchema
	Snippets     map[string]map[string]Snippet

	PlainGlyphs map[string]string
}

func (c *Config) files() map[string]any {
	return map[string]any{
		"settings.json":        &c.Settings,
		"icons.json":           &c.Icons,
		"languages.json":       &c.Languages,
		"keymap.json":          &c.Keymap,
		"menus.json":           &c.Menus,
		"settings_schema.json": &c.Schema,
		"theme.json":           &c.Theme,
		"snippets.json":        &c.Snippets,
		"icons-plain.json":     &c.PlainGlyphs,
	}
}

func Load(userDir string) (*Config, error) {
	c := &Config{Dir: userDir}
	for name, target := range c.files() {
		if err := loadDefault(name, target); err != nil {
			return nil, err
		}
		if err := loadUserOverride(userDir, name, target); err != nil {
			return nil, err
		}
	}
	if err := c.applyToml(userDir); err != nil {
		return nil, err
	}
	return c, c.addBundledSnippets()
}

func Default() *Config {
	c, err := Load("")
	if err != nil {
		panic("embedded config is invalid: " + err.Error())
	}
	return c
}

// Builtin is the default config parsed once and shared; read it, never change it.
var Builtin = sync.OnceValue(Default)

func loadDefault(name string, target any) error {
	data, err := defaults.ReadFile(name)
	if err != nil {
		return err
	}
	return decode(name, data, target)
}

func loadUserOverride(userDir, name string, target any) error {
	if userDir == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(userDir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return decode(filepath.Join(userDir, name), data, target)
}

func decode(source string, data []byte, target any) error {
	if err := json.Unmarshal(keepNonNull(data), target); err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}
	return nil
}

// keepNonNull drops keys spelled null, which otherwise replace a section's
// defaults with nothing: an old config file's "action": null silently disabled
// every Action mode key.
func keepNonNull(data []byte) []byte {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return data
	}
	dropped := false
	for name, raw := range fields {
		trimmed := bytes.TrimSpace(raw)
		if string(trimmed) == "null" {
			delete(fields, name)
			dropped = true
			continue
		}
		if nested := keepNonNull(trimmed); !bytes.Equal(nested, trimmed) {
			fields[name] = nested
			dropped = true
		}
	}
	if !dropped {
		return data
	}
	kept, err := json.Marshal(fields)
	if err != nil {
		return data
	}
	return kept
}

func SaveSettings(userDir string, s Settings) error { return save(userDir, "settings.json", s) }

func SaveKeymap(userDir string, k Keymap) error { return save(userDir, "keymap.json", k) }

func save(userDir, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(userDir, name), append(data, '\n'), 0o644)
}

func UserDir() string {
	if override := os.Getenv("PLATYPUS_CONFIG"); override != "" {
		return override
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "platypus")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "platypus")
}

const previewSamplePath = "samples/preview.go.txt"

const PreviewSampleName = "preview.go"

func PreviewSample() string {
	data, _ := defaults.ReadFile(previewSamplePath)
	return string(data)
}

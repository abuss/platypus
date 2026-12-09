package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/config"
	"platypus/internal/app"
	"platypus/internal/icons"
	"platypus/internal/media"
	"platypus/internal/pointer"
	"platypus/internal/recent"
)

var version = "dev"

const kittyKeyboardPush = "\x1b[>9u"
const kittyKeyboardPop = "\x1b[<u"

// cores caps Go's threads: platypus draws on one and decodes media on another, so more only sleep.
const cores = 2

type systemClipboard struct{}

func (systemClipboard) ReadAll() (string, error) { return clipboard.ReadAll() }
func (systemClipboard) WriteAll(s string) error  { return clipboard.WriteAll(s) }

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "platypus:", err)
		os.Exit(1)
	}
}

func run() error {
	runtime.GOMAXPROCS(cores)
	m, err := start(argOrCurrentDir(), config.UserDir())
	if err != nil {
		return err
	}
	m.TrackRecents(recent.Path())
	if len(os.Args) < 2 {
		m.OpenRecentsOnStart()
	}
	defer m.Close()
	m.SetVersion(version)
	throttle := pointer.NewThrottle()
	program := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseAllMotion(), tea.WithReportFocus(), tea.WithFilter(throttle.Filter), tea.WithOutput(media.Screen()))
	throttle.Attach(program.Send)
	fmt.Print(kittyKeyboardPush)
	_, err = program.Run()
	fmt.Print(kittyKeyboardPop)
	fmt.Print(ansi.SetPointerShape(""))
	return err
}

func start(target, configDir string) (*app.Model, error) {
	if configDir == "" && os.Getenv("PLAT_CONFIG") != "" {
		return nil, fmt.Errorf("cannot find a config directory for PLAT_CONFIG=%s", os.Getenv("PLAT_CONFIG"))
	}
	root, file, err := resolveTarget(target)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(configDir)
	if err != nil {
		return nil, err
	}
	m := app.New(root, systemClipboard{}, cfg)
	if !icons.HasNerdFont(os.Getenv, profileFonts) {
		m.UsePlainGlyphs()
	}
	if os.Getenv("TERM_PROGRAM") == "iTerm.app" {
		m.UseX11PointerNames()
	}
	m.OpenOnStart(file)
	return m, nil
}

func argOrCurrentDir() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	return "."
}

func resolveTarget(arg string) (root, file string, err error) {
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", "", err
	}
	path := onDiskCasing(abs)
	if info.IsDir() {
		return path, "", nil
	}
	return filepath.Dir(path), path, nil
}

func onDiskCasing(path string) string {
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	parent = onDiskCasing(parent)
	return filepath.Join(parent, entryNamed(parent, filepath.Base(path)))
}

func entryNamed(dir, name string) string {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.EqualFold(e.Name(), name) {
			return e.Name()
		}
	}
	return name
}

func profileFonts(program string) string {
	if program == "iTerm.app" {
		out, _ := exec.Command("defaults", "read", "com.googlecode.iterm2", "New Bookmarks").Output()
		return string(out)
	}
	home, _ := os.UserHomeDir()
	out, _ := exec.Command("plutil", "-convert", "xml1", "-o", "-", filepath.Join(home, "Library", "Preferences", "com.apple.Terminal.plist")).Output()
	return icons.ArchivedText(string(out))
}

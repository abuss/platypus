package app

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/media"
)

func writeImage(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "logo.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(file, image.NewRGBA(image.Rect(0, 0, 120, 60)))
	file.Close()
	return path
}

func TestImagesOpenInAViewerInsteadOfBeingRefused(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	opened := m.Open(writeImage(t, dir))
	if m.activeEditor() == nil || m.viewer(m.activeEditor()) == nil {
		t.Fatalf("image not opened, status %q", m.status)
	}
	deliver(m, opened)
	if screen := screenText(m); !strings.Contains(screen, "PNG") || !strings.Contains(screen, "120 × 60") {
		t.Fatalf("viewer facts missing:\n%s", screen)
	}
	commands["closeTab"](m, m.activeEditor(), "")
	if len(m.viewers) != 0 {
		t.Fatal("closing the tab should drop its viewer")
	}
}

func deliver(m *Model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			deliver(m, c)
		}
	case nil:
	default:
		m.Update(msg)
	}
}

func TestMediaQualitySettingReachesTheDecoder(t *testing.T) {
	m := openA(t)
	defer media.SetQuality(config.Default().Settings.MediaQuality)
	s := m.cfg.Settings
	s.MediaQuality = 480
	m.applySettings(s)
	if media.Quality() != 480 {
		t.Fatalf("media quality %d, want 480", media.Quality())
	}
}

func liveHeap() uint64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}

func TestClosingAMarkdownTabFreesItsImages(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	photo, err := os.Create(filepath.Join(dir, "photo.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(photo, image.NewRGBA(image.Rect(0, 0, 2000, 1500))); err != nil {
		t.Fatal(err)
	}
	if err := photo.Close(); err != nil {
		t.Fatal(err)
	}
	readme := filepath.Join(dir, "README.md")
	os.WriteFile(readme, []byte("![photo](photo.png)\n"), 0o644)
	before := liveHeap()

	deliver(m, m.Open(readme))
	m.View()
	commands["closeTab"](m, m.activeEditor(), "")

	if kept := int64(liveHeap()) - int64(before); kept > 1<<20 {
		t.Fatalf("closed preview still holds %d KB", kept>>10)
	}
}

func offersMediaQuality(m *Model) (inPalette, inSettings bool) {
	m.Update(key(tea.KeyCtrlP))
	typeInto(m, ">media quality")
	inPalette = strings.Contains(screenText(m), "Media quality")
	m.Update(key(tea.KeyEsc))
	m.openSettings()
	for _, option := range m.settings.Options() {
		inSettings = inSettings || option.Key == "mediaQuality"
	}
	m.openSettings()
	return inPalette, inSettings
}

func TestMediaQualityIsOfferedOnlyWhereMediaFilesShow(t *testing.T) {
	m, _, _ := setup(t)
	m.mediaFiles = false
	if inPalette, inSettings := offersMediaQuality(m); inPalette || inSettings {
		t.Fatalf("offered where media cannot show: palette %v, settings %v", inPalette, inSettings)
	}
	m.mediaFiles = true
	if inPalette, inSettings := offersMediaQuality(m); !inPalette || !inSettings {
		t.Fatalf("missing where media shows: palette %v, settings %v", inPalette, inSettings)
	}
}

func TestOpeningABinaryFileShowsThatItsFormatIsNotSupported(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 30})
	path := filepath.Join(dir, "app.test")
	os.WriteFile(path, []byte{0x7f, 'E', 'L', 'F', 0, 1, 2}, 0o755)
	deliver(m, m.Open(path))
	if e := m.activeEditor(); e == nil || e.Path != path || !strings.Contains(screenText(m), "This file's format isn't supported in platypus.") {
		t.Fatalf("a binary file should open a tab saying its format isn't supported:\n%s", screenText(m))
	}
}

func opensAsText(t *testing.T, m *Model, dir, name string) bool {
	t.Helper()
	path := filepath.Join(dir, name)
	os.WriteFile(path, []byte("plain words\n"), 0o644)
	deliver(m, m.Open(path))
	if e := m.activeEditor(); e == nil || e.Path != path {
		t.Fatalf("%s did not open a tab", name)
	}
	return !strings.Contains(screenText(m), "This file's format isn't supported in platypus.")
}

func TestOnlyDeclaredFormatsOpenAsText(t *testing.T) {
	m, dir, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 30})
	for _, name := range []string{"notes.md", "data.json", "Makefile", "LICENSE", ".gitignore", "go.sum"} {
		if !opensAsText(t, m, dir, name) {
			t.Errorf("%s is a declared format and should open as text", name)
		}
	}
	for _, name := range []string{".DS_Store", "data.xyz", "app.test"} {
		if opensAsText(t, m, dir, name) {
			t.Errorf("%s is not a declared format and should say so", name)
		}
	}
}

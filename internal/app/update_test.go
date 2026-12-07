package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"platypus/internal/update"
)

func newRelease(t *testing.T) update.AvailableMsg {
	exe := filepath.Join(t.TempDir(), "platypus")
	os.WriteFile(exe, []byte("old"), 0o755)
	unreachable := "http://127.0.0.1:1/"
	return update.AvailableMsg{
		Release: update.Release{Version: "v9.9.9", Archive: unreachable + update.ArchiveName("arm64"), Checksums: unreachable + "checksums.txt"},
		Exe:     exe,
	}
}

func TestANewReleaseAsksInADialog(t *testing.T) {
	m := openA(t)
	m.Update(newRelease(t))
	if m.confirm == nil || !strings.Contains(ansi.Strip(m.View()), "platypus v9.9.9 is available") {
		t.Fatalf("a new release should open a dialog naming it:\n%s", ansi.Strip(m.View()))
	}
}

func TestNotNowClosesTheUpdateDialog(t *testing.T) {
	m := openA(t)
	release := newRelease(t)
	m.Update(release)
	m.Update(key(tea.KeyRunes, 'n'))
	content, _ := os.ReadFile(release.Exe)
	if m.confirm != nil || string(content) != "old" {
		t.Fatal("not now should close the dialog and leave platypus as it is")
	}
}

func TestUpdateThatFailsSaysSo(t *testing.T) {
	m := openA(t)
	m.Update(newRelease(t))
	_, cmd := m.Update(key(tea.KeyRunes, 'y'))
	drive(t, m, cmd, func(msg tea.Msg) bool { _, failed := msg.(update.FailedMsg); return failed })
	if m.confirm != nil || !strings.Contains(ansi.Strip(m.View()), "Update failed") {
		t.Fatalf("a failed update should close the dialog and say so:\n%s", ansi.Strip(m.View()))
	}
}

func TestInstalledUpdateAsksForARestart(t *testing.T) {
	m := openA(t)
	m.Update(update.InstalledMsg{Version: "v9.9.9"})
	if !strings.Contains(ansi.Strip(m.View()), "Updated to v9.9.9. Restart platypus to use it.") {
		t.Fatalf("an installed update should ask for a restart:\n%s", ansi.Strip(m.View()))
	}
}

func TestUpdateWaitsWhileAMenuIsOpen(t *testing.T) {
	m := openA(t)
	m.View()
	m.Update(click(m.menuBar.Start(0), 0))
	m.Update(newRelease(t))
	if m.confirm != nil {
		t.Fatal("the update dialog should not cover an open menu")
	}
	m.Update(key(tea.KeyEsc))
	if m.confirm == nil {
		t.Fatal("the update dialog should appear once the menu closes")
	}
}

func TestReleasedBuildsCheckForUpdates(t *testing.T) {
	m := openA(t)
	m.SetVersion("v1.0.0")
	if m.checkForUpdate() == nil {
		t.Fatal("a released build with checks on should look for updates")
	}
}

func TestDevBuildsNeverCheckForUpdates(t *testing.T) {
	m := openA(t)
	m.SetVersion("dev")
	if m.checkForUpdate() != nil {
		t.Fatal("a build without a release version has nothing to compare")
	}
}

func TestTurningChecksOffStopsThem(t *testing.T) {
	m := openA(t)
	m.SetVersion("v1.0.0")
	m.cfg.Settings.CheckUpdates = false
	if m.checkForUpdate() != nil {
		t.Fatal("the setting should turn the check off")
	}
}

package update

import (
	"net/http"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	LatestURL       = "https://api.github.com/repos/haris-rancevas/tie/releases/latest"
	downloadTimeout = 2 * time.Minute
)

var client = &http.Client{Timeout: downloadTimeout}

type AvailableMsg struct {
	Release Release
	Exe     string
}

type InstalledMsg struct{ Version string }

type FailedMsg struct{ Err error }

func (a AvailableMsg) Install() tea.Cmd {
	return func() tea.Msg {
		if err := Install(client, a.Release, a.Exe); err != nil {
			return FailedMsg{err}
		}
		return InstalledMsg{a.Release.Version}
	}
}

// Check stays quiet on any failure: being offline must never interrupt editing.
func Check(client *http.Client, latestURL, current, arch string) (Release, bool) {
	release, err := Latest(client, latestURL, arch)
	if err != nil || !Newer(current, release.Version) {
		return Release{}, false
	}
	return release, true
}

func CheckCmd(current string) tea.Cmd {
	return func() tea.Msg {
		exe, err := os.Executable()
		if err != nil {
			return nil
		}
		release, found := Check(client, LatestURL, current, MachineArch())
		if !found {
			return nil
		}
		return AvailableMsg{Release: release, Exe: exe}
	}
}

func Released(version string) bool {
	_, ok := parseVersion(version)
	return ok
}

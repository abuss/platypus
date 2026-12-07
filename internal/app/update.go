package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/internal/confirm"
	"platypus/internal/update"
)

const (
	updateQuestion     = "platypus %s is available. Update now?"
	installingTitle    = "Installing platypus %s…"
	updateDetail       = "The new version starts the next time you open platypus."
	updatedNotice      = "Updated to %s. Restart platypus to use it."
	updateFailedNotice = "Update failed: %v"
)

func (m *Model) offerUpdate() {
	if m.pendingUpdate == nil || m.menu != nil || m.palette != nil || m.settings != nil || m.confirm != nil {
		return
	}
	m.chosenUpdate, m.pendingUpdate = m.pendingUpdate, nil
	m.confirm = confirm.New(fmt.Sprintf(updateQuestion, m.chosenUpdate.Release.Version), updateDetail, m.cfg.Menus.ConfirmUpdate)
	m.confirm.Place(m.w, m.h)
}

func (m *Model) installUpdate() tea.Cmd {
	chosen := m.chosenUpdate
	m.chosenUpdate = nil
	if chosen == nil {
		return nil
	}
	m.confirm, m.installingUpdate = confirm.New(fmt.Sprintf(installingTitle, chosen.Release.Version), updateDetail, nil), true
	m.confirm.Place(m.w, m.h)
	return chosen.Install()
}

func (m *Model) SetVersion(version string) { m.version = version }

func (m *Model) checkForUpdate() tea.Cmd {
	if !m.cfg.Settings.CheckUpdates || !update.Released(m.version) {
		return nil
	}
	return update.CheckCmd(m.version)
}

func (m *Model) gotUpdate(msg tea.Msg) {
	switch msg := msg.(type) {
	case update.AvailableMsg:
		m.pendingUpdate = &msg
	case update.InstalledMsg:
		m.status = fmt.Sprintf(updatedNotice, msg.Version)
		m.finishInstalling()
	case update.FailedMsg:
		m.status = fmt.Sprintf(updateFailedNotice, msg.Err)
		m.finishInstalling()
	}
}

func (m *Model) finishInstalling() {
	if m.installingUpdate {
		m.confirm, m.installingUpdate = nil, false
	}
}

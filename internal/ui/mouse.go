package ui

import tea "github.com/charmbracelet/bubbletea"

const wheelLines = 3

func IsWheel(msg tea.MouseMsg) bool {
	switch msg.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown, tea.MouseButtonWheelLeft, tea.MouseButtonWheelRight:
		return true
	}
	return false
}

func IsPointerMove(msg tea.MouseMsg) bool {
	return msg.Action == tea.MouseActionMotion && msg.Button == tea.MouseButtonNone
}

func IsClick(msg tea.MouseMsg) bool {
	return msg.Action == tea.MouseActionPress && !IsWheel(msg)
}

func IsLeftClick(msg tea.MouseMsg) bool {
	return IsClick(msg) && msg.Button == tea.MouseButtonLeft
}

func WheelStep(msg tea.MouseMsg) int {
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		return -1
	case tea.MouseButtonWheelDown:
		return 1
	}
	return 0
}

func WheelDelta(msg tea.MouseMsg) int { return WheelStep(msg) * wheelLines }

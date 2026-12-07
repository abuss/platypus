package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSuspendCallsHook(t *testing.T) {
	m, _, _ := setup(t)
	called := false
	m.suspendFn = func() { called = true }
	m.Update(key(tea.KeyCtrlO))
	if !called {
		t.Fatal("suspend hook not called")
	}
}

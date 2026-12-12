package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// Nothing decodes CSI-u input, so resuming from suspend must not leave the
// terminal in kitty mode: every key would be dropped.
func TestResumeDoesNotPushTheKittyProtocol(t *testing.T) {
	if strings.Contains(suspendResume, "[>") {
		t.Fatalf("resume pushes the kitty keyboard protocol: %q", suspendResume)
	}
	if !strings.Contains(suspendResume, "1049h") {
		t.Fatalf("resume should re-enter the alternate screen: %q", suspendResume)
	}
}

func TestSuspendCallsHook(t *testing.T) {
	m, _, _ := setup(t)
	called := false
	m.suspendFn = func() { called = true }
	m.Update(key(tea.KeyCtrlO))
	if !called {
		t.Fatal("suspend hook not called")
	}
}

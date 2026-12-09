package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"platypus/config"
	"platypus/internal/recent"
)

func TestRecentListCappedAndNoArgOpensPicker(t *testing.T) {
	m, dir, _ := setup(t)
	store := filepath.Join(dir, "recent.json")
	m.TrackRecents(store)
	names := []string{
		"f01.go", "f02.go", "f03.go", "f04.go", "f05.go",
		"f06.go", "f07.go", "f08.go", "f09.go", "f10.go",
		"f11.go", "f12.go", "f13.go", "f14.go", "f15.go",
		"f16.go", "f17.go", "f18.go", "f19.go", "f20.go",
		"f21.go", "f22.go", "f23.go", "f24.go", "f25.go", "f26.go",
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package main\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		m.Update(key(tea.KeyCtrlP))
		typeInto(m, name)
		m.Update(key(tea.KeyEnter))
		if m.activeEditor() == nil || m.activeEditor().Path != filepath.Join(dir, name) {
			t.Fatalf("the palette did not open %s:\n%s", name, screenText(m))
		}
	}

	stored, err := recent.Load(store)
	if err != nil {
		t.Fatalf("the recent list is unreadable: %v", err)
	}
	if len(stored) != recent.Cap {
		t.Errorf("%d files are remembered, want %d", len(stored), recent.Cap)
	}
	if stored[0] != filepath.Join(dir, "f26.go") {
		t.Errorf("the newest file is not first: %q", stored[0])
	}
	if strings.Contains(strings.Join(stored, "\n"), "f01.go") {
		t.Errorf("the oldest file survived the cap:\n%s", strings.Join(stored, "\n"))
	}

	reloaded := New(dir, &fakeClip{}, config.Default())
	reloaded.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	reloaded.TrackRecents(store)
	reloaded.OpenRecentsOnStart()
	if !strings.Contains(screenText(reloaded), "f26.go") {
		t.Errorf("starting without arguments does not offer the recent files:\n%s", screenText(reloaded))
	}

	empty := New(t.TempDir(), &fakeClip{}, config.Default())
	empty.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	empty.TrackRecents(filepath.Join(t.TempDir(), "nothing", "recent.json"))
	empty.OpenRecentsOnStart()
	if empty.palette != nil {
		t.Errorf("starting without history opened a picker:\n%s", screenText(empty))
	}
}

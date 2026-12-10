package config

import (
	"slices"
	"testing"
)

func TestStatusBarRightLayoutShowsCountsAndCursor(t *testing.T) {
	wantRight := []string{"gitBranch", "lsp", "buffers", "position", "diagnostics", "selection", "cursor"}
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Settings.StatusBar.Right; !slices.Equal(got, wantRight) {
		t.Fatalf("default right layout %v, want %v", got, wantRight)
	}
}

package statusbar

import (
	"testing"

	"platypus/config"
)

func TestBufferAndSelectionSegments(t *testing.T) {
	if got := Buffers(1).Text; got != "1 buffers" {
		t.Errorf("single buffer segment = %q", got)
	}
	if got := Buffers(3).Text; got != "3 buffers" {
		t.Errorf("multi buffer segment = %q", got)
	}
	if got := Selected(5).Text; got != "5 selected" {
		t.Errorf("selection segment = %q", got)
	}
	if (Selected(0)).Text != "" {
		t.Error("an empty selection must not show a segment")
	}
}

func TestCursorEndsTheRightSideLayout(t *testing.T) {
	var bar Bar
	sources := map[string]Source{
		"buffers": func() Segment { return Buffers(1) },
		"cursor":  func() Segment { return Plain("2:1") },
	}
	line := bar.View(width, config.StatusBar{Right: []string{"buffers", "cursor"}}, sources)
	if !hasSuffixIgnoringPadding(line, "2:1") {
		t.Errorf("the cursor should end the row: %q", line)
	}
}

func hasSuffixIgnoringPadding(line, suffix string) bool {
	for len(line) > 0 && (line[len(line)-1] == ' ' || rune(line[len(line)-1]) == rune(' ')) {
		line = line[:len(line)-1]
	}
	return len(line) >= len(suffix) && line[len(line)-len(suffix):] == suffix
}

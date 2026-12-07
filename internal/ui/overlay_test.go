package ui

import (
	"strings"
	"testing"
)

func TestOverlay(t *testing.T) {
	base := "aaaaaaaaaa\nbbbbbbbbbb\ncccccccccc"
	got := Overlay(base, "XY\nZW", 3, 1)
	if want := "aaaaaaaaaa\nbbbXYbbbbb\ncccZWccccc"; got != want {
		t.Fatalf("got\n%s", got)
	}
	if got := Overlay(base, "XY", 9, 2); got != "aaaaaaaaaa\nbbbbbbbbbb\nccccccccc"+"XY" {
		t.Fatalf("right edge: %q", got)
	}
}

func blank(width, height int) string {
	return strings.TrimSuffix(strings.Repeat(strings.Repeat(".", width)+"\n", height), "\n")
}

func TestASidePanelSitsRightOfThePopupOrLeftWhenThereIsNoRoom(t *testing.T) {
	got := PlaceWithSide(blank(12, 5), "AA\nAA", "B", 2, 0, 12, 0, 5)
	if want := "............\n..AAB.......\n..AA........\n............\n............"; got != want {
		t.Fatalf("beside on the right:\n%s", got)
	}
	got = PlaceWithSide(blank(12, 5), "AA", "BBB", 8, 0, 12, 0, 5)
	if want := "............\n.....BBBAA..\n............\n............\n............"; got != want {
		t.Fatalf("no room on the right, so on the left, and the popup stays put:\n%s", got)
	}
}

func TestASidePanelKeepsThePopupsBottomEdgeWhenItOpensUpward(t *testing.T) {
	got := PlaceWithSide(blank(8, 5), "AA\nAA\nAA", "B", 0, 4, 8, 0, 5)
	if want := "........\nAA......\nAA......\nAAB.....\n........"; got != want {
		t.Fatalf("got\n%s", got)
	}
}

func TestSideRoomIsTheWiderSpaceLeftOfOrRightOfThePopup(t *testing.T) {
	if got := SideRoom("AAAA", 3, 20); got != 13 {
		t.Fatalf("right: %d", got)
	}
	if got := SideRoom("AAAA", 14, 20); got != 14 {
		t.Fatalf("left: %d", got)
	}
}

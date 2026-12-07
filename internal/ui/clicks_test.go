package ui

import (
	"testing"
	"time"
)

func TestDoubleClickNeedsTheSameTargetWithinTheWindow(t *testing.T) {
	var d DoubleClick
	start, window := time.Unix(0, 0), 400*time.Millisecond
	if d.Register(1, start, window) {
		t.Fatal("first click is single")
	}
	if !d.Register(1, start.Add(100*time.Millisecond), window) {
		t.Fatal("second quick click on the same target is double")
	}
	if d.Register(1, start.Add(200*time.Millisecond), window) {
		t.Fatal("a third click starts over")
	}
	if d.Register(2, start.Add(300*time.Millisecond), window) || d.Register(2, start.Add(time.Second), window) {
		t.Fatal("other targets or slow clicks are single")
	}
}

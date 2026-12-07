package toast

import (
	"strings"
	"testing"
)

func TestToastDisappearsWhenItsTimerFires(t *testing.T) {
	var toast Toast
	first := toast.Show("copied a.txt", 0, 0)
	second := toast.Show("copied b.txt", 0, 0)
	if !toast.Visible() || !strings.Contains(toast.View(), "b.txt") {
		t.Fatal("the latest toast should show")
	}
	toast.Update(first())
	if !toast.Visible() {
		t.Fatal("an older timer must not hide a newer toast")
	}
	toast.Update(second())
	if toast.Visible() {
		t.Fatal("the toast should hide when its timer fires")
	}
}

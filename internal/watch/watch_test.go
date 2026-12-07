package watch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReportsFolderCreatedInWatchedDir(t *testing.T) {
	dir := t.TempDir()
	w := New()
	defer w.Close()
	w.Watch([]string{dir})
	got := make(chan any, 1)
	go func() { got <- w.Wait()() }()
	os.Mkdir(filepath.Join(dir, "new"), 0o755)
	select {
	case msg := <-got:
		if _, ok := msg.(ChangedMsg); !ok {
			t.Fatalf("got %#v", msg)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no change reported")
	}
}

func TestStopsWatchingDirsNoLongerWanted(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	w := New()
	defer w.Close()
	w.Watch([]string{a, b})
	w.Watch([]string{b})
	if list := w.fs.WatchList(); len(list) != 1 || list[0] != b {
		t.Fatalf("watching %v", list)
	}
}

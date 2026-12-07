package watch

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fsnotify/fsnotify"
)

type ChangedMsg struct{}

const settle = 100 * time.Millisecond

type Watcher struct{ fs *fsnotify.Watcher }

func New() *Watcher {
	fs, err := fsnotify.NewWatcher()
	if err != nil {
		return nil
	}
	return &Watcher{fs}
}

func (w *Watcher) Watch(dirs []string) {
	if w == nil {
		return
	}
	wanted := map[string]bool{}
	for _, dir := range dirs {
		wanted[dir] = true
	}
	for _, dir := range w.fs.WatchList() {
		if !wanted[dir] {
			w.fs.Remove(dir)
		}
		delete(wanted, dir)
	}
	for dir := range wanted {
		w.fs.Add(dir)
	}
}

func (w *Watcher) Watching() []string {
	if w == nil {
		return nil
	}
	return w.fs.WatchList()
}

func (w *Watcher) Wait() tea.Cmd {
	if w == nil {
		return nil
	}
	return func() tea.Msg {
		if !w.nextChange() {
			return nil
		}
		for w.changesWithin(settle) {
		}
		return ChangedMsg{}
	}
}

func (w *Watcher) nextChange() bool {
	for {
		select {
		case event, open := <-w.fs.Events:
			if !open {
				return false
			}
			if !event.Has(fsnotify.Chmod) {
				return true
			}
		case _, open := <-w.fs.Errors:
			if !open {
				return false
			}
		}
	}
}

func (w *Watcher) changesWithin(d time.Duration) bool {
	select {
	case _, open := <-w.fs.Events:
		return open
	case <-time.After(d):
		return false
	}
}

func (w *Watcher) Close() {
	if w != nil {
		w.fs.Close()
	}
}

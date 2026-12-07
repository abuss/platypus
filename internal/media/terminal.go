package media

import (
	"os"
	"sync"
)

// Terminal is platypus's output: Bubble Tea draws its frames through it, and images are sent
// through it between frames, so the two never interleave.
type Terminal struct {
	*os.File
	mu sync.Mutex
}

var screen = &Terminal{File: os.Stdout}

func Screen() *Terminal { return screen }

func (t *Terminal) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.File.Write(p)
}

func (t *Terminal) WriteString(s string) (int, error) { return t.Write([]byte(s)) }

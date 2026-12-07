package media

import (
	"fmt"
	"hash/fnv"
	"image"
	"io"
	"os"
	"strings"
	"sync"
)

type Renderer interface {
	Lines(img image.Image, cols, rows int, id uint32) []string
}

var kittyTerminals = map[string]bool{"ghostty": true, "wezterm": true, "kitty": true, "iterm.app": true}

// Ghostty plays Kitty animations from 1.4; cmux reports an older Ghostty and does not.
const (
	ghosttyAnimatesMajor = 1
	ghosttyAnimatesMinor = 4
)

func detect(getenv func(string) string, out io.Writer) Renderer {
	program := strings.ToLower(getenv("TERM_PROGRAM"))
	term := getenv("TERM")
	insideMultiplexer := getenv("TMUX") != "" || strings.HasPrefix(term, "screen")
	supported := kittyTerminals[program] || getenv("KITTY_WINDOW_ID") != "" || strings.Contains(term, "kitty") || strings.Contains(term, "ghostty")
	if supported && !insideMultiplexer {
		k := newKitty(out, animatesItself(program, getenv("TERM_PROGRAM_VERSION")))
		k.mediaFiles = program == "ghostty" || strings.Contains(term, "ghostty")
		return k
	}
	return blocks{}
}

// mediaViewer is a renderer that can show image and GIF files in their own tab; only
// Ghostty and cmux (which reports Ghostty) do it reliably.
type mediaViewer interface{ showsMediaFiles() bool }

func showsMediaFiles(r Renderer) bool {
	viewer, ok := r.(mediaViewer)
	return ok && viewer.showsMediaFiles()
}

func animatesItself(program, version string) bool {
	if program == "kitty" {
		return true
	}
	var major, minor int
	fmt.Sscanf(version, "%d.%d", &major, &minor)
	return program == "ghostty" && (major > ghosttyAnimatesMajor || major == ghosttyAnimatesMajor && minor >= ghosttyAnimatesMinor)
}

var detected = sync.OnceValue(func() Renderer { return detect(os.Getenv, screen) })

func DefaultRenderer() Renderer { return detected() }

// ShowsMediaFiles says whether this terminal can show image and GIF files in their own tab.
func ShowsMediaFiles() bool { return showsMediaFiles(DefaultRenderer()) }

const imageIDMask = 0xffffff

func ImageID(key string) uint32 {
	hash := fnv.New32a()
	hash.Write([]byte(key))
	return max(1, hash.Sum32()&imageIDMask)
}

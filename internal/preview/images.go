package preview

import (
	"fmt"
	"os"
	"strings"

	"platypus/internal/media"
)

const maxImageRows = 20

func drawImage(from string) func(target string, width int) ([]string, bool) {
	return func(target string, width int) ([]string, bool) {
		if IsExternal(target) {
			return nil, false
		}
		return media.RenderFile(ResolvePath(target, from), width, maxImageRows)
	}
}

func releaseImages(targets []string, from string) {
	for _, target := range targets {
		media.Forget(ResolvePath(target, from), media.DefaultRenderer())
	}
}

// imageStamp changes when an image the preview shows changes on disk, so it is redrawn.
func imageStamp(targets []string, from string) string {
	var stamp strings.Builder
	for _, target := range targets {
		if info, err := os.Stat(ResolvePath(target, from)); err == nil {
			fmt.Fprintf(&stamp, "%s %d %d\n", target, info.ModTime().UnixNano(), info.Size())
		}
	}
	return stamp.String()
}

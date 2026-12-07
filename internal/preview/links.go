package preview

import (
	"net/url"
	"path/filepath"
	"strings"

	"platypus/internal/markdown"
)

func hotspotAt(spots []markdown.Hotspot, row, col int) (markdown.Hotspot, bool) {
	for _, s := range spots {
		if s.Row == row && col >= s.From && col < s.To {
			return s, true
		}
	}
	return markdown.Hotspot{}, false
}

func IsExternal(target string) bool {
	parsed, err := url.Parse(target)
	return err == nil && parsed.Scheme != "" && parsed.Scheme != "file"
}

func ResolvePath(target, from string) string {
	target, _, _ = strings.Cut(target, "#")
	target = strings.TrimPrefix(target, "file://")
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Join(filepath.Dir(from), target)
}

package media

import (
	"path/filepath"
	"strings"
)

type Kind int

const (
	NotMedia Kind = iota
	Still
	Animation
	Vector
	Video
)

var kinds = map[string]Kind{
	".png": Still, ".jpg": Still, ".jpeg": Still, ".webp": Still, ".bmp": Still, ".tif": Still, ".tiff": Still,
	".gif": Animation,
	".svg": Vector,
	".mp4": Video, ".mov": Video, ".webm": Video, ".mkv": Video, ".avi": Video, ".m4v": Video,
}

func KindOf(path string) Kind { return kinds[strings.ToLower(filepath.Ext(path))] }

func IsMedia(path string) bool { return KindOf(path) != NotMedia }

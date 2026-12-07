package media

import (
	"fmt"
	"image"
	"os"
	"runtime/debug"
	"strings"
	"sync"

	"golang.org/x/image/draw"
)

const firstFrameKey = "#first"

var decoded sync.Map

func cached(key string, decode func(path string, side int) ([]Frame, error)) ([]Frame, error) {
	path, _ := strings.CutSuffix(key, firstFrameKey)
	stat, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	side := Quality()
	id := fmt.Sprintf("%s|%d|%d|%d", key, stat.ModTime().UnixNano(), stat.Size(), side)
	if frames, ok := decoded.Load(id); ok {
		return frames.([]Frame), nil
	}
	frames, err := decode(path, side)
	if err == nil {
		decoded.Store(id, frames)
	}
	return frames, err
}

func shrink(img image.Image, scaler draw.Scaler, side int) image.Image {
	size := shrunkSize(img.Bounds(), side)
	if size == img.Bounds().Sub(img.Bounds().Min) {
		return img
	}
	small := image.NewRGBA(size)
	scaler.Scale(small, size, img, img.Bounds(), draw.Src, nil)
	return small
}

// shrunkSize is bounds scaled so its longest side is at most side, or unchanged if it already is.
func shrunkSize(bounds image.Rectangle, side int) image.Rectangle {
	w, h := bounds.Dx(), bounds.Dy()
	longest := max(w, h)
	if longest <= side {
		return image.Rect(0, 0, w, h)
	}
	return image.Rect(0, 0, max(1, w*side/longest), max(1, h*side/longest))
}

type imageStore interface{ forget(image.Image) }

// Forget drops a file's decoded frames, and their images in the terminal, once nothing shows it.
func Forget(path string, renderer Renderer) {
	decoded.Range(func(key, frames any) bool {
		if strings.HasPrefix(key.(string), path+"|") || strings.HasPrefix(key.(string), path+firstFrameKey+"|") {
			decoded.Delete(key)
			if store, ok := renderer.(imageStore); ok {
				for _, frame := range frames.([]Frame) {
					store.forget(frame.Image)
				}
			}
		}
		return true
	})
	debug.FreeOSMemory()
}

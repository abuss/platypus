package media

import (
	"fmt"
	"image"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"time"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	gifDelayUnit    = 10 * time.Millisecond
	defaultGIFDelay = 100 * time.Millisecond
	fullOpacity     = 1.0
)

type Frame struct {
	Image image.Image
	Delay time.Duration
}

var decoders = map[Kind]func(path string, side int) ([]Frame, error){
	Still:     decodeStill,
	Animation: decodeGIF,
	Vector:    decodeSVG,
}

func Load(path string) ([]Frame, error) {
	decode, ok := decoders[KindOf(path)]
	if !ok {
		return nil, fmt.Errorf("%s is not an image", path)
	}
	// Animations can take a gigabyte; the viewer owns their frames, so they go when it closes.
	if KindOf(path) == Animation {
		return decode(path, Quality())
	}
	return cached(path, decode)
}

var firstFrameDecoders = map[Kind]func(path string, side int) ([]Frame, error){
	Still:     decodeStill,
	Animation: decodeStill,
	Vector:    decodeSVG,
}

func LoadFirst(path string) (image.Image, error) {
	decode, ok := firstFrameDecoders[KindOf(path)]
	if !ok {
		return nil, fmt.Errorf("%s is not an image", path)
	}
	frames, err := cached(path+firstFrameKey, func(_ string, side int) ([]Frame, error) { return decode(path, side) })
	if err != nil || len(frames) == 0 {
		return nil, err
	}
	return frames[0].Image, nil
}

func decodeStill(path string, side int) ([]Frame, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}
	return []Frame{{Image: shrink(img, draw.ApproxBiLinear, side)}}, nil
}

func decodeGIF(path string, side int) ([]Frame, error) {
	anim, frames, err := loadAnimation(path, side)
	if err != nil {
		return nil, err
	}
	for i := range frames {
		frames[i].Image = anim.frame(i)
	}
	return frames, nil
}

// An animation builds frames from the compact GIF file when they are due, so only one
// canvas is held instead of every frame decoded.
type animation struct {
	parts  *gifParts
	canvas *image.RGBA
	next   int
	side   int
}

func loadAnimation(path string, side int) (*animation, []Frame, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	parts, err := splitGIF(data)
	if err != nil {
		return nil, nil, err
	}
	frames := make([]Frame, len(parts.frames))
	for i := range frames {
		frames[i].Delay = gifDelay(parts.delays[i])
	}
	return &animation{parts: parts, side: side}, frames, nil
}

func (a *animation) bounds() image.Rectangle {
	return image.Rect(0, 0, a.parts.width, a.parts.height)
}

func (a *animation) frame(i int) image.Image { return a.frameInto(i, nil) }

// frameInto builds frame i into the given image when it has the right size, else a new one.
func (a *animation) frameInto(i int, into *image.RGBA) *image.RGBA {
	if a.canvas == nil || i < a.next {
		a.canvas, a.next = image.NewRGBA(a.bounds()), 0
	}
	var shown *image.RGBA
	for ; a.next <= i; a.next++ {
		paletted, disposal, err := a.parts.frame(a.next)
		if err != nil {
			continue
		}
		var before *image.RGBA
		if disposal == gif.DisposalPrevious {
			before = snapshot(a.canvas)
		}
		draw.Draw(a.canvas, paletted.Bounds(), paletted, paletted.Bounds().Min, draw.Over)
		if a.next == i {
			shown = shrunkInto(into, a.canvas, a.side)
		}
		dispose(a.canvas, before, paletted.Bounds(), disposal)
	}
	if shown == nil {
		shown = shrunkInto(into, a.canvas, a.side)
	}
	return shown
}

func dispose(canvas, before *image.RGBA, area image.Rectangle, disposal byte) {
	switch disposal {
	case gif.DisposalBackground:
		draw.Draw(canvas, area, image.Transparent, image.Point{}, draw.Src)
	case gif.DisposalPrevious:
		draw.Draw(canvas, canvas.Bounds(), before, image.Point{}, draw.Src)
	}
}

// The canvas keeps changing, so a frame that needs no shrinking still has to be copied.
func shrunkInto(into, canvas *image.RGBA, side int) *image.RGBA {
	size := shrunkSize(canvas.Bounds(), side)
	if into == nil || into.Bounds() != size {
		into = image.NewRGBA(size)
	}
	if size == canvas.Bounds() {
		copy(into.Pix, canvas.Pix)
	} else {
		draw.NearestNeighbor.Scale(into, size, canvas, canvas.Bounds(), draw.Src, nil)
	}
	return into
}

func snapshot(canvas *image.RGBA) *image.RGBA {
	copied := image.NewRGBA(canvas.Bounds())
	copy(copied.Pix, canvas.Pix)
	return copied
}

func gifDelay(hundredths int) time.Duration {
	if hundredths <= 0 {
		return defaultGIFDelay
	}
	return time.Duration(hundredths) * gifDelayUnit
}

func decodeSVG(path string, side int) ([]Frame, error) {
	icon, err := oksvg.ReadIcon(path, oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, err
	}
	w, h := svgSize(icon.ViewBox.W, icon.ViewBox.H, side)
	icon.SetTarget(0, 0, float64(w), float64(h))
	canvas := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, canvas, canvas.Bounds())
	icon.Draw(rasterx.NewDasher(w, h, scanner), fullOpacity)
	return []Frame{{Image: canvas}}, nil
}

func svgSize(w, h float64, side int) (int, int) {
	if w <= 0 || h <= 0 {
		return side, side
	}
	scale := float64(side) / max(w, h)
	return max(1, int(w*scale)), max(1, int(h*scale))
}

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing"
)

var palette = color.Palette{color.RGBA{}, color.RGBA{0, 0, 0, 255}, color.RGBA{255, 255, 255, 255}}

func frame(white image.Point) *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, 40, 30), palette)
	for y := 5; y < 25; y++ {
		for x := 5; x < 35; x++ {
			img.SetColorIndex(x, y, 1)
		}
	}
	img.SetColorIndex(white.X, white.Y, 2)
	return img
}

func TestShrinkKeepsEveryPictureAndTimingButStoresOnlyChanges(t *testing.T) {
	original := &gif.GIF{
		Image: []*image.Paletted{frame(image.Pt(10, 10)), frame(image.Pt(10, 10)), frame(image.Pt(20, 12))},
		Delay: []int{4, 4, 4},
	}
	shrunk := shrink(original)
	if len(shrunk.Image) != 2 || shrunk.Delay[0] != 8 || shrunk.Delay[1] != 4 {
		t.Fatalf("identical frames should merge: %d frames, delays %v", len(shrunk.Image), shrunk.Delay)
	}
	if got := shrunk.Image[1].Bounds(); got != image.Rect(10, 10, 21, 13) {
		t.Fatalf("second frame should cover only the change, got %v", got)
	}
	want, got := compose(original), compose(shrunk)
	for _, at := range []int{0, 2} {
		index := map[int]int{0: 0, 2: 1}[at]
		if !bytes.Equal(want[at].Pix, got[index].Pix) {
			t.Fatalf("picture %d changed", at)
		}
	}
}

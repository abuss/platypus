package media

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"golang.org/x/image/draw"
)

const upperHalfBlock = "▀"

type blocks struct{}

func (blocks) Lines(img image.Image, cols, rows int, _ uint32) []string {
	scaled := image.NewRGBA(image.Rect(0, 0, cols, rows*2))
	draw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), img, img.Bounds(), draw.Over, nil)
	lines := make([]string, rows)
	for y := range lines {
		var line strings.Builder
		for x := range cols {
			line.WriteString(cell(scaled.RGBAAt(x, 2*y), scaled.RGBAAt(x, 2*y+1)))
		}
		lines[y] = line.String() + "\x1b[0m"
	}
	return lines
}

func cell(top, bottom color.RGBA) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm%s", top.R, top.G, top.B, bottom.R, bottom.G, bottom.B, upperHalfBlock)
}

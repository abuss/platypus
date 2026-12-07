// Command shrink rewrites demo GIFs so each frame stores only the pixels that changed.
// ffmpeg stops doing that once the palette has a transparent colour, which the
// transparent margin around the demo window needs.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"os"
)

func compose(g *gif.GIF) []*image.RGBA {
	canvas := image.NewRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	if canvas.Bounds().Empty() {
		canvas = image.NewRGBA(g.Image[0].Bounds())
	}
	pictures := make([]*image.RGBA, len(g.Image))
	for i, frame := range g.Image {
		draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
		pictures[i] = image.NewRGBA(canvas.Bounds())
		copy(pictures[i].Pix, canvas.Pix)
		if i < len(g.Disposal) && g.Disposal[i] == gif.DisposalBackground {
			draw.Draw(canvas, frame.Bounds(), image.Transparent, image.Point{}, draw.Src)
		}
	}
	return pictures
}

func changed(before, after *image.RGBA) image.Rectangle {
	var area image.Rectangle
	b := after.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				area = area.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return area
}

func transparentIndex(palette color.Palette) (color.Palette, uint8) {
	for i, c := range palette {
		if _, _, _, a := c.RGBA(); a == 0 {
			return palette, uint8(i)
		}
	}
	// shortcut: a full 256-colour palette without a transparent entry loses its last colour; recorder palettes always reserve one.
	if len(palette) == 256 {
		palette = palette[:255]
	}
	return append(palette, color.RGBA{}), uint8(len(palette))
}

func shrink(g *gif.GIF) *gif.GIF {
	pictures := compose(g)
	out := &gif.GIF{LoopCount: g.LoopCount, Config: g.Config}
	var previous *image.RGBA
	for i, picture := range pictures {
		area := picture.Bounds()
		if previous != nil {
			area = changed(previous, picture)
		}
		if area.Empty() {
			out.Delay[len(out.Delay)-1] += g.Delay[i]
			continue
		}
		palette, clear := transparentIndex(g.Image[i].Palette)
		frame := image.NewPaletted(area, palette)
		for y := area.Min.Y; y < area.Max.Y; y++ {
			for x := area.Min.X; x < area.Max.X; x++ {
				c := picture.RGBAAt(x, y)
				if previous != nil && previous.RGBAAt(x, y) == c || c.A == 0 {
					frame.SetColorIndex(x, y, clear)
					continue
				}
				frame.SetColorIndex(x, y, uint8(palette.Index(c)))
			}
		}
		out.Image = append(out.Image, frame)
		out.Delay = append(out.Delay, g.Delay[i])
		out.Disposal = append(out.Disposal, gif.DisposalNone)
		previous = picture
	}
	return out
}

func rewrite(path string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	g, err := gif.DecodeAll(in)
	in.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	temp := path + ".shrink"
	out, err := os.Create(temp)
	if err != nil {
		return err
	}
	if err := gif.EncodeAll(out, shrink(g)); err != nil {
		out.Close()
		os.Remove(temp)
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func main() {
	for _, path := range os.Args[1:] {
		if err := rewrite(path); err != nil {
			fmt.Fprintln(os.Stderr, "shrink:", err)
			os.Exit(1)
		}
	}
}

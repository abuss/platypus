package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/gif"
	"slices"
)

const (
	gifScreenEnd        = 13
	gifPackedAt         = 10
	gifWidthAt          = 6
	gifHeightAt         = 8
	gifExtension        = 0x21
	gifControlLabel     = 0xF9
	gifImage            = 0x2C
	gifTrailer          = 0x3B
	gifDescriptorSize   = 10
	gifCodeSizeByte     = 1
	gifHasColorTable    = 0x80
	gifColorTableBits   = 0x07
	gifControlDelayAt   = 4
	gifControlDelayEnd  = 6
	gifBytesPerColor    = 3
	gifImagePackedAfter = 9
)

var errBrokenGIF = errors.New("the GIF file is broken")

// gifParts is a GIF kept as its compact file bytes, cut so each frame decodes on its own
// instead of every frame being held decoded.
type gifParts struct {
	head          []byte
	frames        [][]byte
	delays        []int
	width, height int
}

func splitGIF(data []byte) (*gifParts, error) {
	if len(data) < gifScreenEnd {
		return nil, errBrokenGIF
	}
	at := gifScreenEnd + colorTableSize(data[gifPackedAt])
	if at > len(data) {
		return nil, errBrokenGIF
	}
	parts := &gifParts{
		head:   slices.Clone(data[:at]),
		width:  int(binary.LittleEndian.Uint16(data[gifWidthAt:])),
		height: int(binary.LittleEndian.Uint16(data[gifHeightAt:])),
	}
	var control []byte
	for at < len(data) && data[at] != gifTrailer {
		end, err := blockEnd(data, at)
		if err != nil {
			return nil, err
		}
		switch {
		case data[at] == gifImage:
			parts.frames = append(parts.frames, slices.Concat(control, data[at:end]))
			parts.delays = append(parts.delays, delayOf(control))
			control = nil
		case data[at+1] == gifControlLabel:
			control = data[at:end]
		}
		at = end
	}
	if len(parts.frames) == 0 {
		return nil, errBrokenGIF
	}
	return parts, nil
}

func blockEnd(data []byte, at int) (int, error) {
	switch data[at] {
	case gifExtension:
		return subBlocksEnd(data, at+2)
	case gifImage:
		packed := at + gifImagePackedAfter
		if packed >= len(data) {
			return 0, errBrokenGIF
		}
		return subBlocksEnd(data, at+gifDescriptorSize+colorTableSize(data[packed])+gifCodeSizeByte)
	}
	return 0, errBrokenGIF
}

func subBlocksEnd(data []byte, at int) (int, error) {
	for at < len(data) {
		size := int(data[at])
		at++
		if size == 0 {
			return at, nil
		}
		at += size
	}
	return 0, errBrokenGIF
}

func colorTableSize(packed byte) int {
	if packed&gifHasColorTable == 0 {
		return 0
	}
	return gifBytesPerColor << (packed&gifColorTableBits + 1)
}

func delayOf(control []byte) int {
	if len(control) < gifControlDelayEnd {
		return 0
	}
	return int(binary.LittleEndian.Uint16(control[gifControlDelayAt:]))
}

// frame decodes frame i alone, as a one-frame GIF with the file's screen and colours.
func (p *gifParts) frame(i int) (*image.Paletted, byte, error) {
	single, err := gif.DecodeAll(bytes.NewReader(slices.Concat(p.head, p.frames[i], []byte{gifTrailer})))
	if err != nil {
		return nil, 0, err
	}
	return single.Image[0], single.Disposal[0], nil
}

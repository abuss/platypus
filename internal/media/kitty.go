package media

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi/kitty"
)

// kittyChunk is the most base64 one Kitty graphics command may carry.
const kittyChunk = 4096

// kittyPlaceholders draws images as Kitty Unicode placeholders. Each image goes to the
// terminal once, through platypus's output between frames, so the lines hold only placeholders.
type kittyPlaceholders struct {
	out        io.Writer
	animates   bool
	mediaFiles bool
	mu         sync.Mutex
	sent       map[uint32]placed
	// frameBuffers are reused for every frame of the animations being sent.
	frameBuffers commandBuffers
}

type placed struct {
	img        image.Image
	cols, rows int
}

func newKitty(out io.Writer, animates bool) *kittyPlaceholders {
	return &kittyPlaceholders{out: out, animates: animates, mediaFiles: true, sent: map[uint32]placed{}}
}

func (k *kittyPlaceholders) showsMediaFiles() bool { return k.mediaFiles }

func (k *kittyPlaceholders) Lines(img image.Image, cols, rows int, id uint32) []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	was, known := k.sent[id]
	switch {
	case known && was.img == img:
		k.place(id, cols, rows, was)
	default:
		k.send(fmt.Sprintf("a=T,U=1,f=100,i=%d,c=%d,r=%d", id, cols, rows), encodePNG(img))
	}
	k.sent[id] = placed{img, cols, rows}
	return placeholderLines(id, cols, rows)
}

// place gives an image already in the terminal a placement of the new size.
func (k *kittyPlaceholders) place(id uint32, cols, rows int, was placed) {
	if was.cols == cols && was.rows == rows {
		return
	}
	k.send(fmt.Sprintf("a=d,d=i,i=%d", id), nil)
	k.send(fmt.Sprintf("a=p,U=1,i=%d,c=%d,r=%d", id, cols, rows), nil)
}

func placeholderLines(id uint32, cols, rows int) []string {
	color := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", id>>16&0xff, id>>8&0xff, id&0xff)
	lines := make([]string, rows)
	for row := range lines {
		var line strings.Builder
		line.WriteString(color)
		for col := range cols {
			line.WriteRune(kitty.Placeholder)
			line.WriteRune(kitty.Diacritic(row))
			line.WriteRune(kitty.Diacritic(col))
		}
		lines[row] = line.String() + "\x1b[39m"
	}
	return lines
}

// commandBuffers hold one command's text while it is built.
type commandBuffers struct {
	payload []byte
	command bytes.Buffer
}

func (k *kittyPlaceholders) send(control string, data []byte) {
	k.sendWith(&commandBuffers{}, control, data)
}

func (k *kittyPlaceholders) sendWith(buffers *commandBuffers, control string, data []byte) {
	buffers.payload = base64.StdEncoding.AppendEncode(buffers.payload[:0], data)
	buffers.command.Reset()
	payload := buffers.payload
	for first := true; first || len(payload) > 0; first = false {
		chunk := payload[:min(kittyChunk, len(payload))]
		payload = payload[len(chunk):]
		more := 0
		if len(payload) > 0 {
			more = 1
		}
		if first {
			fmt.Fprintf(&buffers.command, "\x1b_G%s,q=2,m=%d;%s\x1b\\", control, more, chunk)
		} else {
			fmt.Fprintf(&buffers.command, "\x1b_Gm=%d;%s\x1b\\", more, chunk)
		}
	}
	k.out.Write(buffers.command.Bytes())
}

var fastPNG = png.Encoder{CompressionLevel: png.BestSpeed}

func encodePNG(img image.Image) []byte {
	var data bytes.Buffer
	fastPNG.Encode(&data, img)
	return data.Bytes()
}

// pngWriter encodes one image after another into the same buffers; each result is only
// good until the next.
type pngWriter struct {
	encoder png.Encoder
	data    bytes.Buffer
	state   *png.EncoderBuffer
}

func newPNGWriter() *pngWriter {
	w := &pngWriter{}
	w.encoder = png.Encoder{CompressionLevel: png.BestSpeed, BufferPool: w}
	return w
}

func (w *pngWriter) Get() *png.EncoderBuffer  { return w.state }
func (w *pngWriter) Put(b *png.EncoderBuffer) { w.state = b }

func (w *pngWriter) encode(img image.Image) []byte {
	w.data.Reset()
	w.encoder.Encode(&w.data, img)
	return w.data.Bytes()
}

func (k *kittyPlaceholders) drop(id uint32) {
	k.send(fmt.Sprintf("a=d,d=I,i=%d", id), nil)
	delete(k.sent, id)
}

func (k *kittyPlaceholders) forget(img image.Image) {
	k.mu.Lock()
	defer k.mu.Unlock()
	for id, was := range k.sent {
		if was.img == img {
			k.drop(id)
		}
	}
}

func (k *kittyPlaceholders) forgetID(id uint32) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.drop(id)
}

// Cleanup drops every image this run sent, so the terminal frees them when platypus quits.
func (k *kittyPlaceholders) Cleanup() {
	k.mu.Lock()
	defer k.mu.Unlock()
	for id := range k.sent {
		k.drop(id)
	}
}

type cleaner interface{ Cleanup() }

func Cleanup() {
	if renderer, ok := DefaultRenderer().(cleaner); ok {
		renderer.Cleanup()
	}
}

type encodedFrame struct {
	png   []byte
	delay time.Duration
}

// animator sends an animation frame by frame; terminals that animate play it themselves,
// others get one image per frame for the viewer to switch between.
type animator interface {
	sendFrame(id uint32, i int, frame encodedFrame)
	animationIDs(id uint32, count int) []uint32
	finishAnimation(id uint32, firstDelay time.Duration)
	animationLines(ids []uint32, cols, rows int) [][]string
	setPlaying(id uint32, playing bool)
}

func frameID(id uint32, i int) uint32 { return ImageID(fmt.Sprintf("%d#%d", id, i)) }

func (k *kittyPlaceholders) sendFrame(id uint32, i int, frame encodedFrame) {
	k.mu.Lock()
	defer k.mu.Unlock()
	switch {
	case !k.animates:
		k.sendWith(&k.frameBuffers, fmt.Sprintf("a=t,f=100,i=%d", frameID(id, i)), frame.png)
		k.sent[frameID(id, i)] = placed{}
	case i == 0:
		k.sendWith(&k.frameBuffers, fmt.Sprintf("a=t,f=100,i=%d", id), frame.png)
		k.sent[id] = placed{}
	default:
		k.sendWith(&k.frameBuffers, fmt.Sprintf("a=f,f=100,i=%d,z=%d", id, frame.delay.Milliseconds()), frame.png)
	}
}

// finishAnimation lets go of the frame buffers and has terminals that animate start looping.
func (k *kittyPlaceholders) finishAnimation(id uint32, firstDelay time.Duration) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.frameBuffers = commandBuffers{}
	if k.animates {
		k.send(fmt.Sprintf("a=a,i=%d,r=1,z=%d", id, firstDelay.Milliseconds()), nil)
	}
}

// animationIDs are the images an animation is shown with: one that the terminal plays,
// or one per frame for platypus to switch between.
func (k *kittyPlaceholders) animationIDs(id uint32, count int) []uint32 {
	if k.animates {
		return []uint32{id}
	}
	ids := make([]uint32, count)
	for i := range ids {
		ids[i] = frameID(id, i)
	}
	return ids
}

func (k *kittyPlaceholders) animationLines(ids []uint32, cols, rows int) [][]string {
	k.mu.Lock()
	defer k.mu.Unlock()
	lines := make([][]string, len(ids))
	for i, id := range ids {
		if was := k.sent[id]; was.cols != cols || was.rows != rows {
			k.send(fmt.Sprintf("a=d,d=i,i=%d", id), nil)
			k.send(fmt.Sprintf("a=p,U=1,i=%d,c=%d,r=%d", id, cols, rows), nil)
			k.sent[id] = placed{cols: cols, rows: rows}
		}
		lines[i] = placeholderLines(id, cols, rows)
	}
	return lines
}

func (k *kittyPlaceholders) setPlaying(id uint32, playing bool) {
	if !k.animates {
		return
	}
	state := 1
	if playing {
		state = 3
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.send(fmt.Sprintf("a=a,i=%d,s=%d,v=1", id, state), nil)
}

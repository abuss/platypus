package terminal

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/charmbracelet/x/ansi"
	"github.com/creack/pty"
	vt10x "github.com/hinshun/vt10x"
)

// ScrollbackLimit is how many completed lines the pane remembers.
const ScrollbackLimit = 2000

// Pane is a shell running in a PTY with a terminal emulator and scrollback.
type Pane struct {
	cmd        *exec.Cmd
	master     *os.File
	emu        vt10x.Terminal
	output     chan []byte
	notified   chan struct{}
	writes     chan []byte
	done       chan struct{}
	closing    chan struct{}
	closeOnce  sync.Once
	scrollback []string
	scrollPos  int
	pending    string
	keypad     bool
	exited     bool
}

// New starts program in a PTY with cwd as its working directory.
func New(program, cwd string, cols, rows int) (*Pane, error) {
	cmd := exec.Command(program)
	cmd.Dir = cwd
	master, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
	if err != nil {
		return nil, err
	}
	p := &Pane{
		cmd: cmd, master: master, emu: vt10x.New(vt10x.WithSize(cols, rows)),
		output: make(chan []byte, 8), writes: make(chan []byte, 64),
		notified: make(chan struct{}, 1),
		done:     make(chan struct{}), closing: make(chan struct{}),
	}
	go p.read()
	go p.writeLoop()
	// Push kitty keyboard protocol flags so the shell sees enhanced key events.
	// Best-effort: ignore errors (shell may not support it; legacy terminals ignore unknown sequences).
	_, _ = master.Write([]byte("\x1b[>1u"))
	return p, nil
}

func (p *Pane) writeLoop() {
	for chunk := range p.writes {
		if _, err := p.master.Write(chunk); err != nil {
			return
		}
	}
}

func (p *Pane) read() {
	defer close(p.done)
	buf := make([]byte, 64<<10)
	for {
		n, err := p.master.Read(buf)
		if n > 0 {
			chunk := append([]byte(nil), buf[:n]...)
			select {
			case p.output <- chunk:
				p.notify()
			case <-p.closing:
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// Resize changes the PTY and emulator size.
func (p *Pane) Resize(cols, rows int) {
	p.emu.Resize(cols, rows)
	_ = pty.Setsize(p.master, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
}

// Write sends input bytes to the shell.
func (p *Pane) Write(input []byte) error {
	select {
	case p.writes <- append([]byte(nil), input...):
		return nil
	case <-p.closing:
		return os.ErrClosed
	}
}

// Notify signals when new output is waiting in the pane, so the app can
// repaint without waiting for the next user event. The signal is sticky.
func (p *Pane) Notify() <-chan struct{} { return p.notified }

// Done signals when the pane's process is gone, so wake-ups cannot leak.
func (p *Pane) Done() <-chan struct{} { return p.done }

func (p *Pane) notify() {
	select {
	case p.notified <- struct{}{}:
	default:
	}
}

// Pump consumes output that is ready, without waiting for the shell.
func (p *Pane) Pump() error {
	select {
	case <-p.done:
		p.exited = true
	default:
	}
	for {
		select {
		case chunk := <-p.output:
			if bytes.Contains(chunk, []byte("\x1b[?1h")) {
				p.keypad = true
			}
			if bytes.Contains(chunk, []byte("\x1b[?1l")) {
				p.keypad = false
			}
			_, _ = p.emu.Write(chunk)
			p.collect(ansi.Strip(string(chunk)))
		default:
			return nil
		}
	}
}

func (p *Pane) collect(text string) {
	p.pending += text
	for {
		line, rest, ok := strings.Cut(p.pending, "\n")
		if !ok {
			return
		}
		p.pending = rest
		if line == "" {
			continue
		}
		p.scrollback = append(p.scrollback, line)
		if len(p.scrollback) > ScrollbackLimit {
			p.scrollback = p.scrollback[len(p.scrollback)-ScrollbackLimit:]
		}
	}
}

// View renders the live screen, or the scrollback window when scrolled.
func (p *Pane) View(height int) string {
	if p.scrollPos > 0 {
		end := len(p.scrollback) - p.scrollPos
		start := max(0, end-height)
		return strings.Join(p.scrollback[start:end], "\n")
	}
	lines := strings.Split(strings.TrimRight(screen(p.emu), "\n"), "\n")
	if len(lines) > height {
		lines = lines[len(lines)-height:]
	}
	return strings.Join(lines, "\n")
}

// screen rebuilds the emulator screen with colours: vt10x's String() keeps
// only the characters, which would throw away any theme a program paints.
func screen(emu vt10x.Terminal) string {
	cols, rows := emu.Size()
	var b strings.Builder
	for y := 0; y < rows; y++ {
		before := vt10x.Glyph{FG: vt10x.DefaultFG, BG: vt10x.DefaultBG}
		for x := 0; x < cols; x++ {
			cell := emu.Cell(x, y)
			if cell.Mode != before.Mode || cell.FG != before.FG || cell.BG != before.BG {
				b.WriteString(sgr(cell))
				before = cell
			}
			b.WriteRune(cell.Char)
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String()
}

// The mode bits mirror the order of vt10x's unexported glyph flags.
const (
	modeReverse = 1 << iota
	modeUnderline
	modeBold
	modeGfx
	modeItalic
	modeBlink
)

func sgr(cell vt10x.Glyph) string {
	codes := []string{"0"}
	for _, attr := range []struct {
		bit  int16
		code string
	}{{modeBold, "1"}, {modeItalic, "3"}, {modeUnderline, "4"}, {modeReverse, "7"}} {
		if cell.Mode&attr.bit != 0 {
			codes = append(codes, attr.code)
		}
	}
	codes = append(codes, colorCode(cell.FG, true), colorCode(cell.BG, false))
	return "\x1b[" + strings.Join(slices.DeleteFunc(codes, func(c string) bool { return c == "" }), ";") + "m"
}

// colorCode spells a vt10x colour as SGR parameters: ANSI < 16, xterm 256,
// or packed truecolour above that; the vt10x defaults mean "terminal default".
func colorCode(c vt10x.Color, fg bool) string {
	base, bright, extended, trueColour := 30, 90, "38;5;%d", "38;2;%d;%d;%d"
	if !fg {
		base, bright, extended, trueColour = 40, 100, "48;5;%d", "48;2;%d;%d;%d"
	}
	switch {
	case c == vt10x.DefaultFG || c == vt10x.DefaultBG:
		return ""
	case c < 8:
		return strconv.Itoa(base + int(c))
	case c < 16:
		return strconv.Itoa(bright + int(c) - 8)
	case c < 256:
		return fmt.Sprintf(extended, int(c))
	default:
		return fmt.Sprintf(trueColour, c>>16&0xff, c>>8&0xff, c&0xff)
	}
}

// Scroll moves through scrollback; positive values go back in time.
func (p *Pane) Scroll(lines int) {
	p.scrollPos = max(0, min(p.scrollPos+lines, len(p.scrollback)))
}

func (p *Pane) Scrollback() int { return len(p.scrollback) }

func (p *Pane) ScrollPos() int { return p.scrollPos }

func (p *Pane) Keypad() bool { return p.keypad }

func (p *Pane) Alive() bool { return !p.exited }

// Close kills the shell and releases the PTY.
func (p *Pane) Close() {
	p.closeOnce.Do(func() {
		close(p.closing)
		// Pop kitty keyboard protocol before killing the process so the outer
		// terminal's key flags are restored. Best-effort; ignore errors.
		_, _ = p.master.Write([]byte("\x1b[<u"))
		_ = p.master.Close()
		if p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
			_ = p.cmd.Wait()
		}
		p.exited = true
	})
}

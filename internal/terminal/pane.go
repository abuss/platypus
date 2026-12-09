package terminal

import (
	"bytes"
	"os"
	"os/exec"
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
		done: make(chan struct{}), closing: make(chan struct{}),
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
	lines := strings.Split(strings.TrimRight(p.emu.String(), "\n"), "\n")
	if len(lines) > height {
		lines = lines[len(lines)-height:]
	}
	return strings.Join(lines, "\n")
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

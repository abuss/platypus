package media

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/icons"
	"platypus/internal/theme"
)

const (
	notShownHere = "This file can't be shown in this terminal."
	tooBig       = "This file is too big to open in "
	unsupported  = "This file's format isn't supported in "
	notPlayable  = "Video files can't be played in "
	loading      = "Loading"
	appName      = "platypus"
)

const (
	viewerKey     = "viewer:"
	animationKey  = "animation:"
	infoRows      = 2
	infoSeparator = "  ·  "
	bytesPerKB    = 1024
)

type (
	tickMsg struct {
		viewer     *Viewer
		generation int
	}
	loadedMsg struct {
		viewer *Viewer
		frames []Frame
		anim   *animation
		err    error
	}
	sentMsg struct {
		viewer *Viewer
		ids    []uint32
	}
)

type rendered struct {
	frame      int
	cols, rows int
	lines      []string
}

type Viewer struct {
	path       string
	frames     []Frame
	current    int
	playing    bool
	err        error
	renderer   Renderer
	id         uint32
	cache      rendered
	anim       *animation
	drawn      map[int][]string
	hidden     bool
	generation int
	bounds     image.Rectangle
	sent       []uint32
	sequence   [][]string
	notice     string
	sending    bool
	closed     atomic.Bool
}

type idForgetter interface{ forgetID(uint32) }

func Open(path string, renderer Renderer) (*Viewer, tea.Cmd) {
	v := &Viewer{path: path, renderer: renderer, id: ImageID(viewerKey + path), playing: true, cache: rendered{frame: -1}}
	switch {
	case KindOf(path) == Video:
		v.notice = videoNotice()
	case !showsMediaFiles(renderer):
		v.notice, v.bounds = muted.Render(notShownHere), headerBounds(path)
	case tooBigToOpen(path):
		v.notice, v.bounds = namedNotice(tooBig), headerBounds(path)
	default:
		return v, v.load()
	}
	return v, nil
}

var muted = lipgloss.NewStyle().Foreground(theme.Muted)

// Unsupported is a tab for a file platypus can neither edit nor show, saying so with its type.
func Unsupported(path string) *Viewer {
	return &Viewer{path: path, id: ImageID(viewerKey + path), cache: rendered{frame: -1}, notice: namedNotice(unsupported)}
}

// maxMediaBytes keeps decoding, and the memory it takes, small enough to stay quick.
const maxMediaBytes = 1 << 20

func tooBigToOpen(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > maxMediaBytes
}

func videoNotice() string { return namedNotice(notPlayable) }

func loadingNotice() string { return icons.UI().Loading + " " + loading }

// namedNotice ends a notice with platypus's name in bold.
func namedNotice(text string) string {
	return muted.Render(text) + muted.Bold(true).Render(appName) + muted.Render(".")
}

// headerBounds reads an image's size from its header without decoding its pixels.
func headerBounds(path string) image.Rectangle {
	file, err := os.Open(path)
	if err != nil {
		return image.Rectangle{}
	}
	defer file.Close()
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return image.Rectangle{}
	}
	return image.Rect(0, 0, config.Width, config.Height)
}

func (v *Viewer) load() tea.Cmd {
	path := v.path
	return func() tea.Msg {
		if KindOf(path) != Animation {
			frames, err := Load(path)
			return loadedMsg{viewer: v, frames: frames, err: err}
		}
		anim, frames, err := loadAnimation(path, Quality())
		return loadedMsg{viewer: v, frames: frames, anim: anim, err: err}
	}
}

func (v *Viewer) loaded(msg loadedMsg) tea.Cmd {
	if msg.viewer != v {
		return nil
	}
	v.frames, v.anim, v.err = msg.frames, msg.anim, msg.err
	if animate, ok := v.renderer.(animator); ok && v.anim != nil && v.animated() {
		anim := v.anim
		v.bounds, v.sending, v.anim = anim.bounds(), true, nil
		return v.sendFrames(animate, anim)
	}
	return v.schedule()
}

// sendFrames builds each frame and sends it on its own, so only one is held at a time.
func (v *Viewer) sendFrames(animate animator, anim *animation) tea.Cmd {
	frames, id := slices.Clone(v.frames), ImageID(animationKey+v.path)
	return func() tea.Msg {
		var shown *image.RGBA
		writer := newPNGWriter()
		for i := 0; i < len(frames) && !v.closed.Load(); i++ {
			shown = anim.frameInto(i, shown)
			animate.sendFrame(id, i, encodedFrame{writer.encode(shown), frames[i].Delay})
		}
		animate.finishAnimation(id, frames[0].Delay)
		return sentMsg{v, animate.animationIDs(id, len(frames))}
	}
}

func (v *Viewer) allSent(msg sentMsg) tea.Cmd {
	if v.closed.Load() {
		v.forget(msg.ids)
		return nil
	}
	v.sent, v.sending = msg.ids, false
	// The decoded GIF is garbage now, and a terminal-played animation allocates nothing to collect it.
	debug.FreeOSMemory()
	return v.schedule()
}

func (v *Viewer) playedByTerminal() bool { return len(v.sent) > 0 && len(v.sent) < len(v.frames) }

func (v *Viewer) animated() bool { return len(v.frames) > 1 }

func (v *Viewer) schedule() tea.Cmd {
	if !v.playing || v.hidden || v.sending || len(v.frames) < 2 || v.playedByTerminal() {
		return nil
	}
	generation := v.generation
	return tea.Tick(v.frames[v.current].Delay, func(time.Time) tea.Msg { return tickMsg{v, generation} })
}

// SetVisible pauses playback while the viewer's tab is not showing and resumes it after.
func (v *Viewer) SetVisible(visible bool) tea.Cmd {
	if v.hidden != visible {
		return nil
	}
	v.hidden = !visible
	v.generation++
	if !visible || !v.playing {
		return nil
	}
	return v.schedule()
}

func (v *Viewer) Update(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tickMsg:
		return v.advance(msg), msg.viewer == v
	case loadedMsg:
		return v.loaded(msg), msg.viewer == v
	case sentMsg:
		if msg.viewer != v {
			return nil, false
		}
		return v.allSent(msg), true
	}
	return nil, false
}

func (v *Viewer) advance(tick tickMsg) tea.Cmd {
	if tick.viewer != v || tick.generation != v.generation || !v.playing || v.hidden {
		return nil
	}
	v.current = (v.current + 1) % len(v.frames)
	return v.schedule()
}

func (v *Viewer) TogglePlay() tea.Cmd {
	if !v.animated() {
		return nil
	}
	v.playing = !v.playing
	v.generation++
	if v.playedByTerminal() {
		v.renderer.(animator).setPlaying(v.sent[0], v.playing)
	}
	return v.schedule()
}

func (v *Viewer) Close() {
	v.closed.Store(true)
	v.forget(append(v.sent, v.id))
	v.frames, v.anim, v.drawn, v.sent, v.sequence, v.cache, v.playing = nil, nil, nil, nil, nil, rendered{frame: -1}, false
}

func (v *Viewer) forget(ids []uint32) {
	if store, ok := v.renderer.(idForgetter); ok {
		for _, id := range ids {
			store.forgetID(id)
		}
	}
}

func (v *Viewer) View(width, height int) string {
	body := v.body(width, max(1, height-infoRows))
	return lipgloss.Place(width, height-infoRows, lipgloss.Center, lipgloss.Center, body) + "\n\n" + v.info(width)
}

func (v *Viewer) body(width, height int) string {
	if v.notice != "" {
		return v.notice
	}
	if v.err != nil {
		return lipgloss.NewStyle().Foreground(theme.Muted).Render(v.err.Error())
	}
	if len(v.frames) == 0 || v.sending {
		return muted.Render(loadingNotice())
	}
	return strings.Join(v.lines(width, height), "\n")
}

func (v *Viewer) lines(width, height int) []string {
	if v.sent != nil {
		return v.sentLines(width, height)
	}
	if v.anim != nil {
		return v.animationLines(width, height)
	}
	img := v.frames[v.current].Image
	cols, rows := fit(img.Bounds(), width, height)
	if v.cache.frame != v.current || v.cache.cols != cols || v.cache.rows != rows {
		v.cache = rendered{v.current, cols, rows, v.renderer.Lines(img, cols, rows, v.id)}
	}
	return v.cache.lines
}

// sentLines points at an animation already in the terminal, placing it again only on resize.
func (v *Viewer) sentLines(width, height int) []string {
	cols, rows := fit(v.bounds, width, height)
	if v.sequence == nil || v.cache.cols != cols || v.cache.rows != rows {
		animate := v.renderer.(animator)
		v.sequence, v.cache.cols, v.cache.rows = animate.animationLines(v.sent, cols, rows), cols, rows
		if v.playedByTerminal() {
			animate.setPlaying(v.sent[0], v.playing)
		}
	}
	return v.sequence[min(v.current, len(v.sequence)-1)]
}

// Each frame is drawn once as blocks; afterwards only its lines are kept.
func (v *Viewer) animationLines(width, height int) []string {
	cols, rows := fit(v.anim.bounds(), width, height)
	if v.drawn == nil || v.cache.cols != cols || v.cache.rows != rows {
		v.drawn, v.cache.cols, v.cache.rows = map[int][]string{}, cols, rows
	}
	if lines, ok := v.drawn[v.current]; ok {
		return lines
	}
	lines := v.renderer.Lines(v.anim.frame(v.current), cols, rows, v.id)
	v.drawn[v.current] = lines
	return lines
}

func (v *Viewer) info(width int) string {
	parts := append(v.facts(), fileSize(v.path)...)
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, lipgloss.NewStyle().Foreground(theme.Muted).Render(strings.Join(parts, infoSeparator)))
}

func (v *Viewer) facts() []string {
	facts := []string{strings.ToUpper(strings.TrimPrefix(filepath.Ext(v.path), "."))}
	if size := v.size(); !size.Empty() {
		facts = append(facts, fmt.Sprintf("%d × %d", size.Dx(), size.Dy()))
	}
	if len(v.frames) > 1 {
		facts = append(facts, fmt.Sprintf("%d frames", len(v.frames)))
	}
	return facts
}

func (v *Viewer) size() image.Rectangle {
	switch {
	case !v.bounds.Empty():
		return v.bounds
	case v.anim != nil:
		return v.anim.bounds()
	case len(v.frames) > 0 && v.frames[0].Image != nil:
		return v.frames[0].Image.Bounds()
	}
	return image.Rectangle{}
}

func fileSize(path string) []string {
	if stat, err := os.Stat(path); err == nil {
		return []string{humanSize(stat.Size())}
	}
	return nil
}

func humanSize(bytes int64) string {
	units := []string{"B", "KB", "MB", "GB"}
	size, unit := float64(bytes), 0
	for size >= bytesPerKB && unit < len(units)-1 {
		size /= bytesPerKB
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d %s", bytes, units[unit])
	}
	return fmt.Sprintf("%.1f %s", size, units[unit])
}

func RenderFile(path string, maxCols, maxRows int) ([]string, bool) {
	if KindOf(path) == NotMedia || KindOf(path) == Video {
		return nil, false
	}
	img, err := LoadFirst(path)
	if err != nil || img == nil {
		return nil, false
	}
	cols, rows := fit(img.Bounds(), maxCols, maxRows)
	return DefaultRenderer().Lines(img, cols, rows, ImageID(path)), cols > 0
}

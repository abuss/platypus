package media

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/muesli/termenv"

	"platypus/internal/icons"
	"platypus/internal/theme"
)

func writePNG(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		img.Set(x, 0, color.RGBA{255, 0, 0, 255})
	}
	path := filepath.Join(t.TempDir(), "picture.png")
	file, _ := os.Create(path)
	png.Encode(file, img)
	file.Close()
	return path
}

func TestKindsComeFromTheExtension(t *testing.T) {
	cases := map[string]Kind{"a.PNG": Still, "b.gif": Animation, "c.svg": Vector, "d.mp4": Video, "e.go": NotMedia}
	for path, want := range cases {
		if KindOf(path) != want {
			t.Errorf("%s: %v, want %v", path, KindOf(path), want)
		}
	}
}

func TestFitKeepsTheAspectRatioWithinTheBox(t *testing.T) {
	cols, rows := fit(image.Rect(0, 0, 1600, 800), 40, 40)
	if cols != 40 || rows != 10 {
		t.Fatalf("wide image fit %dx%d", cols, rows)
	}
	cols, rows = fit(image.Rect(0, 0, 400, 1600), 80, 20)
	if rows != 20 || cols != 10 {
		t.Fatalf("tall image fit %dx%d", cols, rows)
	}
	if cols, rows = fit(image.Rect(0, 0, 16, 16), 80, 40); cols != 2 || rows != 1 {
		t.Fatalf("small images are not blown up, got %dx%d", cols, rows)
	}
}

func TestHalfBlocksPaintTwoPixelsPerCell(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	img.Set(0, 1, color.RGBA{0, 0, 255, 255})
	lines := blocks{}.Lines(img, 2, 1, 1)
	if len(lines) != 1 || ansi.StringWidth(lines[0]) != 2 || !strings.Contains(lines[0], "38;2;255;0;0") || !strings.Contains(lines[0], "48;2;0;0;255") {
		t.Fatalf("lines %q", lines)
	}
}

func TestAnimatedGIFsKeepEveryFrameAndItsDelay(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	animation := &gif.GIF{Delay: []int{5, 0}, Disposal: []byte{0, 0}}
	for range 2 {
		animation.Image = append(animation.Image, image.NewPaletted(image.Rect(0, 0, 4, 4), palette))
	}
	animation.Config = image.Config{Width: 4, Height: 4}
	path := filepath.Join(t.TempDir(), "anim.gif")
	file, _ := os.Create(path)
	gif.EncodeAll(file, animation)
	file.Close()
	frames, err := Load(path)
	if err != nil || len(frames) != 2 || frames[0].Delay != 5*gifDelayUnit || frames[1].Delay != defaultGIFDelay {
		t.Fatalf("frames %d err %v", len(frames), err)
	}
}

func writeGIF(t *testing.T) string {
	t.Helper()
	palette := color.Palette{color.Black, color.White}
	animation := &gif.GIF{Delay: []int{1, 1}, Disposal: []byte{0, 0}, Config: image.Config{Width: 4, Height: 4}}
	for range 2 {
		animation.Image = append(animation.Image, image.NewPaletted(image.Rect(0, 0, 4, 4), palette))
	}
	path := filepath.Join(t.TempDir(), "anim.gif")
	file, _ := os.Create(path)
	gif.EncodeAll(file, animation)
	file.Close()
	return path
}

// openGIF opens a GIF and waits until all its frames are in the terminal.
func openGIF(t *testing.T, k *kittyPlaceholders) (*Viewer, tea.Cmd) {
	t.Helper()
	v, load := Open(writeGIF(t), k)
	sendRest, _ := v.Update(load())
	next, _ := v.Update(sendRest())
	return v, next
}

func TestAnimationsAdvanceOnTheirTimerUntilPaused(t *testing.T) {
	v, cmd := openGIF(t, newKitty(io.Discard, false))
	if cmd == nil {
		t.Fatal("an animation schedules its next frame")
	}
	if next, handled := v.Update(cmd()); !handled || next == nil || v.current != 1 {
		t.Fatalf("a tick shows the next frame, current %d", v.current)
	}
	other, _ := Open(writeGIF(t), newKitty(io.Discard, false))
	if _, handled := v.Update(tickMsg{other, other.generation}); handled {
		t.Fatal("ticks for another viewer are ignored")
	}
	v.TogglePlay()
	if next, _ := v.Update(tickMsg{v, v.generation}); next != nil || v.current != 1 {
		t.Fatal("a paused animation stays on its frame")
	}
}

func TestSVGsAreRasterized(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shape.svg")
	os.WriteFile(path, []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 10"><rect width="20" height="10" fill="red"/></svg>`), 0o644)
	frames, err := Load(path)
	if err != nil || frames[0].Image.Bounds().Dx() != Quality() || frames[0].Image.Bounds().Dy() != Quality()/2 {
		t.Fatalf("svg decoded %v, %v", frames, err)
	}
}

func TestViewerShowsTheImageAndItsFacts(t *testing.T) {
	v, load := Open(writePNG(t, 64, 32), newKitty(io.Discard, false))
	if len(v.frames) != 0 || load == nil {
		t.Fatal("images load in the background")
	}
	if next, handled := v.Update(load()); !handled || next != nil {
		t.Fatal("a loaded still image does not tick")
	}
	view := v.View(40, 20)
	if !strings.Contains(view, string(kitty.Placeholder)) || !strings.Contains(ansi.Strip(view), "PNG") || !strings.Contains(ansi.Strip(view), "64 × 32") {
		t.Fatalf("view:\n%s", ansi.Strip(view))
	}
}

func TestRenderFileGivesLinesForImagesOnly(t *testing.T) {
	if lines, ok := RenderFile(writePNG(t, 32, 32), 20, 10); !ok || len(lines) == 0 {
		t.Fatal("images render")
	}
	if _, ok := RenderFile("clip.mp4", 20, 10); ok {
		t.Fatal("videos are not media")
	}
}

func TestLargeImagesAreShrunkAndDecodedOnce(t *testing.T) {
	path := writePNG(t, 2000, 1000)
	frames, err := Load(path)
	if err != nil || frames[0].Image.Bounds().Dx() != Quality() || frames[0].Image.Bounds().Dy() != Quality()/2 {
		t.Fatalf("large images shrink to %d px wide: %v %v", Quality(), frames, err)
	}
	again, _ := Load(path)
	if again[0].Image != frames[0].Image {
		t.Fatal("an unchanged file is decoded only once")
	}
}

func TestMarkdownUsesOnlyTheFirstGIFFrame(t *testing.T) {
	img, err := LoadFirst(writeGIF(t))
	if err != nil || img == nil || img.Bounds().Dx() != 4 {
		t.Fatalf("first frame %v, %v", img, err)
	}
	if _, err := LoadFirst("notes.txt"); err == nil {
		t.Fatal("non-images are refused")
	}
}

func TestQualitySetsHowLargeMediaIsKept(t *testing.T) {
	defer SetQuality(Quality())
	path := writePNG(t, 2000, 1000)
	for _, side := range []int{320, 1280} {
		SetQuality(side)
		frames, err := Load(path)
		if err != nil || frames[0].Image.Bounds().Dx() != side {
			t.Fatalf("quality %d: image is %v wide, err %v", side, frames[0].Image.Bounds().Dx(), err)
		}
		if first, _ := LoadFirst(path); first.Bounds().Dx() != side {
			t.Fatalf("quality %d: first frame is %d wide", side, first.Bounds().Dx())
		}
	}
}

func TestAnimationsAreNotCachedSoClosingFreesThem(t *testing.T) {
	path := writeGIF(t)
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	decoded.Range(func(key, _ any) bool {
		if strings.HasPrefix(key.(string), path+"|") {
			t.Fatalf("animation frames cached under %q", key)
		}
		return true
	})
}

func TestAnimationFramesBuiltOnDemandMatchTheFullDecode(t *testing.T) {
	path := writeGIF(t)
	all, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	anim, frames, err := loadAnimation(path, Quality())
	if err != nil || len(frames) != len(all) {
		t.Fatalf("frames %d err %v", len(frames), err)
	}
	for _, i := range []int{0, 1, 0, 1} {
		got, want := anim.frame(i).(*image.RGBA), all[i].Image.(*image.RGBA)
		if !bytes.Equal(got.Pix, want.Pix) || frames[i].Delay != all[i].Delay {
			t.Fatalf("frame %d differs", i)
		}
	}
}

func TestAClosedViewerStopsTicking(t *testing.T) {
	v, load := Open(writeGIF(t), newKitty(io.Discard, false))
	v.Update(load())
	v.Close()
	if cmd, _ := v.Update(tickMsg{v, v.generation}); cmd != nil {
		t.Fatal("a closed viewer must not schedule more frames")
	}
}

func TestHiddenViewersPauseAndResumeWithoutDoubleSpeed(t *testing.T) {
	v, _ := openGIF(t, newKitty(io.Discard, false))
	inFlight := tickMsg{v, v.generation}
	v.SetVisible(false)
	if cmd, _ := v.Update(inFlight); cmd != nil {
		t.Fatal("a hidden viewer must not schedule more frames")
	}
	if v.SetVisible(true) == nil {
		t.Fatal("showing it again should resume playback")
	}
	if cmd, _ := v.Update(inFlight); cmd != nil {
		t.Fatal("a tick from before the pause must not start a second timer")
	}
}

func sentImages(out *bytes.Buffer) int { return strings.Count(out.String(), "f=100") }

func TestStillImagesGoToTheTerminalOnceAndAreDrawnAsPlaceholders(t *testing.T) {
	var out bytes.Buffer
	k := newKitty(&out, false)
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	lines := k.Lines(img, 3, 2, 0x010203)
	if sentImages(&out) != 1 || strings.Contains(strings.Join(lines, ""), "\x1b_G") {
		t.Fatalf("the image goes to the terminal on its own, not inside the lines: %q", lines)
	}
	if strings.Count(lines[1], string(kitty.Placeholder)) != 3 || !strings.Contains(lines[1], "38;2;1;2;3") || ansi.StringWidth(lines[1]) != 3 {
		t.Fatalf("each row has one placeholder per column in the image id colour: %q", lines[1])
	}
	k.Lines(img, 3, 2, 0x010203)
	k.Lines(img, 30, 20, 0x010203)
	if sentImages(&out) != 1 || !strings.Contains(out.String(), "a=p") {
		t.Fatal("redrawing or resizing places the image again without resending it")
	}
}

func TestForgettingAFileDeletesItsImageFromTheTerminal(t *testing.T) {
	path := writePNG(t, 8, 8)
	frames, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	k := newKitty(&out, false)
	k.Lines(frames[0].Image, 4, 2, 7)
	Forget(path, k)
	if !strings.Contains(out.String(), "a=d,d=I,i=7") {
		t.Fatal("the terminal should drop the image")
	}
	remaining := 0
	decoded.Range(func(key, _ any) bool {
		if strings.HasPrefix(key.(string), path) {
			remaining++
		}
		return true
	})
	if remaining != 0 {
		t.Fatalf("%d decoded entries kept", remaining)
	}
}

func TestQuittingDeletesEveryImageSentToTheTerminal(t *testing.T) {
	var out bytes.Buffer
	k := newKitty(&out, false)
	k.Lines(image.NewRGBA(image.Rect(0, 0, 4, 4)), 2, 1, 5)
	k.Cleanup()
	if !strings.Contains(out.String(), "a=d,d=I,i=5") {
		t.Fatal("quitting should drop the images platypus sent")
	}
}

func TestTerminalsThatAnimatePlayGIFsThemselves(t *testing.T) {
	var out bytes.Buffer
	v, cmd := openGIF(t, newKitty(&out, true))
	if cmd != nil {
		t.Fatal("platypus should not tick frames the terminal plays")
	}
	first := v.View(20, 10)
	if sentImages(&out) != 2 || !strings.Contains(out.String(), "a=f") || !strings.Contains(out.String(), "s=3") {
		t.Fatalf("every frame goes once, then the terminal is told to play: %q", out.String())
	}
	if v.View(20, 10) != first {
		t.Fatal("the screen stays the same while the terminal plays")
	}
	v.TogglePlay()
	if !strings.Contains(out.String(), "s=1") {
		t.Fatal("pausing stops the terminal's playback")
	}
	v.Close()
	if !strings.Contains(out.String(), "a=d,d=I") {
		t.Fatal("closing drops the animation from the terminal")
	}
}

func TestOtherTerminalsGetEachFrameOnceAndTieSwitchesBetweenThem(t *testing.T) {
	var out bytes.Buffer
	v, cmd := openGIF(t, newKitty(&out, false))
	if cmd == nil {
		t.Fatal("platypus ticks the frames itself")
	}
	if sentImages(&out) != 2 {
		t.Fatalf("each frame goes once, sent %d", sentImages(&out))
	}
	first := v.View(20, 10)
	v.Update(tickMsg{v, v.generation})
	if v.View(20, 10) == first {
		t.Fatal("the next frame is drawn")
	}
	for range 4 {
		v.Update(tickMsg{v, v.generation})
		v.View(20, 10)
	}
	if sentImages(&out) != 2 {
		t.Fatal("looping sends no image again")
	}
}

func TestDetectionMatchesWhatEachSupportedTerminalCanDo(t *testing.T) {
	env := func(values map[string]string) func(string) string { return func(k string) string { return values[k] } }
	kittyIn := func(values map[string]string) (*kittyPlaceholders, bool) {
		k, ok := detect(env(values), io.Discard).(*kittyPlaceholders)
		return k, ok
	}
	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "ghostty", "TERM_PROGRAM_VERSION": "1.4.0"}); !ok || !k.animates || !k.showsMediaFiles() {
		t.Error("Ghostty 1.4 shows media files and plays animations")
	}
	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "ghostty", "TERM_PROGRAM_VERSION": "1.3.2-HEAD-+cb1ef70"}); !ok || k.animates || !k.showsMediaFiles() {
		t.Error("cmux reports an older Ghostty: media files show, and platypus plays animations")
	}
	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "iTerm.app"}); !ok || k.animates || k.showsMediaFiles() {
		t.Error("iTerm2 draws Markdown images but not media files")
	}
	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "ghostty", "TMUX": "1"}), io.Discard).(blocks); !ok {
		t.Error("inside tmux use half blocks")
	}
	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "Apple_Terminal"}), io.Discard).(blocks); !ok {
		t.Error("other terminals use half blocks")
	}
}

func TestMediaFilesShowANoticeWhereTheTerminalCannotDisplayThem(t *testing.T) {
	for name, renderer := range map[string]Renderer{"iTerm2": iTermLike(), "other terminals": blocks{}} {
		v, load := Open(writePNG(t, 64, 32), renderer)
		if load != nil {
			t.Fatalf("%s: nothing is decoded for a file that cannot be shown", name)
		}
		view := ansi.Strip(v.View(60, 20))
		if !strings.Contains(view, notShownHere) || strings.Contains(view, "Ghostty and cmux") {
			t.Fatalf("%s: the notice is missing:\n%s", name, view)
		}
		if !strings.Contains(view, "PNG") || !strings.Contains(view, "64 × 32") {
			t.Fatalf("%s: the file's facts still show:\n%s", name, view)
		}
	}
}

func iTermLike() Renderer {
	return detect(func(key string) string { return map[string]string{"TERM_PROGRAM": "iTerm.app"}[key] }, io.Discard)
}

func TestMarkdownImagesStillShowInEveryTerminalWithImages(t *testing.T) {
	k := iTermLike().(*kittyPlaceholders)
	if lines := k.Lines(image.NewRGBA(image.Rect(0, 0, 4, 4)), 2, 1, 9); !strings.Contains(lines[0], string(kitty.Placeholder)) {
		t.Fatal("iTerm2 still draws still images for Markdown previews")
	}
}

func TestVideosShowANoticeInEveryTerminal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(path, []byte("not decoded"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	boldName := lipgloss.NewStyle().Bold(true).Foreground(theme.Muted).Render("platypus")
	ghostty := newKitty(io.Discard, true)
	for name, renderer := range map[string]Renderer{"Ghostty": ghostty, "iTerm2": iTermLike(), "other terminals": blocks{}} {
		v, load := Open(path, renderer)
		raw := v.View(60, 20)
		view := ansi.Strip(raw)
		if load != nil || !strings.Contains(view, "Video files can't be played in platypus.") || !strings.Contains(view, "MP4") {
			t.Fatalf("%s: videos show the notice and their facts:\n%s", name, view)
		}
		if strings.Contains(view, "video player") || !strings.Contains(raw, boldName) {
			t.Fatalf("%s: the notice is one line with platypus in bold:\n%q", name, raw)
		}
	}
}

func TestMediaFilesOverAMegabyteAreTooBigToOpen(t *testing.T) {
	big, small := filepath.Join(t.TempDir(), "big.png"), writePNG(t, 4, 4)
	if err := os.WriteFile(big, make([]byte, maxMediaBytes+1), 0o644); err != nil {
		t.Fatal(err)
	}
	ghostty := newKitty(io.Discard, true)
	v, load := Open(big, ghostty)
	if view := ansi.Strip(v.View(60, 20)); load != nil || !strings.Contains(view, "This file is too big to open in platypus.") {
		t.Fatalf("a file over 1 MB should not load and should say why:\n%s", view)
	}
	if _, load := Open(small, ghostty); load == nil {
		t.Fatal("a small image should still load")
	}
}

func TestUnsupportedFilesSayTheirFormatIsNotSupported(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.test")
	if err := os.WriteFile(path, []byte{0x7f, 'E', 'L', 'F', 0}, 0o644); err != nil {
		t.Fatal(err)
	}
	view := ansi.Strip(Unsupported(path).View(60, 20))
	if !strings.Contains(view, "This file's format isn't supported in platypus.") || !strings.Contains(view, "TEST") {
		t.Fatalf("an unsupported file should say so and show its type:\n%s", view)
	}
}

func TestAGIFShowsOnlyOnceEveryFrameIsInTheTerminal(t *testing.T) {
	var out bytes.Buffer
	v, load := Open(writeGIF(t), newKitty(&out, true))
	sendFrames, _ := v.Update(load())
	if strings.Contains(v.View(20, 10), string(kitty.Placeholder)) || sendFrames == nil {
		t.Fatal("no frame shows while the frames go to the terminal in the background")
	}
	v.Update(sendFrames())
	if !strings.Contains(v.View(20, 10), string(kitty.Placeholder)) || !strings.Contains(out.String(), "s=3") {
		t.Fatalf("once every frame is there the GIF shows and the terminal plays it: %q", out.String())
	}
}

func TestClosingAGIFWhileItsFramesAreSentDropsThemFromTheTerminal(t *testing.T) {
	var out bytes.Buffer
	v, load := Open(writeGIF(t), newKitty(&out, true))
	sendRest, _ := v.Update(load())
	v.Close()
	v.Update(sendRest())
	if strings.Count(out.String(), "a=d,d=I") < 2 {
		t.Fatalf("both the first frame and the animation are dropped: %q", out.String())
	}
}

func samePixels(a, b *image.Paletted) bool {
	return a.Rect == b.Rect && bytes.Equal(a.Pix, b.Pix) && len(a.Palette) == len(b.Palette)
}

func eachFrameDecodesOnItsOwn(t *testing.T, path string) {
	t.Helper()
	data, _ := os.ReadFile(path)
	whole, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	parts, err := splitGIF(data)
	if err != nil || len(parts.frames) != len(whole.Image) {
		t.Fatalf("%s: split into %d frames, want %d (%v)", path, len(parts.frames), len(whole.Image), err)
	}
	for i := range whole.Image {
		frame, disposal, err := parts.frame(i)
		if err != nil || !samePixels(frame, whole.Image[i]) || disposal != whole.Disposal[i] || parts.delays[i] != whole.Delay[i] {
			t.Fatalf("%s: frame %d differs from the whole decode (%v)", path, i, err)
		}
	}
}

func TestEachGIFFrameDecodesOnItsOwnLikeTheWholeFile(t *testing.T) {
	eachFrameDecodesOnItsOwn(t, writeGIF(t))
	eachFrameDecodesOnItsOwn(t, "../../docs/media/lsp.gif")
}

func TestABrokenGIFIsAnErrorNotACrash(t *testing.T) {
	data, _ := os.ReadFile(writeGIF(t))
	for cut := range len(data) - 1 {
		splitGIF(data[:cut])
	}
}

// garbagePerFrameBudget is a fraction of one shrunk frame, so no frame-sized copy is made per frame.
const garbagePerFrameBudget = 1 << 20

func TestSendingAGIFMakesLittleGarbagePerFrame(t *testing.T) {
	SetQuality(960)
	v, load := Open("../../docs/media/lsp.gif", newKitty(io.Discard, true))
	sendRest, _ := v.Update(load())
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	sendRest()
	runtime.ReadMemStats(&after)
	if perFrame := (after.TotalAlloc - before.TotalAlloc) / uint64(len(v.frames)); perFrame > garbagePerFrameBudget {
		t.Fatalf("each frame made %d KB of garbage", perFrame>>10)
	}
}

func showsLoading(v *Viewer) bool {
	return strings.Contains(ansi.Strip(v.View(40, 12)), icons.UI().Loading+" Loading")
}

func TestMediaSaysItIsLoadingUntilItIsReady(t *testing.T) {
	v, load := Open(writeGIF(t), newKitty(io.Discard, true))
	if !showsLoading(v) {
		t.Fatal("before the file is decoded the tab says it is loading")
	}
	sendRest, _ := v.Update(load())
	if !showsLoading(v) {
		t.Fatal("while the other frames go to the terminal it still says loading")
	}
	v.Update(sendRest())
	if showsLoading(v) {
		t.Fatal("once every frame is there it no longer says loading")
	}
}

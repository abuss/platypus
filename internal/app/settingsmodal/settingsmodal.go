package settingsmodal

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"platypus/internal/icons"
	"platypus/internal/settings"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const (
	title         = "Settings"
	marginX       = 4
	marginY       = 1
	paddingX      = 2
	paddingY      = 1
	border        = 1
	sectionsWidth = 22
	sectionsGap   = 3
)

type Area struct{ X, Y, W, H int }

func (a Area) Contains(x, y int) bool { return x >= a.X && x < a.X+a.W && y >= a.Y && y < a.Y+a.H }

// Window is the settings panel's frame on a screen of W by H cells. HeaderHeight is the
// explorer's, so the section list lines up with the explorer's list.
type Window struct {
	W, H         int
	HeaderHeight int
	BackHover    bool
}

func (w Window) Frame() Area {
	content := sectionsWidth + sectionsGap + settings.PageWidth + 2*(border+paddingX)
	width := min(content, w.W-2*marginX)
	return Area{(w.W - width) / 2, marginY, width, w.H - 2*marginY}
}

func (w Window) Inner() Area {
	f := w.Frame()
	inset := border + paddingX
	return Area{f.X + inset, f.Y + border + paddingY, f.W - 2*inset, f.H - 2*(border+paddingY)}
}

func (w Window) Page() Area {
	in := w.Inner()
	offset := sectionsWidth + sectionsGap
	return Area{in.X + offset, in.Y, in.W - offset, in.H}
}

func (w Window) Sections() Area {
	in := w.Inner()
	return Area{in.X, in.Y + w.HeaderHeight, sectionsWidth, in.H - w.HeaderHeight}
}

func (w Window) Draw(screen string, panel *settings.Panel) string {
	in, page, sections := w.Inner(), w.Page(), w.Sections()
	left := lipgloss.NewStyle().Width(sectionsWidth).Height(in.H).Render(
		w.header() + strings.Repeat("\n", w.HeaderHeight) + panel.SectionsView(sections.W, sections.H))
	divider := strings.TrimSuffix(strings.Repeat(" "+lipgloss.NewStyle().Foreground(theme.Border).Render(icons.UI().Resize)+" \n", in.H), "\n")
	right := lipgloss.NewStyle().Width(page.W).Height(page.H).Render(panel.View(page.W, page.H, true))
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, divider, right)
	frame := w.Frame()
	screen = ui.Overlay(screen, theme.Modal().Padding(paddingY, paddingX).Render(body), frame.X, frame.Y)
	if box, x, y, open := panel.Dropdown(); open {
		screen = ui.Overlay(screen, box, min(page.X+x, w.W-lipgloss.Width(box)), page.Y+y)
	}
	return screen
}

func (w Window) header() string {
	if w.BackHover {
		accent := lipgloss.NewStyle().Foreground(theme.Accent)
		return accent.Width(icons.LeadingWidth).Render(icons.UI().Back) + accent.Render(title)
	}
	return icons.SectionLabel(icons.UI().Back, title)
}

func (w Window) OnBack(x, y int) bool {
	in := w.Inner()
	return y == in.Y && x >= in.X && x < in.X+icons.LeadingWidth+lipgloss.Width(title)
}

func (w Window) SectionAt(panel *settings.Panel, x, y int) (int, bool) {
	sections := w.Sections()
	row := y - sections.Y
	return row, sections.Contains(x, y) && row < panel.SectionCount()
}

func (w Window) ClickableAt(panel *settings.Panel, x, y int) bool {
	page := w.Page()
	_, onSection := w.SectionAt(panel, x, y)
	return onSection || w.OnBack(x, y) || panel.ClickableAt(x-page.X, y-page.Y)
}

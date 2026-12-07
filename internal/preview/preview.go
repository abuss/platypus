package preview

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"platypus/internal/editor"
	"platypus/internal/markdown"
	"platypus/internal/theme"
	"platypus/internal/ui"
)

const (
	jsonIndent = "  "
	farAway    = 1 << 30
)

var markdownExtensions = map[string]bool{".md": true, ".markdown": true}

func Supports(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return markdownExtensions[ext] || ext == ".json"
}

func prettyJSON(text string) string {
	var pretty bytes.Buffer
	if json.Indent(&pretty, []byte(text), "", jsonIndent) == nil {
		return pretty.String()
	}
	return text
}

type rendering struct {
	version, width, generation int
	syntaxTheme, images        string
}

type Pane struct {
	doc      markdown.Doc
	lines    []string
	selected selection
	found    found
	top      int
	drawn    rendering
	rendered bool
}

func (p *Pane) render(e *editor.Model, width int) {
	wanted := rendering{e.Buf.Version, width, theme.Generation, e.SyntaxTheme(), imageStamp(p.doc.Images, e.Path)}
	if p.rendered && p.drawn == wanted {
		return
	}
	if markdownExtensions[strings.ToLower(filepath.Ext(e.Path))] {
		p.doc = markdown.Render(e.Buf.String(), markdown.Options{Width: width, SyntaxTheme: e.SyntaxTheme(), Image: drawImage(e.Path)})
	} else {
		p.doc = markdown.Doc{Lines: markdown.Code(prettyJSON(e.Buf.String()), "json", e.SyntaxTheme(), width)}
	}
	wanted.images = imageStamp(p.doc.Images, e.Path)
	p.lines, p.drawn, p.rendered, p.found = p.doc.Lines, wanted, true, found{}
}

func (p *Pane) View(e *editor.Model, width, height int) string {
	p.render(e, width)
	p.scroll(0, height)
	out := make([]string, height)
	for y := range out {
		if i := p.top + y; i < len(p.lines) {
			out[y] = p.highlight(i, p.lines[i])
		}
	}
	return lipgloss.NewStyle().Width(width).MaxWidth(width).Render(strings.Join(out, "\n"))
}

func (p *Pane) HiddenAbove() bool { return p.top > 0 }

func (p *Pane) HiddenBelow(height int) bool { return p.top+height < len(p.lines) }

func (p *Pane) scroll(by, height int) {
	p.top = max(0, min(p.top+by, len(p.lines)-height))
}

var scrollKeys = map[string]func(height int) int{
	"up":     func(int) int { return -1 },
	"down":   func(int) int { return 1 },
	"pgup":   func(h int) int { return -h },
	"pgdown": func(h int) int { return h },
	"home":   func(int) int { return -farAway },
	"end":    func(int) int { return farAway },
}

func (p *Pane) Key(msg tea.KeyMsg, e *editor.Model, width, height int) {
	p.render(e, width)
	if step, ok := scrollKeys[msg.String()]; ok {
		p.scroll(step(height), height)
	}
}

func (p *Pane) Mouse(msg tea.MouseMsg, e *editor.Model, width, height int) (clickedLink string) {
	p.render(e, width)
	switch {
	case ui.IsWheel(msg):
		p.scroll(ui.WheelDelta(msg), height)
	case ui.IsLeftClick(msg):
		if link := p.LinkAt(msg.X, msg.Y); link != "" {
			p.selected = selection{}
			return link
		}
		p.selectMouse(msg)
	case msg.Button == tea.MouseButtonLeft || msg.Action == tea.MouseActionRelease:
		p.selectMouse(msg)
	}
	return ""
}

func (p *Pane) LinkAt(x, y int) string {
	link, _ := hotspotAt(p.doc.Links, p.top+y, x)
	return link.Target
}

func (p *Pane) CodeAt(x, y int) (string, bool) {
	button, ok := hotspotAt(p.doc.Copies, p.top+y, x)
	return button.Target, ok
}

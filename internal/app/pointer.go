package app

import "platypus/internal/findbar"

const (
	pointerDefault = "default"
	pointerHand    = "pointer"
	pointerText    = "text"
	pointerResize  = "ew-resize"
)

// iTerm2 knows pointers only by their X11 cursor-font names.
var x11Pointers = map[string]string{pointerDefault: "left_ptr", pointerHand: "hand2", pointerText: "xterm", pointerResize: "sb_h_double_arrow"}

func (m *Model) UseX11PointerNames() { m.pointerNames = x11Pointers }

func (m *Model) pointerName() string {
	if name, ok := m.pointerNames[m.pointer]; ok {
		return name
	}
	return m.pointer
}

func (m *Model) pointerAt(x, y int) string {
	if shape, modal := m.modalPointer(x, y); modal {
		return shape
	}
	if shape, known := regionPointers[m.regionAt(x, y)]; known {
		return shape(m, x, y)
	}
	return pointerDefault
}

func (m *Model) modalPointer(x, y int) (string, bool) {
	switch {
	case m.palette != nil:
		return pointerDefault, true
	case m.menu != nil:
		return pointerIf(m.menu.HasItemAt(x, y)), true
	case m.settings != nil:
		return pointerIf(m.settingsWindow().ClickableAt(m.settings, x, y)), true
	case m.confirm != nil:
		return pointerIf(m.confirm.HasButtonAt(x, y)), true
	}
	return "", false
}

var regionPointers = map[region]func(m *Model, x, y int) string{
	regionGap: func(*Model, int, int) string { return pointerResize },
	regionMenuBar: func(m *Model, x, y int) string {
		_, onTitle := m.menuBar.TitleAt(x)
		return pointerIf(onTitle || m.onPaletteButton(x, y))
	},
	regionTabBar: func(m *Model, x, _ int) string { return pointerIf(m.tabs.Hovered() >= 0 || m.previews.OnSwitch(x)) },
	regionStatusBar: func(m *Model, x, _ int) string {
		onArrow := m.findBar.ArrowAt(x) != findbar.None
		return pointerIf(m.focus == focusFind && onArrow || m.focus != focusFind && m.statusBar.ActionAt(x) != "")
	},
	regionTree: func(m *Model, x, y int) string {
		return pointerIf(m.tree.NodeAt(y-treeTop) >= 0)
	},
	regionEditor: func(m *Model, x, y int) string { return m.editorPointer(x, y) },
}

func (m *Model) editorPointer(x, y int) string {
	if m.viewer(m.activeEditor()) != nil {
		return pointerDefault
	}
	if m.preview(m.activeEditor()) != nil {
		return pointerIf(m.linkAt(x, y))
	}
	return pointerText
}

func pointerIf(clickable bool) string {
	if clickable {
		return pointerHand
	}
	return pointerDefault
}

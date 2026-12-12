package config

import "testing"

// canonicalGlobal mirrors the "Global Ctrl chords" and "Alt chords" tables in
// REFERENCE.md: the bindings platypus must offer, spelled as keymap.json does.
// Only these two tables plus "Action mode" are audited; the sidebar, prompt,
// popup-menu and terminal-pane tables in REFERENCE.md are not, and are tracked
// as gaps in FEATURE_TRACKER.md.
var canonicalGlobal = map[string]string{
	"ctrl+q":       "quit",
	"ctrl+s":       "save",
	"ctrl+n":       "newBuffer",
	"ctrl+w":       "nextWord",
	"ctrl+shift+w": "prevWord",
	"ctrl+f":       "find",
	"ctrl+shift+f": "globalSearch",
	"ctrl+p":       "openFile",
	"ctrl+b":       "toggleTree",
	"ctrl+t":       "palette",
	"ctrl+o":       "suspend",
	"ctrl+g":       "ctrlGPrefix",
	"ctrl+space":   "complete",
	"ctrl+.":       "codeAction",
	"ctrl+@":       "complete",
	"ctrl+]":       "goToDefinition",
	"ctrl+\\":      "toggleTerminal",
	"ctrl+c":       "copy",
	"ctrl+x":       "cut",
	"ctrl+v":       "paste",
	"alt+h":        "prev_buffer",
	"alt+l":        "next_buffer",
	"alt+f":        "globalSearch",
}

// REFERENCE binds Alt-↑/Alt-↓ only to terminal-pane resize, which platypus
// keeps hardcoded in the terminal owner. With no terminal pane open, platypus
// deviates by binding them to line moves; see FEATURE_TRACKER.md.
func TestAltArrowLineMovesAreADeviation(t *testing.T) {
	km := Default().Keymap
	if km.Global["alt+up"] != "moveLineUp" || km.Global["alt+down"] != "moveLineDown" {
		t.Errorf("alt+up/alt+down should stay on moveLineUp/moveLineDown, got %q/%q",
			km.Global["alt+up"], km.Global["alt+down"])
	}
}

// canonicalAction mirrors the "Action mode" table in REFERENCE.md.
var canonicalAction = map[string]string{
	"left": "cursorLeft", "shift+left": "selectLeft",
	"right": "cursorRight", "shift+right": "selectRight",
	"up": "cursorUp", "shift+up": "selectUp",
	"down": "cursorDown", "shift+down": "selectDown",
	"home": "lineStart", "shift+home": "selectLineStart",
	"end": "lineEnd", "shift+end": "selectLineEnd",
	"pgup": "pageUp", "pgdown": "pageDown",
	"w": "nextWord", "b": "prevWord",
	" ": "beginSelectChar",
	"x": "selectLine", "X": "expandSelection",
	"y": "yank", "p": "pasteAfter", "P": "pasteBefore",
	"d": "deleteSelection", "c": "change",
	"u": "undo", "U": "redo",
	"/": "find", "n": "findNext", "N": "findPrev",
	"%": "matchBracket",
	"f": "jumpForward", "F": "jumpBackward",
	"[": "prevDiagnostic", "]": "nextDiagnostic",
	":":     "commandMode",
	"?":     "help",
	"alt+-": "objectPrefix",
}

func TestGlobalTableMatchesReference(t *testing.T) {
	km := Default().Keymap
	for key, want := range canonicalGlobal {
		if got := km.Global[key]; got != want {
			t.Errorf("global %q = %q, want %q", key, got, want)
		}
	}
}

func TestActionTableMatchesReference(t *testing.T) {
	km := Default().Keymap
	for key, want := range canonicalAction {
		if got := km.Action[key]; got != want {
			t.Errorf("action %q = %q, want %q", key, got, want)
		}
	}
}

func TestEditModeOnlyBindingsStayOutOfGlobal(t *testing.T) {
	km := Default().Keymap
	// Ctrl-A/Ctrl-E are readline line moves in Edit mode only; Ctrl-Z/Ctrl-Y
	// stay in the editor table so prompts and the terminal keep their own use.
	for key, want := range map[string]string{
		"ctrl+a": "lineStart",
		"ctrl+e": "lineEnd",
		"ctrl+z": "undo",
		"ctrl+y": "redo",
	} {
		if got := km.Editor[key]; got != want {
			t.Errorf("editor %q = %q, want %q", key, got, want)
		}
		if bound := km.Global[key]; bound != "" {
			t.Errorf("global must not bind %q (got %q)", key, bound)
		}
	}
}

// Ctrl-< and Ctrl-> are Ctrl+Shift+, and Ctrl+Shift+.: no legacy encoding
// exists and platypus does not negotiate the kitty protocol, so the chords can
// never arrive. Buffer start/end live on Ctrl+Home/Ctrl+End instead.
func TestChordsWithNoLegacyEncodingStayUnbound(t *testing.T) {
	km := Default().Keymap
	for _, key := range []string{"ctrl+<", "ctrl+>"} {
		if bound := km.Global[key]; bound != "" {
			t.Errorf("global binds %q = %q, but the chord can never reach platypus", key, bound)
		}
	}
}

func TestHJKLStayUnbound(t *testing.T) {
	km := Default().Keymap
	for _, key := range []string{"h", "j", "k", "l"} {
		if bound := km.Action[key]; bound != "" {
			t.Errorf("action %q = %q, but h/j/k/l are intentionally not bound", key, bound)
		}
	}
}

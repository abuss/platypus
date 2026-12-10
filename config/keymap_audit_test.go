package config

import "testing"

// canonicalGlobal mirrors the "Global Ctrl chords" and "Alt chords" tables in
// REFERENCE.md: the bindings platypus must offer, spelled as keymap.json does.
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
	"ctrl+@":       "complete",
	"ctrl+]":       "goToDefinition",
	"ctrl+\\":      "toggleTerminal",
	"ctrl+<":       "documentStart",
	"ctrl+>":       "documentEnd",
	"ctrl+c":       "copy",
	"ctrl+x":       "cut",
	"ctrl+v":       "paste",
	"alt+h":        "prev_buffer",
	"alt+l":        "next_buffer",
	"alt+f":        "globalSearch",
	"alt+up":       "moveLineUp",
	"alt+down":     "moveLineDown",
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

func TestHJKLStayUnbound(t *testing.T) {
	km := Default().Keymap
	for _, key := range []string{"h", "j", "k", "l"} {
		if bound := km.Action[key]; bound != "" {
			t.Errorf("action %q = %q, but h/j/k/l are intentionally not bound", key, bound)
		}
	}
}

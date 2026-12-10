package app

import "testing"

import tea "github.com/charmbracelet/bubbletea"

// REFERENCE: prompts cancel on Esc, Ctrl-G, Ctrl-C and Ctrl-Q, and none of
// those chords copy, quit or do anything else while a prompt is open.
var cancelChords = []struct {
	name string
	msg  tea.KeyMsg
}{
	{"Esc", key(tea.KeyEsc)},
	{"Ctrl-G", key(tea.KeyCtrlG)},
	{"Ctrl-C", key(tea.KeyCtrlC)},
	{"Ctrl-Q", key(tea.KeyCtrlQ)},
}

func TestCancelChordsCloseTheColonPrompt(t *testing.T) {
	for _, chord := range cancelChords {
		t.Run(chord.name, func(t *testing.T) {
			m, _, clip := setup(t)
			m.Update(key(tea.KeyEnter))
			m.Update(key(tea.KeyEsc))
			m.Update(key(tea.KeyRunes, ':'))
			m.Update(key(tea.KeyRunes, 'q'))
			m.Update(chord.msg)
			if m.promptVisible() {
				t.Fatalf("%s did not close the prompt: %s", chord.name, m.View())
			}
			if len(m.tabs.Editors) != 1 {
				t.Errorf("%s in a prompt must not close the tab, %d editors", chord.name, len(m.tabs.Editors))
			}
			if clip.s != "" {
				t.Errorf("%s in a prompt copied %q", chord.name, clip.s)
			}
		})
	}
}

func TestCancelChordsCloseTheFindBar(t *testing.T) {
	for _, chord := range cancelChords {
		t.Run(chord.name, func(t *testing.T) {
			m, _, clip := setup(t)
			m.Update(key(tea.KeyEnter))
			m.Update(key(tea.KeyEsc))
			m.Update(key(tea.KeyRunes, '/'))
			m.Update(key(tea.KeyRunes, 'h'))
			m.Update(chord.msg)
			if m.focus == focusFind {
				t.Fatalf("%s did not close the find bar: %s", chord.name, m.View())
			}
			if clip.s != "" {
				t.Errorf("%s in the find bar copied %q", chord.name, clip.s)
			}
		})
	}
}

func TestCancelChordStopsAReplaceWalk(t *testing.T) {
	for _, chord := range cancelChords {
		t.Run(chord.name, func(t *testing.T) {
			m, _, _ := setup(t)
			m.Update(key(tea.KeyEnter))
			m.Update(key(tea.KeyEsc))
			m.Update(key(tea.KeyRunes, '/'))
			m.Update(key(tea.KeyRunes, 'o'))
			m.Update(key(tea.KeyTab))
			m.Update(key(tea.KeyRunes, 'a'))
			m.Update(key(tea.KeyEnter))
			if m.focus != focusFind {
				t.Fatal("Enter with a replacement should keep the find bar open")
			}
			m.Update(chord.msg)
			if m.focus == focusFind {
				t.Fatalf("%s did not close the replace walk: %s", chord.name, m.View())
			}
		})
	}
}

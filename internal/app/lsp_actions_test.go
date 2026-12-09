package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"platypus/config"
	"platypus/internal/buffer"
	"platypus/internal/editor"
	"platypus/internal/langserver"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func setupGoplsProject(t *testing.T) (*Model, string) {
	t.Helper()
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(dir, &fakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	return m, dir
}

func openAndWait(t *testing.T, m *Model, path string, ready func() bool) {
	t.Helper()
	drive(t, m, m.Open(path), func(msg tea.Msg) bool {
		_, ok := msg.(langserver.DiagnosticsMsg)
		return ok && ready()
	})
}

func editorAt(m *Model, path string) *editor.Model {
	if i, open := m.tabs.Find(path); open {
		return m.tabs.Editors[i]
	}
	return nil
}

func putCursorOn(t *testing.T, m *Model, word string, row int) *editor.Model {
	t.Helper()
	e := m.activeEditor()
	if e == nil {
		t.Fatal("no active editor")
	}
	e.Buf.HasSel = false
	e.GoTo(buffer.Pos{Row: row, Col: strings.Index(string(e.Buf.Lines[row]), word)})
	return e
}

func TestCodeActionPickerAppliesWorkspaceEdit(t *testing.T) {
	m, dir := setupGoplsProject(t)
	path := filepath.Join(dir, "main.go")
	src := "package main\n\nfunc greet(name string) string {\n\treturn \"hi \" + name\n}\n\nfunc main() {\n\tgreet(\"world\")\n}\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	openAndWait(t, m, path, func() bool { return m.activeEditor() != nil })
	e := putCursorOn(t, m, "greet", 7)

	// ctrl+. only reaches us as a kitty-protocol byte, so drive the action
	// through :codeaction, the documented fallback.
	cmd := colonDispatch(m, e, "codeAction", "")
	drive(t, m, cmd, func(tea.Msg) bool { return m.completion != nil })
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "Inline") {
		t.Fatalf("no inline function action in the popup:\n%s", view)
	}

	for i := 0; i < 10 && !strings.Contains(m.completion.Chosen().Label, "Inline"); i++ {
		_, cmd = m.Update(key(tea.KeyDown))
	}
	_, cmd = m.Update(key(tea.KeyEnter))
	if m.pickerActions != nil || m.completion != nil {
		t.Fatalf("picker still open after accepting an action:\n%s", screenText(m))
	}
	if cmd != nil {
		drive(t, m, cmd, func(tea.Msg) bool { return strings.Contains(e.Buf.String(), `"hi " + "world"`) })
	}
	txt := e.Buf.String()
	if !strings.Contains(txt, "_ = \"hi \" + \"world\"") || strings.Contains(txt, "greet(\"world\")") {
		t.Fatalf("inline call action was not applied:\n%s", txt)
	}
}

func TestRenamePromptAppliesEditsAcrossFiles(t *testing.T) {
	m, dir := setupGoplsProject(t)
	mainPath := filepath.Join(dir, "main.go")
	greeterPath := filepath.Join(dir, "greeter.go")
	for p, src := range map[string]string{
		mainPath:    "package main\n\nfunc main() {\n\tgreet(\"world\")\n}\n",
		greeterPath: "package main\n\nfunc greet(name string) string {\n\treturn \"hi \" + name\n}\n",
	} {
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	openAndWait(t, m, greeterPath, func() bool { return m.activeEditor() != nil })
	if _, cmd := m.Update(m.Open(mainPath)); cmd != nil {
		drive(t, m, cmd, func(tea.Msg) bool { return editorAt(m, mainPath) != nil })
	}
	e := putCursorOn(t, m, "greet", 3)

	cmd := colonDispatch(m, e, "rename", "")
	if m.prompt == nil {
		t.Fatalf("rename did not open a prompt:\n%s", screenText(m))
	}
	m.Update(key(tea.KeyCtrlU)) // the prompt is prefilled with the old name
	typeInto(m, "sayHello")
	_, cmd = m.Update(key(tea.KeyEnter))
	drive(t, m, cmd, func(tea.Msg) bool {
		greeter, _ := os.ReadFile(greeterPath)
		main, _ := os.ReadFile(mainPath)
		return strings.Contains(string(greeter), "sayHello") && strings.Contains(string(main), "sayHello")
	})
	if b, _ := os.ReadFile(greeterPath); !strings.Contains(string(b), "sayHello") {
		t.Fatalf("greeter.go was not saved after rename:\n%s", b)
	}
	if b, _ := os.ReadFile(mainPath); !strings.Contains(string(b), "sayHello(\"world\")") {
		t.Fatalf("main.go on disk was not renamed:\n%s", b)
	}
}

func TestDiagnosticNavigation(t *testing.T) {
	m, dir := setupGoplsProject(t)
	path := filepath.Join(dir, "main.go")
	src := "package main\n\nfunc main() {\n\tundefinedOne()\n\tundefinedTwo()\n}\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	openAndWait(t, m, path, func() bool { return len(m.activeEditor().Diags) >= 2 })
	e := putCursorOn(t, m, "undefinedTwo", 4)

	if echo := ansi.Strip(echoLine(m)); !strings.Contains(echo, "undefined: undefinedTwo") {
		t.Fatalf("echo line does not show the diagnostic under the cursor:\n%s", echo)
	}

	m.Update(key(tea.KeyEsc)) // action mode owns [ and ]
	m.Update(key(tea.KeyRunes, '['))
	if e.Buf.Cursor.Row != 3 {
		t.Fatalf("prev diagnostic left the cursor on row %d, want row 3", e.Buf.Cursor.Row)
	}
	m.Update(key(tea.KeyRunes, ']'))
	if e.Buf.Cursor.Row != 4 {
		t.Fatalf("next diagnostic left the cursor on row %d, want row 4", e.Buf.Cursor.Row)
	}
}

func TestDefinitionJumpAndBack(t *testing.T) {
	m, dir := setupGoplsProject(t)
	path := filepath.Join(dir, "main.go")
	src := "package main\n\nfunc main() {\n\tgreet(\"world\")\n}\n\nfunc greet(name string) string {\n\treturn \"hi \" + name\n}\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	openAndWait(t, m, path, func() bool { return m.activeEditor() != nil })
	e := putCursorOn(t, m, "greet", 3)

	_, cmd := m.Update(key(tea.KeyCtrlCloseBracket))
	drive(t, m, cmd, func(tea.Msg) bool { return e.Buf.Cursor.Row == 6 })
	if line := string(e.Buf.Lines[e.Buf.Cursor.Row]); !strings.Contains(line, "func greet") {
		t.Fatalf("ctrl+] did not land on the definition: %q", line)
	}

	if cmd := colonDispatch(m, e, "jump_back", ""); cmd != nil {
		drive(t, m, cmd, func(tea.Msg) bool { return e.Buf.Cursor.Row == 3 })
	}
	if line := string(e.Buf.Lines[e.Buf.Cursor.Row]); !strings.Contains(line, "greet(\"world\")") {
		t.Fatalf("jump back did not restore the call location: %q", line)
	}
}

func TestCanonicalCommandNamesDispatch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\nfour\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(dir, &fakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if cmd := m.Open(path); cmd != nil {
		drive(t, m, cmd, func(tea.Msg) bool { return m.activeEditor() != nil })
	}
	e := m.activeEditor()
	e.Diags = []editor.Diag{
		{Row: 1, Start: 0, End: 3, Severity: editor.SevError, Message: "bad one"},
		{Row: 3, Start: 0, End: 5, Severity: editor.SevError, Message: "bad four"},
	}
	e.Buf.HasSel = false
	e.GoTo(buffer.Pos{Row: 2})

	colonDispatch(m, e, "next_diagnostic", "")
	if e.Buf.Cursor.Row != 3 {
		t.Fatalf("next_diagnostic left the cursor on row %d, want row 3", e.Buf.Cursor.Row)
	}
	colonDispatch(m, e, "prev_diagnostic", "")
	if e.Buf.Cursor.Row != 1 {
		t.Fatalf("prev_diagnostic left the cursor on row %d, want row 1", e.Buf.Cursor.Row)
	}

	for _, name := range []string{"code_action", "goto_definition"} {
		m.status = ""
		colonDispatch(m, e, name, "")
		if m.status == "" {
			t.Fatalf("%s did not reach the language-server command", name)
		}
	}
}

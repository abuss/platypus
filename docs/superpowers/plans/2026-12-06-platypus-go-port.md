# platypus (Go port) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Go editor that daily-drives with platypus's edit-mode-as-home and selection-first editing, using a forked tie codebase for all chrome, LSP and file handling.

**Architecture:** Fork `haris-rancevas/tie`, rename its module to `platypus`, and add an Edit/Action mode gate on top of tie's existing `modalKey` owner chain. Keep tie's `[][]rune` buffer and bubbletea/lipgloss renderer; add selection-first operations to the buffer, platypus's command set to the app, and a new `internal/terminal` package ported from `terminal.rs`.

**Tech Stack:** Go 1.27.1, bubbletea 1.3.x, lipgloss, chroma v2 (syntax kept for v1), creack/pty + hinshun/vt10x (already in tie's `go.mod`), encoding/json (config stays JSON).

**Spec:** `docs/superpowers/specs/2026-12-06-platypus-go-port-design.md` (read both documents before starting).

## Global Constraints

- Module and binary name: `platypus`. All imports use the `platypus/...` prefix.
- Config path: `~/.config/platypus/config.json`; `PLATYPUS_CONFIG` overrides it; `PLATYPUS_KEYDEBUG=1` echoes raw keys.
- License: GPL-3.0 inherited from tie; keep its `LICENSE` file and say so in the README.
- Text storage stays `[][]rune` + `Pos{Row,Col}`. No rope, no character-offset layer.
- Config stays JSON. Chroma highlighting stays for v1. No new dependencies beyond tie's `go.mod` without a spec-driven reason.
- Terminal scrollback cap: 2000 rows.
- The single runnable check: `go test ./...`.
- Every task ends with a commit on the local branch (Task 1 initializes git).

## Review Focus

These five conditions are implied by the spec but are the likeliest to break in normal use. Each is pinned to a test in its owning task.

1. Esc while a palette/prompt/completion overlay is open must close the overlay, not toggle mode — Task 2 test.
2. An unbound printable key in action mode must be swallowed, never inserted into the buffer — Task 2 test.
3. A selection-first edit must undo in one step and redo restore it — Task 3 test.
4. Toggling the terminal pane off and on must preserve the same process and its scrollback — Task 8 test.
5. Ctrl-Q with unsaved changes in action mode must still prompt instead of quitting — Task 4 test.

## File Structure

| File | Responsibility |
|---|---|
| `go.mod`, `cmd/platypus/main.go` | Module identity, startup, kitty keys, config path |
| `config/config.go`, `config/keymap.json` | `Keymap.Action`/`edit` maps and default bindings |
| `internal/app/app.go` | `Mode` state on `app.Model`; terminal pane fields |
| `internal/app/input.go` | Esc gate, action dispatch, command map, suspend |
| `internal/app/statusbar.go` | Mode indicator segment |
| `internal/app/view.go` | Terminal pane rendering |
| `internal/buffer/buffer.go` | Selection-first operations, grouped edits |
| `internal/lsp/client.go`, `internal/lsp/protocol.go` | Code actions, rename, workspace symbols |
| `internal/terminal/*.go` (new) | PTY, vt10x emulator, scrollback, key encoding |
| `internal/app/*_test.go`, `internal/buffer/*_test.go`, `internal/terminal/*_test.go` | Tests |

---

### Task 1: Fork tie as `platypus`

**Files:** Create the full tree from tie; Modify `go.mod`, all Go import paths, `cmd/platypus/main.go`; Create `LICENSE`.

**Interfaces:**
- Consumes: nothing.
- Produces: a buildable module `platypus` with packages at `platypus/...` and binary at `platypus/cmd/platypus`, all inherited tests passing.

- [ ] **Step 1: Obtain tie's source**

```bash
git clone --depth 1 https://github.com/haris-rancevas/tie.git /tmp/opencode/tie  # skip if already cloned
cd /tmp/opencode/tie && git ls-files | tar -T - -cf - | (cd /home/abuss/Work/devel/platypus-go && tar -xf -)
```

Keep `FEASIBILITY.md` and `docs/superpowers/` from this workspace; do not overwrite them.

- [ ] **Step 2: Verify the fork fails before the rename**

Run: `go build ./...`
Expected: FAIL with unresolved `tie/...` imports.

- [ ] **Step 3: Rename the module and imports**

In `go.mod`, replace `module tie` with `module platypus`. In every `.go` file, replace the import prefix `tie/` with `platypus/`. Rename directory `cmd/tie` to `cmd/platypus`. Replace the startup error prefix `"tie:"` with `"platypus:"`. Copy tie's `LICENSE` (GPL-3.0) to the workspace root.

- [ ] **Step 4: Verify the fork is healthy**

Run: `go build ./... && go test ./...`
Expected: PASS — all inherited tie tests pass unchanged.

- [ ] **Step 5: Commit**

```bash
git init && git add -A && git commit -m "fork tie as platypus"
```

---

### Task 2: Mode state and the Esc gate

**Files:** Modify `internal/app/app.go`, `internal/app/input.go`, `config/config.go`, `config/keymap.json`; Test `internal/app/mode_test.go`.

**Interfaces:**
- Consumes: `app.New(root string, clip Clipboard, cfg *config.Config) *Model`, `func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)`, `func (m *Model) OpenOnStart(file string)`, test helpers `setup(t)`, `key(t, r...)`, `click(x, y)` from `internal/app/app_test.go`.
- Produces: `type Mode int` with `ModeEdit` (zero value) and `ModeAction`; `(m Mode) String() string`; `app.Model.Mode Mode`; `app.Model.pending string`; `config.Keymap.Action map[string]string` and `config.Keymap.Edit map[string]string`; `func (m *Model) actionKey(msg tea.KeyMsg, e *editor.Model) tea.Cmd` in `internal/app/input.go`.

- [ ] **Step 1: Write the failing mode test**

```go
func TestModeGate(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	text := func() string { return m.activeEditor().Buf.String() }
	if m.Mode != ModeEdit { t.Fatalf("default mode %v", m.Mode) }
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeAction { t.Fatalf("Esc should enter action mode, got %v", m.Mode) }
	before := text()
	m.Update(key(tea.KeyRunes, 'x'))
	if text() != before { t.Fatalf("action mode inserted %q", text()) }
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeEdit { t.Fatalf("Esc should return to edit mode") }
	m.Update(key(tea.KeyRunes, 'x'))
	if !strings.Contains(text(), "x") { t.Fatalf("edit mode did not insert: %q", text()) }
}

func TestEscClosesOverlayWithoutTogglingMode(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc)) // action mode
	m.Update(key(tea.KeyCtrlP)) // palette
	if m.palette == nil { t.Fatal("palette did not open") }
	m.Update(key(tea.KeyEsc))
	if m.palette != nil { t.Fatal("Esc should close the palette") }
	if m.Mode != ModeAction { t.Fatalf("overlay Esc changed mode to %v", m.Mode) }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/app -run 'TestModeGate|TestEscClosesOverlay' -v`
Expected: FAIL — `Mode` and `ModeEdit` undefined.

- [ ] **Step 3: Implement mode state and dispatch**

In `internal/app/app.go`, declare `Mode`, its constants and `String()`, and add fields `Mode Mode` and `pending string` to `app.Model`. In `config/config.go`, extend `Keymap` with `Action` and `Edit` maps. In `internal/app/input.go`, after `modalKey` returns unhandled, let Esc toggle the mode and clear `pending`; in action mode, call `m.actionKey(msg, m.activeEditor())` instead of `m.focusedKey(msg)`. `actionKey` looks up `m.cfg.Keymap.Action[msg.String()]` and dispatches via `commands`; otherwise it calls `e.Key(msg)` for bound editor keys and swallows unbound printable keys (see Review Focus 2). Add empty `action` and `edit` objects to `config/keymap.json`.

- [ ] **Step 4: Run tests to verify they pass and nothing regressed**

Run: `go test ./internal/app ./config -v`
Expected: PASS, including all inherited app tests.

- [ ] **Step 5: Commit**

```bash
git add internal/app config && git commit -m "feat: edit/action mode gate and Esc dispatch"
```

---

### Task 3: Selection-first buffer operations

**Files:** Modify `internal/buffer/buffer.go`; Test `internal/buffer/selection_test.go`.

**Interfaces:**
- Consumes: `buffer.Buffer`, `buffer.Pos`, `WordAt(p Pos) (start, end Pos, ok bool)`, `WordBounds(p Pos)`, `recordGroup(ops ...op)`, `Selection() (a, z Pos, ok bool)`, `Select(a, z Pos)`.
- Produces: `func (b *Buffer) SelectWordAt(p Pos) (Pos, Pos, bool)`; `func (b *Buffer) SelectLineAt(p Pos) (Pos, Pos)`; `func (b *Buffer) ExpandSelection(a, z Pos) (Pos, Pos)`; `func (b *Buffer) MatchBracket(p Pos) (Pos, bool)`; `func (b *Buffer) JumpToChar(p Pos, ch rune, back bool) (Pos, bool)`; `func (b *Buffer) NextWord(p Pos, back bool) Pos`; `func (b *Buffer) ChangeSelection(s string) bool`; `func (b *Buffer) ApplyEdits(edits []Edit) bool` with `type Edit struct { Start, End Pos; Text string }`.

- [ ] **Step 1: Write the failing buffer tests**

```go
func TestChangeSelectionUndoesAsOneStep(t *testing.T) {
	b := New("hello world\n")
	b.Select(Pos{0, 0}, Pos{0, 5})
	if !b.ChangeSelection("bye") { t.Fatal("change failed") }
	if b.String() != "bye world\n" { t.Fatalf("got %q", b.String()) }
	b.Undo()
	if b.String() != "hello world\n" { t.Fatalf("undo got %q", b.String()) }
	b.Redo()
	if b.String() != "bye world\n" { t.Fatalf("redo got %q", b.String()) }
}

func TestJumpToCharNoMatchLeavesCursor(t *testing.T) {
	b := New("abc\n")
	at, ok := b.JumpToChar(Pos{0, 0}, 'z', false)
	if ok || at != (Pos{0, 0}) { t.Fatalf("got %v, %v", at, ok) }
}

func TestExpandSelectionReachesLineBounds(t *testing.T) {
	b := New("hello world\n")
	a, z := b.ExpandSelection(Pos{0, 2}, Pos{0, 5})
	if a != (Pos{0, 0}) || z != (Pos{0, 11}) { t.Fatalf("got %v..%v", a, z) }
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/buffer -run 'TestChangeSelection|TestJumpToChar|TestExpandSelection' -v`
Expected: FAIL — methods undefined.

- [ ] **Step 3: Implement the operations**

Add the methods to `internal/buffer/buffer.go`. `SelectWordAt` delegates to `WordAt`; `SelectLineAt`/`ExpandSelection` use `LineBounds`; `MatchBracket` scans forward/backward for the matching pair; `JumpToChar` scans lines in the requested direction; `NextWord` uses `WordBounds`. `ChangeSelection` and `ApplyEdits` must perform their edits directly with `removeRange`/`insertAt` and record a single grouped undo via `recordGroup`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/buffer -v`
Expected: PASS, including inherited buffer tests.

- [ ] **Step 5: Commit**

```bash
git add internal/buffer && git commit -m "feat: selection-first buffer operations"
```

---

### Task 4: Action-mode commands and default keymap

**Files:** Modify `internal/app/input.go`, `config/keymap.json`; Test `internal/app/commands_test.go`.

**Interfaces:**
- Consumes: `commands map[string]command` (where `command` is `func(m *Model, e *editor.Model, pending string) tea.Cmd`), `actionKey` from Task 2, `buffer.Edit` from Task 3.
- Produces: command names `newBuffer`, `suspend`, `toggleTerminal`, `nextWord`, `prevWord`, `jumpChar`, `selectWord`, `selectLine`, `expandSelection`, `deleteSelection`, `change`, `yank`, `gotoPrefix`, `jumpBack`, `globalSearch`; `func (m *Model) newBuffer() tea.Cmd`.

- [ ] **Step 1: Write the failing command test**

```go
func TestQuitGuardWorksInActionMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc)) // action mode
	m.Update(key(tea.KeyRunes, '!'))
	if _, cmd := m.Update(key(tea.KeyCtrlQ)); cmd != nil { t.Fatal("dirty quit must confirm") }
	if m.Mode != ModeAction { t.Fatalf("mode changed during quit guard: %v", m.Mode) }
}

func TestActionKeymapDispatchesWordMotion(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	m.Update(key(tea.KeyEsc))
	before := m.activeEditor().Buf.Cursor
	m.Update(key(tea.KeyRunes, 'w'))
	if m.activeEditor().Buf.Cursor == before { t.Fatal("w did not move the cursor") }
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/app -run 'TestQuitGuardWorksInActionMode|TestActionKeymap' -v`
Expected: FAIL — `w` inserts instead of dispatching, or no command exists.

- [ ] **Step 3: Add the commands and bindings**

Add the named handlers to `commands` in `internal/app/input.go`, wiring the buffer methods from Task 3 and existing tie commands (`goToDefinition` etc.). Set these `global` defaults in `config/keymap.json`: `ctrl+s` save, `ctrl+q` quit, `ctrl+f` find, `ctrl+b` toggleTree, `ctrl+p` palette (sidebar picker), `ctrl+n` newBuffer, `ctrl+o` suspend (moved off settings; bind settings to `ctrl+,`), `ctrl+\\` toggleTerminal. Set these `action` defaults: arrows and shift+arrows for cursor/select motions, `w`/`b` next/prev word, `f` jumpChar, `e` expandSelection, `i` selectWord, `l` selectLine, `d` deleteSelection, `y` yank, `c` change, `g` gotoPrefix, `ctrl+\\` toggleTerminal. Behavior pins: `newBuffer` opens a scratch tab; `globalSearch` opens the palette prefilled from tie's `internal/search`; `gotoPrefix` sets `m.pending` to `"g"` and the next key `d` dispatches `goToDefinition` / `o` dispatches `jumpBack`; `jumpBack` returns to the previously active editor position.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/app -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app config && git commit -m "feat: action-mode commands and default bindings"
```

---

### Task 5: LSP command additions

**Files:** Modify `internal/lsp/client.go`, `internal/lsp/protocol.go`, `internal/app/input.go`; Test `internal/lsp/extra_test.go`, `internal/app/lsp_extra_test.go`.

**Interfaces:**
- Consumes: `func (c *Client) call(method string, params any) (json.RawMessage, error)`, `func (c *Client) Symbols(path string) ([]Symbol, error)`, `lsp.Position`, `lsp.Edit` from Task 3's buffer equivalent converted with `RuneCol`.
- Produces: `func (c *Client) CodeActions(path string, pos Position, diagnostics json.RawMessage) ([]CodeAction, error)`; `func (c *Client) Rename(path string, pos Position, newName string) ([]buffer.Edit, error)`; `func (c *Client) WorkspaceSymbols(query string) ([]Symbol, error)`; `func (m *Model) applyWorkspaceEdits(path string, edits []buffer.Edit) tea.Cmd`. New commands `codeAction`, `renameSymbol`, `documentSymbols`, `workspaceSymbols`, `formatDocument`.

- [ ] **Step 1: Write the failing protocol tests**

Use the existing `newPair(t, results) (*Client, *fakeServer)` helper from `internal/lsp/client_test.go`; `fakeServer.got` is a channel of raw requests with a `Method` field.

```go
func TestCodeActionsRequest(t *testing.T) {
	c, s := newPair(t, map[string]string{"textDocument/codeAction": `[]`})
	if _, err := c.CodeActions("a.go", Position{Line: 0, Character: 2}, nil); err != nil { t.Fatal(err) }
	if got := <-s.got; got.Method != "textDocument/codeAction" { t.Fatalf("sent %q", got.Method) }
}

func TestRenameReturnsCurrentFileEdits(t *testing.T) {
	edits := `{"changes":{"file:///a.go":[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":3}},"newText":"renamed"}]}}`
	c, _ := newPair(t, map[string]string{"textDocument/rename": edits})
	got, err := c.Rename("a.go", Position{Line: 0, Character: 2}, "renamed")
	if err != nil { t.Fatal(err) }
	if len(got) != 1 || got[0].Text != "renamed" { t.Fatalf("got %+v", got) }
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/lsp -run 'TestCodeActions|TestRename' -v`
Expected: FAIL — methods undefined.

- [ ] **Step 3: Implement the LSP methods and app handlers**

Add `CodeAction` to `protocol.go` (at minimum `Title string`, `Edit json.RawMessage`) and the three client methods using `c.call`. Convert LSP line/character ranges to `buffer.Pos` with the existing `RuneCol` helper and return `[]buffer.Edit` for the active file only. Add app handlers that open a menu for code actions/symbols, a prompt for rename, and reuse tie's existing format-on-save path for `formatDocument`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/lsp ./internal/app -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/lsp internal/app && git commit -m "feat: LSP code actions, rename and symbols"
```

---

### Task 6: Mode indicator in the status bar

**Files:** Modify `internal/app/statusbar.go`; Test `internal/app/statusbar_test.go`.

**Interfaces:**
- Consumes: `app.Model.Mode` (Task 2), tie's `statusbar.Bar` and its segment assembly in `internal/app/statusbar.go`.
- Produces: no new exported API; the rendered status bar contains `EDIT` or `ACTION` plus any pending prefix.

- [ ] **Step 1: Write the failing test**

```go
func TestStatusBarShowsMode(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	if view := ansi.Strip(m.View()); !strings.Contains(view, "EDIT") { t.Fatal("missing EDIT indicator") }
	m.Update(key(tea.KeyEsc))
	if view := ansi.Strip(m.View()); !strings.Contains(view, "ACTION") { t.Fatal("missing ACTION indicator") }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/app -run TestStatusBarShowsMode -v`
Expected: FAIL — no indicator in the rendered view.

- [ ] **Step 3: Add the segment**

In `internal/app/statusbar.go`, add a leading segment rendered from `m.Mode.String()` and, when non-empty, `m.pending`. Keep all existing segments unchanged.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/app -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app && git commit -m "feat: show edit/action mode in status bar"
```

---

### Task 7: Terminal pane core

**Files:** Create `internal/terminal/pane.go`, `internal/terminal/keys.go`, `internal/terminal/keys_test.go`, `internal/terminal/pane_test.go`.

**Interfaces:**
- Consumes: `github.com/creack/pty`, `github.com/hinshun/vt10x`, bubbletea `tea.KeyMsg`.
- Produces: `type Pane struct{...}`; `func New(program, cwd string, cols, rows int) (*Pane, error)`; `func (p *Pane) Resize(cols, rows int)`; `func (p *Pane) Write(input []byte) error`; `func (p *Pane) Pump() error` (non-blocking); `func (p *Pane) View(height int) string`; `func (p *Pane) Scroll(lines int)`; `func (p *Pane) Scrollback() int`; `func (p *Pane) Keypad() bool`; `func (p *Pane) Alive() bool`; `func (p *Pane) Close()`; `func EncodeKey(msg tea.KeyMsg, applicationKeypad bool) []byte`.

- [ ] **Step 1: Write the failing pane tests**

Define a local `func key(t tea.KeyType, r ...rune) tea.KeyMsg { return tea.KeyMsg{Type: t, Runes: r} }` in `internal/terminal/keys_test.go` — the `app` package's helper is not visible here.

```go
func TestPaneRunsCommandAndShowsOutput(t *testing.T) {
	p, err := New("cat", t.TempDir(), 80, 10)
	if err != nil { t.Fatal(err) }
	defer p.Close()
	p.Write([]byte("hello\r\n"))
	for i := 0; i < 50; i++ { p.Pump(); time.Sleep(10 * time.Millisecond) }
	if !strings.Contains(ansi.Strip(p.View(10)), "hello") { t.Fatal("output missing") }
}

func TestScrollbackIsCapped(t *testing.T) {
	p, err := New("sh", t.TempDir(), 80, 10)
	if err != nil { t.Fatal(err) }
	defer p.Close()
	p.Write([]byte(strings.Repeat("line\n", 2500)))
	for i := 0; i < 100; i++ { p.Pump() }
	if p.Scrollback() > 2000 { t.Fatalf("scrollback %d", p.Scrollback()) }
}

func TestEncodeKey UsesApplicationKeypad(t *testing.T) {
	if got := EncodeKey(key(tea.KeyUp), false); string(got) != "\x1b[A" { t.Fatalf("%q", got) }
	if got := EncodeKey(key(tea.KeyUp), true); string(got) != "\x1bOA" { t.Fatalf("%q", got) }
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/terminal -v`
Expected: FAIL — package does not exist.

- [ ] **Step 3: Implement the pane**

Port `terminal.rs`: spawn the program in a PTY with `cwd`, pump the master non-blocking into the vt10x emulator, render the emulator grid to text with `View(height)`, keep a 2000-row scrollback ring, track application-keypad mode from emulator responses, and build `EncodeKey` as the ~45-line key→bytes table (SS3 arrows when keypad mode is on, CSI otherwise).

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/terminal -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/terminal && git commit -m "feat: terminal pane core"
```

---

### Task 8: Terminal pane integration

**Files:** Modify `internal/app/app.go`, `internal/app/input.go`, `internal/app/view.go`; Test `internal/app/terminal_test.go`.

**Interfaces:**
- Consumes: `terminal.Pane` and its methods from Task 7; `commands` map from Task 4.
- Produces: `app.Model.terminal *terminal.Pane`, `app.Model.terminalVisible bool`, `app.Model.terminalHeight int` (default 10, clamp `3..(height-2)/2`); command names `toggleTerminal`, `resizeTerminal`, `terminalScrollUp`, `terminalScrollDown`.

- [ ] **Step 1: Write the failing integration test**

```go
func TestToggleTerminalPreservesProcessAndScrollback(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc)) // action mode
	m.Update(key(tea.KeyCtrlBackslash))
	first := m.terminal
	if first == nil { t.Fatal("terminal did not open") }
	first.Write([]byte("echo keep\r\n"))
	for i := 0; i < 50; i++ { first.Pump(); time.Sleep(10 * time.Millisecond) }
	m.Update(key(tea.KeyCtrlBackslash))
	if m.terminalVisible { t.Fatal("terminal did not hide") }
	m.Update(key(tea.KeyCtrlBackslash))
	if m.terminal != first { t.Fatal("toggle replaced the pane") }
	if ansi.Strip(first.View(10)) == "" { t.Fatal("screen lost") }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/app -run TestToggleTerminal -v`
Expected: FAIL — no terminal field or command.

- [ ] **Step 3: Integrate the pane**

Add the fields to `app.Model` and initialize the pane lazily in `toggleTerminal` with the shell (`$SHELL` else `/bin/sh`) and cwd from the app root. Add the four commands to `commands`. In `Update`, pump the pane every message. In `view.go`, render the pane as the bottom region above the status bar with the configured height clamp. Forward printable keys and Enter to `terminal.Write(EncodeKey(msg, p.Keypad()))` while the pane is visible; handle PgUp/PgDn as scroll commands.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/app -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app && git commit -m "feat: integrate terminal pane into the app"
```

---

### Task 9: Suspend to shell

**Files:** Modify `internal/app/app.go`, `internal/app/input.go`; Test `internal/app/suspend_test.go`.

**Interfaces:**
- Consumes: `commands` map (Task 4).
- Produces: `app.Model.suspendFn func()` (default sends SIGTSTP to self); `func (m *Model) suspend() tea.Cmd`; command `suspend`.

- [ ] **Step 1: Write the failing test**

```go
func TestSuspendCallsHook(t *testing.T) {
	m, _, _ := setup(t)
	called := false
	m.suspendFn = func() { called = true }
	m.Update(key(tea.KeyCtrlO))
	if !called { t.Fatal("suspend hook not called") }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/app -run TestSuspend -v`
Expected: FAIL — no suspend command.

- [ ] **Step 3: Implement suspend**

Implement `m.suspend()` to disable kitty/paste/mouse sequences and restore the terminal, call `m.suspendFn` (default `syscall.Kill(os.Getpid(), syscall.SIGTSTP)`), then reinitialize the terminal and re-seed its size on resume. Wire `suspend` into the `commands` map and the `ctrl+o` global binding from Task 4.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/app -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app && git commit -m "feat: suspend to shell with testable hook"
```

---

### Task 10: Kitty keys, bracketed paste and config path

**Files:** Modify `cmd/platypus/main.go`, `config/config.go`, `internal/app/app.go`; Test `cmd/platypus/main_test.go`, `config/config_test.go`.

**Interfaces:**
- Consumes: `config.Load(userDir string) (*Config, error)`, `config.UserDir()`, `tea.NewProgram`.
- Produces: `PLATYPUS_CONFIG` override honoured by `config.UserDir()`; kitty keyboard push `CSI >9u` on start and pop `CSI <u` on exit; `app.Model.keyDebug bool` toggled by `PLATYPUS_KEYDEBUG` and shown in the status bar.

- [ ] **Step 1: Write the failing tests**

```go
func TestConfigOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PLATYPUS_CONFIG", dir)
	if got := config.UserDir(); got != dir { t.Fatalf("got %q", got) }
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./config -run TestConfigOverride -v`
Expected: FAIL — override ignored.

- [ ] **Step 3: Implement startup protocol and override**

In `config.UserDir()`, return `PLATYPUS_CONFIG` when set. In `cmd/platypus/main.go`, write `\x1b[>9u` (kitty flags 1+8: disambiguate + report all keys) after entering the alt screen and `\x1b[<u` on exit; keep `tea.WithAltScreen()` and mouse options. In `app.Model`, read `PLATYPUS_KEYDEBUG` and echo the raw key into the status bar when set. Keep bracketed paste from bubbletea's existing input handling.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./config ./cmd/platypus ./internal/app -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cmd config internal/app && git commit -m "feat: kitty keyboard, key debug and config override"
```

---

### Task 11: Documentation and full verification

**Files:** Modify `README.md`, `FEASIBILITY.md` (mark the spike closed), `docs/superpowers/specs/2026-12-06-platypus-go-port-design.md` (status).

**Interfaces:**
- Consumes: all previous tasks.
- Produces: a README that documents build/run, modes, the day-1 feature list, and the GPL-3.0 inheritance.

- [ ] **Step 1: Update docs**

Write the README sections: build (`go build ./cmd/platypus`), run, keymap defaults, Edit/Action modes, config path and env vars, terminal pane, and license. Set the spec's status to "implemented, M1–M5 complete" and add a short note to `FEASIBILITY.md` linking this plan.

- [ ] **Step 2: Run the full check**

Run: `go test ./...`
Expected: PASS with no skipped packages.

- [ ] **Step 3: Commit**

```bash
git add . && git commit -m "docs: platypus Go port README and final verification"
```

---

## Self-Review

After writing this plan, check it against the spec: every spec section has a task (mode model → 2/4, selection ops → 3, rendering → 6/8, config → 10, LSP → 5, terminal → 7/8/9, input protocol → 10, testing → each task, milestones → 1/2/4/8/11). All five Review Focus inputs have a pinned test. Type names are consistent across interfaces (`Mode`, `Keymap.Action`, `buffer.Edit`, `terminal.Pane`, `actionKey`). Fix any drift inline.

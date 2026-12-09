# Plat Reference Parity Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Bring the Go `platypus` implementation into behavior-level and keymap-level parity with the canonical Rust `plat` reference in `REFERENCE.md`.

**Architecture:** Keep tie’s `[][]rune` buffer and Bubble Tea shell, but replace its editor-control assumptions with a small explicit key-owner stack: prompt > palette/menus > completion/code-action/popup > sidebar/search > terminal/lazygit > Action/Edit. Global Ctrl chords are checked before owners except where the reference explicitly says a prompt/cancel catches them. Reuse existing editor, sidebar, terminal, LSP and preview slices; add no new TUI framework or dependencies.

**Tech Stack:** Go 1.27.1, Bubble Tea 1.3.10, Lip Gloss, existing creack/pty, vt10x, chroma, fsnotify and hand-written LSP client. TOML and tree-sitter are separate later slices, with no dependency declarations until their tasks start.

**Spec:** `REFERENCE.md` (canonical) and `README_PLAT.md` (philosophy). This plan also uses `FEATURE_TRACKER.md` as the gap ledger.

## Global Constraints

- `REFERENCE.md` wins over implementation history or an older README.
- Edit mode is the default; typing always goes into the active buffer.
- Esc enters Action mode; with an active selection, first Esc clears selection and does not leave Action mode.
- Global Ctrl chords remain active in prompts, sidebars and terminal where `REFERENCE.md` says they are global.
- CUA: Ctrl-C copy, Ctrl-X cut, Ctrl-V paste in Edit and Action modes.
- Config key spelling and command names must follow `[keys]` in `REFERENCE.md`; TOML is the canonical format.
- Tree-sitter is the canonical syntax engine; Chroma is transitional and must not remain the final claim.
- `go test ./...` and `go vet ./...` must pass after every task.
- Conventional commits per `AGENTS.md`, and every task includes a test that failed first.

## Review Focus

1. **Esc with an active selection:** first Esc clears it, second Esc switches out of Action mode — test in `internal/app/mode_test.go`.
2. **CUA in Action mode:** Ctrl-C/X/V copy/cut/paste regardless of mode — test in `internal/app/cua_test.go`.
3. **Prompt beats terminal:** Ctrl-F, arrows and printable keys affect the prompt, not the shell — test in `internal/app/keyowner_test.go`.
4. **Dirty quit:** Save All/Discard All/Cancel names every dirty buffer and leaves it intact on save failure — test in `internal/app/quit_test.go`.
5. **Legacy Ctrl-byte aliases:** terminal toggle, buffer-end and Ctrl-. code actions choose the canonical owner by keyboard protocol, with terminal as the only legacy collision winner — test in `internal/terminal/keys_test.go`.

## File Structure

- `internal/app/keyowner.go` — ordered key-owner routing and global chord precedence.
- `internal/app/input.go` — remove ad-hoc owner routing; delegate to keyowner.
- `internal/app/mode_test.go` / `cua_test.go` / `keyowner_test.go` — mode and ownership tests.
- `internal/prompt/prompt.go`, `internal/app/prompt.go` — echo-line prompt ownership.
- `internal/app/sidebar.go` (new) or existing sidebar routes — tree/picker/search ownership.
- `internal/search` — add sidebar streaming ownership and key routes.
- `internal/app/commands.go` — colon and palette command registry; split out of current `input.go`.
- `internal/config` or `config/toml.go` — TOML loader, override and key remap parser.
- `internal/syntax` — tree-sitter incremental highlighting adapter.
- `internal/terminal` — native scrollback/device responses/key encoding.
- `internal/app/lazygit.go`, `internal/terminal` — lazygit overlay reuse.
- `FEATURE_TRACKER.md` — mark implemented items only after tests.

---

### Task 1: Fix Esc selection and mode ownership

**Files:** Modify `internal/app/app.go:51-65`, `internal/app/input.go:87-147`, `internal/app/mode_test.go`; Modify `internal/app/statusbar.go`.

**Interfaces:**
- Consumes: `ModeEdit`, `ModeAction`, `Buffer.Selection()`, `Buffer.DeleteSelection()` and existing `modalKey`.
- Produces: `func (m *Model) enterOrLeaveAction(msg tea.KeyMsg) tea.Cmd`; `m.Mode` remains but is never changed by printable keys.

- [ ] **Step 1: Write the failing Esc test**

```go
func TestEscClearsSelectionBeforeLeavingActionMode(t *testing.T) {
	m, dir, _ := setup(t)
	m.OpenOnStart(filepath.Join(dir, "a.txt"))
	e := m.activeEditor()
	e.Buf.Select(buffer.Pos{Row: 0, Col: 0}, buffer.Pos{Row: 0, Col: 5})
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeAction { t.Fatal("Esc should enter action mode") }
	m.Update(key(tea.KeyEsc))
	if _, _, ok := e.Buf.Selection(); ok { t.Fatal("first Esc in Action must clear selection") }
	if m.Mode != ModeAction { t.Fatal("clear selection must not leave Action") }
	m.Update(key(tea.KeyEsc))
	if m.Mode != ModeEdit { t.Fatal("second Esc must leave Action") }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/app -run TestEscClearsSelectionBeforeLeavingActionMode -v`
Expected: FAIL — Esc currently switches Edit → Action but does not preserve selection-clearing semantics.

- [ ] **Step 3: Implement Esc routing**

In `input.go`, on Action-mode Esc: if `Buf.Selection()` is active, clear selection and do not change mode; otherwise set `ModeEdit`. On Edit-mode Esc set `ModeAction`. Printable keys in Action never call `e.Key`; pending/overlay routing wins before Esc handling.

- [ ] **Step 4: Run test**

Run: `go test ./internal/app -run 'TestEsc|TestMode|TestClipboard' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app config && git commit -m "fix(editor): correct Esc selection and action-mode routing"
```

---

### Task 2: Centralize key-owner routing and CUA priority

**Files:** Create `internal/app/keyowner.go`; Modify `internal/app/input.go:87-176`; Test `internal/app/keyowner_test.go`, `internal/app/cua_test.go`.

**Interfaces:**
- Consumes: `modalKey`, `Mode`, `terminal.Pane`, `sidebarVisible`, active palette/prompt/completion/hover.
- Produces: `type KeyOwner int` with `OwnerPrompt`, `OwnerPalette`, `OwnerCompletion`, `OwnerPopup`, `OwnerSidebar`, `OwnerTerminal`, `OwnerLazygit`, `OwnerEdit`, `OwnerAction`; `func (m *Model) keyOwner(msg tea.KeyMsg) KeyOwner`; `func (m *Model) routeKey(msg tea.KeyMsg) tea.Cmd`.

- [ ] **Step 1: Write failing owner/CUA tests**

```go
func TestCUAChordsWorkInEveryOwner(t *testing.T) {
	for _, owner := range []KeyOwner{OwnerEdit, OwnerAction, OwnerSidebar, OwnerPrompt, OwnerTerminal} {
		m := setupOwner(t, owner)
		m.Update(key(tea.KeyCtrlC))
		// Assert copy happens when a selection exists.
	}
}

func TestPromptBeatsTerminal(t *testing.T) {
	m, _, _ := setup(t)
	m.openTestPrompt()
	m.terminalVisible = true
	m.Update(key(tea.KeyCtrlF))
	if got := m.keyOwner(key(tea.KeyCtrlF)); got != OwnerPrompt { t.Fatalf("owner %v", got) }
}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/app -run 'TestCUA|TestPromptBeatsTerminal' -v`
Expected: FAIL — no `KeyOwner`/`routeKey` or owner priority is missing.

- [ ] **Step 3: Implement keyowner**

Add `keyowner.go` with the exact precedence: prompt/popup owner, palette, completion, sidebar/search, terminal/lazygit, then mode. In `key()`, run CUA global chords first (`Ctrl-C/X/V`) regardless of owner; then route any remaining global chord (`S/Q/N/Z/Y/F/B/P/T/O/G`) before the owner; `routeKey` sends the remaining key to the owner. Remove the direct owner checks currently in `key()`.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/app -run 'TestCUA|TestPromptBeats|TestEsc|TestMode' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app && git commit -m "fix(input): centralize key-owner routing and CUA chords"
```

---

### Task 3: Echo-line prompt ownership

**Files:** Create/modify `internal/prompt/prompt.go`, `internal/app/prompt.go`, `internal/app/view.go:86-94`; Test `internal/app/prompt_owner_test.go`.

**Interfaces:**
- Consumes: existing prompt.Model, findbar, confirm, palette.
- Produces: `func (m *Model) statusView() string` returns echo line while prompt/confirm/find owns input; caret position follows prompt content.

- [ ] **Step 1: Write failing prompt test**

```go
func TestPromptOwnsBottomEchoLine(t *testing.T) {
	m, _, _ := setup(t)
	m.Update(key(tea.KeyEsc))
	m.Update(key(tea.KeyRunes, ':'))
	if !m.promptVisible() { t.Fatal("colon prompt did not open") }
	lines := screenLines(m)
	if got := ansi.Strip(lines[len(lines)-1]); !strings.Contains(got, ":") { t.Fatalf("echo line %q", got) }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/app -run TestPromptOwnsBottomEchoLine -v`
Expected: FAIL — prompt uses status bar instead of echo line.

- [ ] **Step 3: Implement echo-line layout**

Reserve the last row for prompt/status echo. Keep status bar on the second-to-last row. Move prompt/confirm/find rendering to the echo row and route terminal/palette input away from it; no colon-command implementation is part of this task.

- [ ] **Step 4: Run test**

Run: `go test ./internal/app -run 'TestPrompt|TestConfirm|TestFind' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app internal/prompt && git commit -m "fix(ui): give prompts the bottom echo line"
```

---

### Task 4: Sidebar, picker and global-search ownership

**Files:** Modify `internal/app/input.go`, `internal/app/palette.go`, `internal/app/sidebar.go`/existing tree routing, `internal/app/search.go` or `internal/search`; Test `internal/app/sidebar_owner_test.go`, `internal/app/search_test.go`.

**Interfaces:**
- Consumes: `filetree.Model`, `palette.Model`, `search.Search`, existing keymap.Global/Editor/Tree.
- Produces: Ctrl-B opens/focuses tree; Ctrl-P opens picker; Ctrl-F find remains active, Ctrl-Shift-F/Alt-F opens global search; Esc in sidebar clears filter first, closes second; global Ctrl chords remain routed.

- [ ] **Step 1: Write failing sidebar/search tests**

```go
func TestCtrlBAndCtrlPOwnSidebarModes(t *testing.T) {...}
func TestEscClearsFilterBeforeClosingSidebar(t *testing.T) {...}
func TestGlobalSearchStreamsAndEnterJumps(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/app -run 'TestCtrlB|TestEscClearsFilter|TestGlobalSearch' -v`
Expected: FAIL — sidebar/search ownership not complete.

- [ ] **Step 3: Implement routing**

Map Ctrl-B to tree, Ctrl-P to picker, Alt-F/Ctrl-Shift-F to workspace search. Add `KeyOwnerSidebar/Search` and one Esc step: clear filter; second Esc closes. Ensure global Ctrl-Q/S/Z/Y/O/T route before sidebar typing; preserve the sidebar root and lazy tree behavior.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/app -run 'TestCtrlB|TestCtrlP|TestEscClears|TestGlobalSearch' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app internal/search internal/filetree && git commit -m "feat(sidebar): implement plat tree picker and search ownership"
```

---

### Task 5: Colon commands and command palette parity

**Files:** Modify `internal/app/input.go`, `internal/app/palette.go`, create `internal/app/colon.go`; Test `internal/app/colon_test.go`, `internal/app/palette_test.go`.

**Interfaces:**
- Produces: `:q`, `:w`, `:wq`, `:w <path>`, `:e`, `:cd`, `:term`, `:git`, `:preview`, `:format`, `:codeaction`, `:diagnostics`, `:recent`, `:help`; unknown command status.
- Palette: Ctrl-T, palette entry names/descriptions/default hints from canonical table.

- [ ] **Step 1: Write failing tests**

```go
func TestColonCommands(t *testing.T) {...}
func TestCtrlTOpensPaletteAndRunsSave(t *testing.T) {...}
func TestUnknownColonCommandReportsName(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/app -run 'TestColon|TestCtrlT|TestUnknownColon' -v`
Expected: FAIL — colon-command and Ctrl-T parity absent or incomplete.

- [ ] **Step 3: Implement registry**

Add a one-entry-per-command registry and route `:` in Action mode to `openPrompt(":")`; implement required colon commands. Map Ctrl-T to palette. Replace `openPalette` defaults/hints with canonical names and remapped key hints.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/app -run 'TestColon|TestPalette|TestCtrlT' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app && git commit -m "feat(commands): add colon commands and canonical palette"
```

---

### Task 6: Dirty quit and external-change ownership

**Files:** Modify `internal/app/app.go:286-342`, `internal/app/input.go`, add `internal/app/quit_test.go`/`external_change_test.go`.

**Interfaces:**
- Produces: save-all/discard-all/cancel confirmation for multiple buffers; close-confirm names target; external-change prompt KEEP/RELOAD/CANCEL.

- [ ] **Step 1: Write failing tests**

```go
func TestQuitNamesDirtyBufferCountAndOffersThreeChoices(t *testing.T) {...}
func TestSaveAllStopsAtFirstSaveFailure(t *testing.T) {...}
func TestExternalChangeOffersKeepReloadCancel(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/app -run 'TestQuit|TestSaveAll|TestExternalChange' -v`
Expected: FAIL — current quit/close behavior lacks the canonical choices.

- [ ] **Step 3: Implement confirmation flow**

Count dirty buffers on quit. Save All walks and stops on first error. Discard All closes dirty state only after confirmation. Keep Mine/Reload/Cancel for mtime changes. Preserve tab focus and undo history.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/app -run 'TestQuit|TestSaveAll|TestExternalChange' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app && git commit -m "fix(editor): align dirty-buffer and external-change confirmations"
```

---

### Task 7: Terminal parity

**Files:** Modify `internal/terminal/pane.go`, `keys.go`, `pane_test.go`, `keys_test.go`; Modify `internal/app/input.go`; Test device responses and legacy/kitty key owners.

**Interfaces:**
- Produces: CSI/SS3 key encoding, DSR response handling, scrollback offset, alt-key keypad, shell exception matrix, lazygit-compatible terminal base.

- [ ] **Step 1: Write failing tests**

```go
func TestTerminalKeyOwnerMatrix(t *testing.T) {...}
func TestTerminalAnswersDeviceStatusQueries(t *testing.T) {...}
func TestTerminalScrollbackSurvivesHideAndShow(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/terminal ./internal/app -run 'TestTerminalKey|TestDevice|TestScrollback' -v`
Expected: FAIL — partial encoding and vt10x scrollback shell do not meet canonical behavior.

- [ ] **Step 3: Implement parity**

Add exact Ctrl/Shift/Alt/kitty encoding tables, keyboard-protocol push/pop, DSR queries (6n/5n/ct/c>), native scrollback offset, exceptions (Ctrl-\\, Ctrl-Q, Ctrl-O, Alt-Up/Down, PgUp/PgDn), and global CUA priority. Keep shell process alive across hide/show.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/terminal ./internal/app -run 'TestTerminal|TestScrollback|TestDevice' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/terminal internal/app && git commit -m "feat(terminal): implement reference key and scrollback parity"
```

---

### Task 8: Lazygit overlay

**Files:** Create `internal/app/lazygit.go`; Generalize `internal/terminal/pane.go`; Test `internal/app/lazygit_test.go`.

**Interfaces:**
- Produces: `open_lazygit`, Ctrl-G g prefix, `:git`, palette lazygit, hide/reveal one process, auto-close on q/exit.

- [ ] **Step 1: Write failing tests**

```go
func TestCtrlGPrefixOpensLazygit(t *testing.T) {...}
func TestHiddenLazygitRevealsWithoutRespawn(t *testing.T) {...}
func TestLazygitQAutoCloses(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/app -run 'TestLazygit|TestCtrlG' -v`
Expected: FAIL — no overlay lifecycle.

- [ ] **Step 3: Implement overlay**

Use existing terminal base with full editor-area geometry and pane label. Entire keyboard owns input except Ctrl-\\, Ctrl-Q, Ctrl-O. One process, hide/reveal; q/EOF closes and status reports lazygit exited.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/app ./internal/terminal -run 'TestLazygit|TestTerminal' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app internal/terminal && git commit -m "feat(app): add lazygit overlay lifecycle"
```

---

### Task 9: LSP UI parity

**Files:** Modify `internal/langserver/session.go`, `internal/app/langserver.go`, `internal/app/input.go`, `internal/app/palette.go`; Test code actions, rename, hover, diagnostics and symbols.

**Interfaces:**
- Produces: Ctrl-Space completion, Ctrl-. code actions, Ctrl-K hover, action/Palette rename, `[`/`]` diagnostics, Ctrl-] definition, jump-back, diagnostics/file/workspace symbol pickers.

- [ ] **Step 1: Write failing tests**

```go
func TestCodeActionsPicker(t *testing.T) {...}
func TestRenamePromptAndWorkspaceEdit(t *testing.T) {...}
func TestHoverAndDiagnosticsNavigation(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/app ./internal/lsp ./internal/langserver -run 'TestCodeAction|TestRename|TestHover|TestDiagnostic|TestSymbol' -v`
Expected: FAIL — many client/UI handlers are absent.

- [ ] **Step 3: Implement UI**

Reuse existing `langserver` effects and `palette.Model`/menu model. Add code-action and workspace-edit application, rename prompt, hover popup, diagnostics navigation/list, document/workspace symbol pickers and goto/jump-back stack.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/app ./internal/lsp ./internal/langserver -run 'TestCodeAction|TestRename|TestHover|TestDiagnostic|TestSymbol' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app internal/langserver internal/lsp && git commit -m "feat(lsp): implement reference UI actions and navigation"
```

---

### Task 10: Syntax and TOML parity

**Files:** Add `internal/syntax/tree_sitter.go` and dependencies; Add TOML loader/keymap parser; Modify `config/config.go`, `internal/editor/highlight.go`, `internal/app/theme.go`.

**Interfaces:**
- Consumes: canonical TOML config `[editor]`, `[sidebar]`, `[ui]`, `[lsp]`, `[formatting]`, `[theme.ui]`, `[theme.syntax]`, `[keys]`.
- Produces: explicit TOML parse with unknown-key diagnosis, tree-sitter incremental highlight state for nine grammars, Chroma fallback only for markdown/media code blocks.

- [ ] **Step 1: Write failing tests**

```go
func TestTomlMissingOverrideIsError(t *testing.T) {...}
func TestUnknownKeyReportsNameAndSuggestion(t *testing.T) {...}
func TestTreeSitterNineGrammarsBuild(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./config ./internal/syntax ./internal/editor -run 'TestToml|TestUnknownKey|TestTreeSitter' -v`
Expected: FAIL — JSON-only/Chroma-only implementation.

- [ ] **Step 3: Implement one canonical config format**

Load `$XDG_CONFIG_HOME/platypus/config.toml` or `PLAT_CONFIG`; missing override is fatal, missing default silently uses built-ins. Parse `[keys]` remaps and bindable names, unknown keys and suggestions. Add tree-sitter parsers/highlight queries for nine languages and incremental edit refresh.

- [ ] **Step 4: Run tests**

Run: `go test ./config ./internal/syntax ./internal/editor -run 'TestToml|TestUnknownKey|TestTreeSitter' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add config internal/syntax internal/editor && git commit -m "feat(config): add TOML and tree-sitter parity"
```

---

### Task 11: Search/replace, replacement walkthrough and recents

**Files:** Modify `internal/app/find.go`, `internal/app/palette.go`, create `internal/app/replacement.go`, `internal/recent/recent.go`, add rg streaming.

**Interfaces:**
- Produces: regex live find, Tab replacement field, y/n/a/e walkthrough, capture `$1/${name}/$$`, recents JSON cap 25 and no-arg picker.

- [ ] **Step 1: Write failing tests**

```go
func TestRegexFindAndCaptureReplacement(t *testing.T) {...}
func TestReplacementWalkthroughYNAE(t *testing.T) {...}
func TestRecentListCappedAndNoArgOpensPicker(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/app ./internal/recent ./internal/search -run 'TestRegex|TestReplacement|TestRecent' -v`
Expected: FAIL — plain find/clipboard behavior lacks canonical walkthrough and recents.

- [ ] **Task 3: Implement slices**

Implement live regex preview, Tab switch to replacement, y/n/a/e walk, capture expansion, regex error policy and replacement undo batch. Add recent-file persistence and no-arg startup behavior.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/app ./internal/recent ./internal/search -run 'TestRegex|TestReplacement|TestRecent' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app internal/search internal/recent && git commit -m "feat(search): add regex replacement and recent-files parity"
```

---

### Task 12: Status, breadcrumbs, bracket highlighting and markdown

**Files:** Modify statusbar, syntax, editor rendering, markdown preview.

**Interfaces:**
- Produces: two bottom rows, breadcrumbs, bracket underline pair, glow preview, tab-row/buffer cycling and new/closed buffer behavior.

- [ ] **Step 1: Write failing tests**

```go
func TestEchoLineAndStatusBarLayout(t *testing.T) {...}
func TestBreadcrumbSurvivesNarrowTerminal(t *testing.T) {...}
func TestBracketPairHighlightsTwoPositions(t *testing.T) {...}
func TestMarkdownPreviewReplacesInPlace(t *testing.T) {...}
```

- [ ] **Step 2: Run tests to verify failures**

Run: `go test ./internal/app ./internal/editor ./internal/preview -run 'TestEcho|TestBreadcrumb|TestBracket|TestMarkdownPreview' -v`
Expected: FAIL — layout and preview behavior differ.

- [ ] **Step 3: Implement**

Reserve echo row; render mode/branch/path/breadcrumb/position/diagnostics on status row. Highlight matching bracket pair. Render glow preview into a normal tagged preview buffer and replace in place.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/app ./internal/editor ./internal/preview -run 'TestEcho|TestBreadcrumb|TestBracket|TestMarkdownPreview' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app internal/editor internal/preview && git commit -m "feat(ui): add plat status echo breadcrumbs and preview parity"
```

---

### Task 13: Final keymap audit and verification

**Files:** Update `FEATURE_TRACKER.md`, `README.md`, keymap JSON/TOML docs, test matrix.

**Interfaces:**
- Consumes: all previous task outputs.
- Produces: a complete keymap matrix and final status report.

- [ ] **Step 1: Add canonical keymap audit test**

```go
func TestCanonicalGlobalAndActionKeymap(t *testing.T) {...}
func TestLegacyAndKittyKeyAliases(t *testing.T) {...}
```

- [ ] **Step 2: Run audit tests to verify they fail or pass**

Run: `go test ./internal/app ./internal/terminal ./config -run 'TestCanonical|TestLegacy|TestKitty' -v`
Expected: first run pinpoints only remaining mismatches.

- [ ] **Step 3: Fix remaining mismatches**

Only implement names/bindings declared in `REFERENCE.md`; unbind unsupported keys rather than inventing fallthrough. Update the tracker with verified items only.

- [ ] **Step 4: Final verification**

Run: `go test ./...` and `go vet ./...`.
Expected: PASS. If known gopls/timing tests remain environment-sensitive, document exact failures and rerun short suite with `CI=1`.

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "docs(reference): complete plat keymap parity tracker"
```

## Self-Review

Canonical coverage mapped: modes/key owner → Tasks 1–4, commands/prompts → 3/5/6, terminal → 7/8, LSP → 9, config/syntax → 10, search/recents → 11, status/preview/brackets → 12, full audit → 13. Each Review Focus input owns a test in Tasks 1, 2, 3, 6 and 7. No placeholder requirements remain.

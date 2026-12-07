# platypus (Go port) — design spec

Date: 2026-12-06
Status: design approved; implementation not yet authorized
Related: `FEASIBILITY.md` (feasibility spike), `abuss/platypus` `PLAN.md`, `haris-rancevas/tie` `internal/app/input.go`

## 1. Context and goals

Port the editing *product* of `abuss/platypus` (a Rust terminal editor) to Go. The
defining property is **edit mode is home**: typing always goes into the buffer; Esc enters
a slim action mode for moving, selecting and acting on ranges. No vim grammar, arrow-key
movement, selection-first.

Outcome agreed in brainstorming:

- **Purpose:** a daily-driver editor, working fast. Fidelity may flex where it costs time.
- **Base:** fork `haris-rancevas/tie`'s Go code, rename the module, replace its input layer.
  GPL-3.0 is accepted and carries over.
- **Day-1 bar:** near tie parity — editing and navigation, LSP basics, embedded terminal,
  git gutter, previews and settings UI.

Success criteria for this spec: a Go binary you can daily-drive with platypus's mode model
and selection-first editing, with tie's chrome and LSP intact.

### Non-goals (explicit fidelity cuts)

- Rope / whole-document char offsets. Keep rune-per-line + `Pos{Row,Col}`.
- TOML config in v1. Keep tie's JSON; TOML can be added later to reuse platypus config files.
- Exact 75-command key parity on day 1. Core commands first; remaining added in M2/M3.
- Reimplementing tie's renderer. Extend it.

## 2. Decisions

| Decision | Choice | Why |
|---|---|---|
| Project/module/binary name | `platypus` | User correction — the project is platypus, not `plat` |
| Substrate | Fork tie, rewrite imports | Fastest path to near parity; GPL-3.0 accepted |
| Mode implementation | Gate on tie's existing `modalKey` owner chain | tie already routes keys through owners; no new dispatcher |
| Text storage | Keep tie's `[][]rune` + `Pos` | Avoids the largest mechanical cost; LSP already uses `Pos` |
| Rendering | Extend tie's bubbletea/lipgloss views | No 4.8k-line renderer port |
| Syntax highlighting | Keep tie's chroma in v1 | go-tree-sitter upgrade is optional, not day-1 |
| Config format | JSON | Faster; TOML is a later add |
| License | GPL-3.0 (inherited from tie) | Approved with the fork decision |

## 3. Architecture and component boundaries

Fork tie into this workspace. Rename module `tie` → `platypus` and rewrite all `tie/...`
imports mechanically. Rename the binary to `platypus`. Keep tie's bubbletea `Model`/`Update`
loop as the application shell.

Mode state is two fields on `app.Model` (`Mode` enum + `pending` key/prefix) — no new
package for a two-value enum.

| Area | Treatment |
|---|---|
| `internal/buffer`, `internal/editor` | Extend with selection-first operations |
| `internal/app/input.go` | Add Edit/Action gate at the top of `modalKey`; extend `commands` map |
| `internal/app/statusbar.go`, `segments.go` | Add EDIT/ACTION indicator and pending-prefix state |
| `config/keymap.json`, `config/settings.json` | Add `edit`/`action`/`global` key sections and mode display settings |
| `internal/lsp`, `internal/langserver` | Add handlers for code actions, rename, symbols, format-document |
| `internal/terminal` (new) | Port of platypus `terminal.rs`: PTY, vt10x emulator, scrollback, key table |
| Everything else in tie | Unchanged: palette, filetree, tabs, settings, theme, git, watch, markdown, media, menu, findbar, completion, snippet, confirm, toast, pointer, ui, update, config |

## 4. Mode model and key dispatch

States: `edit` (default) and `action`. Transitions: Esc toggles edit → action; Esc in
action returns to edit; any command that opens an overlay (palette, prompt, completion,
menu, confirm, terminal) delegates to that owner and preserves the underlying mode.

Dispatch order in `app.Model.key`:

1. Mode gate: if `edit` and the key is printable (not a bound global chord, not Esc),
   forward it to the active editor as text input.
2. Existing owner chain from tie's `modalKey`: completion → snippet → confirm → menu →
   palette → prompt → terminal → focused view.
3. Global chord lookup (Ctrl-S, Ctrl-Q, Ctrl-F, …) against the `global` keymap section.
4. In `action` mode only: lookup the key in the `action` keymap and dispatch a command.

This is one guard on the existing chain, not a new dispatcher.

### Keymap structure

`config/keymap.json` gains `edit`, `action` and `global` maps. Defaults come from
platypus's README: Ctrl-S save, Ctrl-Q quit, Ctrl-Z/Ctrl-Y undo/redo, Ctrl-F find,
Ctrl-B/Ctrl-P sidebar, Ctrl-N new buffer, Ctrl-O suspend, Ctrl-\ toggle terminal,
Esc mode switch. `edit` contains only chords that must interrupt typing; `action`
contains the motion/selection/command bindings.

## 5. Commands

Already in tie and reused: `save`, `quit`, `find`, `copy`, `cut`, `paste`, `hover`,
`complete`, `goToDefinition`, `nextDiagnostic`, `toggleComment`, `palette`,
`togglePreview`, `closeTab`, `nextTab`, `settings`, `showDiff`.

New handlers to add:

- Mode: `enterActionMode`, `enterEditMode`, `toggleMode`.
- Motions: word/line jumps, char jump, goto-prefix (`g` then `d`/`o`), match-bracket.
- Selection: text objects (quotes/parens/word), select-line, expand-line, yank,
  paste-after/before, change, delete-selection.
- LSP: code actions, rename, document symbols, workspace symbols, format-document.
- Navigation: global search (`rg`), recent files (reuse palette), diagnostic navigation.
- Terminal: toggle pane, resize pane, scrollback, suspend-to-shell, key forwarding.

Deferred beyond day 1: external formatters, lazygit full-screen overlay, markdown preview
buffers generated inside the editor (tie's in-place preview is sufficient).

## 6. Data model and editing operations

Keep tie's `Buffer` (`Lines [][]rune`, `Cursor`/`Anchor Pos`, `HasSel`, op-based undo/redo).
Implement platypus's selection-first operations as methods on `Buffer` and thin commands
in `editor.Model`. Do not introduce a rope or a character-offset translation layer.

- Selections stay `Pos`-based; LSP diagnostics, highlight spans and search matches in tie
  already use `Pos`, so no coordinate conversion is needed.
- Undo/redo reuses tie's `op` log; each selection-first command produces one undo step.
- Text objects and char jumps operate on rune slices with the same `Clamp` semantics as
  existing motions.
- Line endings: reuse tie's CRLF support.

## 7. Rendering and chrome

- Status bar: add `EDIT`/`ACTION` label and pending-prefix display; place it near the
  existing mode-independent segments.
- Editor: tie's gutter, problem markers and selection rendering are reused; selection-first
  ops change which range is selected, not how it is drawn.
- Terminal pane: bottom region above the status bar, with tie's existing resize handle
  infrastructure for the drag affordance.

## 8. Config

- Path: `~/.config/platypus/config.json`; `PLATYPUS_CONFIG` overrides it.
- `PLATYPUS_KEYDEBUG=1` echoes each raw key event in the status bar.
- Bracketed paste via bubbletea; mouse capture follows a config flag (native click-drag
  selection when disabled).
- Keymap defaults from platypus README, in `edit`/`action`/`global` sections.

## 9. LSP

tie's client already provides diagnostics, completion, hover, goto-definition and
format-on-save. Add request handlers through its existing pending-request map for code
actions, rename, document/workspace symbols and explicit format-document. Keep tie's
language server configuration and install flow unchanged.

## 10. Terminal pane and suspend

Port platypus `terminal.rs` into `internal/terminal`:

- PTY via `creack/pty` (already in `go.mod`); terminal emulation via `hinshun/vt10x`
  (already in `go.mod`). Both are declared but unused in tie today.
- Pane state: process, emulator grid, height, visible flag, exited flag, scrollback ring
  capped at 2000 rows, application-keypad mode.
- `Ctrl-\` toggles visibility without killing the process or losing scroll position.
- `PgUp/PgDn` page through scrollback; typing snaps back to live output.
- Key→bytes encoding table (~45 lines) for arrows and application-keypad mode.
- Suspend-to-shell restores the terminal, sends SIGTSTP to self, then reinitializes on
  resume and re-seeds the screen size.

## 11. Input protocol

Enable kitty keyboard enhancements at startup (disambiguate escape codes + report all
keys) using bubbletea's keyboard support; graceful on terminals that ignore the sequence.
This preserves platypus's Shift+Ctrl disambiguation and Cmd-key detection on macOS. Bracketed
paste and mouse capture are wired as in section 8.

## 12. Testing

One runnable check: `go test ./...`.

Drive-based tests using tie's existing `drive` helper:

1. Mode gate — Esc toggles; printable keys insert only in edit mode; an action-mode key
   dispatches instead of inserting.
2. Selection-first ops — text object selects the expected range; one undo restores it.
3. Command mapping — save and quit chords work in both modes as specified.
4. Terminal smoke — spawn a shell, write a command, assert the rendered screen contains
   the output; verify scrollback clamp.

Port platypus's four integration-test scenarios conceptually (`app`, `flow`, `lsp_flow`,
`symbols`) only where tie's existing tests do not already cover them.

## 13. Milestones and effort

| Milestone | Content | Estimate |
|---|---|---|
| M1 | Fork, module rename, mode gate, save/quit, one editable file | days |
| M2 | Selection-first ops and core command parity; mode-gate + op tests | 1–2 weeks |
| M3 | tie chrome and LSP command wiring; palette/filetree/diagnostics | 1–2 weeks |
| M4 | Terminal pane, key encoding, suspend; terminal smoke test | 1–2 weeks |
| M5 | Kitty keys, config path, debug switch, docs polish | few days |

Total for this day-1 bar: **~4–8 weeks** for one experienced Go developer with agent
assistance.

## 14. Risks

- **tie's 67 tests as a regression net.** Keep tie's packages unchanged wherever possible;
  changes concentrated in `input.go`, `buffer`/`editor`, statusbar and new packages.
- **Terminal pane is the largest net-new component.** M4 is the riskiest milestone; keep
  it isolated behind the `internal/terminal` boundary so it can slip without blocking M1–M3.
- **GPL-3.0 inherited.** Accepted; document it in the new README.
- **Fidelity drift.** Resist adding rope/TOML/tree-sitter until a concrete daily-driver
  pain point justifies it.

## 15. Deferred by default

These are not pending decisions; each has a default for v1 and an explicit trigger to
revisit: TOML config (trigger: need to reuse existing platypus config), go-tree-sitter
(trigger: chroma highlighting judged insufficient), lazygit overlay and external
formatters (trigger: daily-use demand), full 75-command parity (trigger: a missing binding
actually hurts).

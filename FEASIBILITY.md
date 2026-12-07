# Feasibility: porting `abuss/platypus` to Go

Assessment date: 2026-12-06. Output of a feasibility spike — a recommendation, not an
implementation plan. No code was kept; the two repositories were cloned read-only into
`/tmp/opencode` for inspection.

## Verdict

**Feasible.** But treat this as a port of the *product*, not a translation of the code.

`abuss/platypus` is a **Rust** terminal editor named `plat` (~31.5k LOC), not C.
`haris-rancevas/tie` is a Go terminal editor (~24k LOC including tests) covering most of
the same infrastructure. They are close enough in scope that tie can be the Go *substrate*
for the port, not merely a style reference.

## Repository facts

| | `abuss/platypus` | `haris-rancevas/tie` |
|---|---|---|
| Language | Rust (edition 2024) | Go 1.27.1 |
| Size | 31,461 lines across 32 `.rs` files | 24,014 lines across 179 `.go` files (many are tests) |
| Largest units | `app.rs` 12,018; `render.rs` 4,782; `keymap.rs` 2,995 | `app_test.go` 770; `editor.go` 732; `buffer.go` 474 |
| TUI stack | ratatui + crossterm | bubbletea + lipgloss |
| Text storage | `ropey` rope, whole-document char offsets | `[][]rune`, `Pos{Row,Col}` |
| Syntax | tree-sitter + 9 grammars, incremental parse | chroma lexers |
| LSP | typed `lsp-types` | hand-rolled JSON (`internal/lsp`) |
| PTY | portable-pty + vt100 behind an `Emulator` trait | creack/pty + vt10x |
| Config | TOML via serde | JSON via encoding/json |
| Tests | 4 integration test files | 67 `*_test.go` files |
| License | **no license file in the repo** | GPL-3.0 |
| Last commit | `8e92c9e` Merge PR #101 (contextual Esc) | `c69e4a2` chore(demos) |

`plat`'s differentiator, from its own `PLAN.md`: "edit mode is home — typing always goes
straight into the buffer. Esc enters a slim action mode... No vim grammar, arrow-key
movement. The mode model is the product."

## Component mapping

| plat (Rust) | tie (Go) | Port difficulty |
|---|---|---|
| `document.rs` — rope, whole-doc char offsets | `buffer.Buffer` — `[][]rune`, line/col | **Hard** — coordinate-model rewrite |
| `app.rs` (12k), 75 `Command` variants, `keymap.rs` (3k) | `app.Model` + bubbletea `Update` | **Hard** — the core differentiator |
| `render.rs` (4.8k), ratatui | bubbletea + lipgloss | Medium — full UI rewrite either way |
| `syntax.rs` — tree-sitter, 9 grammars, incremental | chroma lexers | Medium — parity possible, see below |
| `lsp/mod.rs` — typed `lsp-types` | hand-rolled JSON `internal/lsp` | Easy — tie's covers plat's feature set |
| `terminal.rs` — portable-pty + vt100 | creack/pty + vt10x | Easy — direct equivalent |
| `config.rs` — TOML/serde | JSON/encoding/json | Easy |
| Git gutter, watcher, palette, sidebar, themes, snippets, markdown preview | all present in tie | Easy |

## What actually makes this non-trivial

1. **The data model.** plat stores selections, LSP diagnostics, highlight spans and search
   matches as *whole-document char offsets* into a rope; `edit_gen` gates LSP sync. tie uses
   per-line rune slices and `Pos{Row,Col}`. Every one of those subsystems must be
   re-expressed in line/col terms. This is the largest mechanical cost.
2. **The modal UX is the product.** "Edit mode is home, Esc → slim action mode,
   selection-first, no vim grammar" has no counterpart in tie. That is the 12k-line
   `app.rs` key-owner state machine (Prompt → Palette → Completion → CodeActions → Hover →
   Terminal → Sidebar → GitOverlay → Normal), 75 `Command` variants, and 3k lines of
   keymap. Reimplementing this is the point of the port; everything else is commodity.
3. **Rendering.** 4.8k lines of ratatui draw code has no reusable Go equivalent — expect a
   rewrite in lipgloss, not a conversion.
4. **PTY + key encodings.** plat ships a ~45-line key→bytes table for the embedded shell
   and handles application-keypad mode; that table must be recreated for the Go PTY path.

## Fidelity questions verified (not guessed)

- **Syntax:** Go tree-sitter bindings exist (`github.com/tree-sitter/go-tree-sitter`),
  including incremental parsing and query cursors. So exact tree-sitter fidelity is
  achievable — it is work, not a blocker.
- **Keyboard:** bubbletea's keyboard handling supports kitty key disambiguation and
  report-all-keys. plat relies on these for Shift+Ctrl disambiguation and Cmd-key detection
  on macOS; the capability exists on the Go side.

## Recommendation

Adopt tie as the Go base and port only plat's differentiating layer:

1. Keep tie's buffer, LSP, PTY, palette, filetree, themes, watch, config, status bar.
2. Replace tie's input/command layer with plat's modal model and 75 commands.
3. Port plat's document coordinate semantics (offsets → line/col) and selection-first ops.
4. Rewrite the renderer against lipgloss, prioritizing the editor and status bar.
5. Ship with tie's chroma-level highlighting; upgrade to go-tree-sitter only if highlight
   fidelity is judged worth the cost.

Non-code: `plat` has **no license file**, while tie is GPL-3.0. Resolve the licensing
question before copying any tie code into this workspace.

### Effort estimate

Assumes one experienced Go developer with agent assistance.

| Scope | Estimate |
|---|---|
| Thin vertical slice: edit-mode-as-home, one buffer, save, keymaps | days |
| Feature parity minus tree-sitter fidelity | ~2–6 weeks |
| Full parity including go-tree-sitter and exact kitty key behavior | ~2–4 months |

### Smallest next step

Port just the key-owner/mode state machine onto tie's editor and drive one file with
edit-mode-as-home. If that feels right, the rest is mechanical; if it doesn't, the product
decision is learned before paying for the full port.

## Implementation status

The approved Go port was implemented inline from the design and plan:
`docs/superpowers/specs/2026-12-06-platypus-go-port-design.md` and
`docs/superpowers/plans/2026-12-06-platypus-go-port.md`.

## Method / scope note

This was a spike: the deliverable is this recommendation, not code. `abuss/platypus` and
`haris-rancevas/tie` were cloned into `/tmp/opencode` and inspected read-only; those clones
are throwaway. Nothing here approves implementation.

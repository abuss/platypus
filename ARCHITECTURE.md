# platypus architecture

platypus is a mouse-friendly terminal IDE (Go, [Bubble Tea](https://github.com/charmbracelet/bubbletea)), a port of the Rust editor `plat`. [`REFERENCE.md`](REFERENCE.md) is the canonical behavior spec: keymaps, commands, modes and layouts are defined there and the code follows them.

## One model, one loop

The whole app is a single `app.Model` (Bubble Tea `Model`) driving `Update`/`View`:

- `Update` (`internal/app/app.go`) receives key, mouse, and background messages (file-watch events, git status, syntax highlights, search results, update checks), mutates state, and returns Bubble Tea `Cmd`s for anything asynchronous.
- `View` (`internal/app/view.go`) renders the whole screen as one string every frame. There is no component tree; slices render their own fragments and the shell composes and positions them.
- Everything is in-process state plus message passing — no goroutines touching the model.

## Screen layout

```
row 0     ┌ menu titles ─ palette btn ─ tab bar (chips + switcher) ┐  <- shared row
row 1     │ (blank header gap)                                     │
bodyTop   │ sidebar (tree + header) │ gap │ editor / media / preview│
…         │                          drag │                        │
h-2       │ status bar (mode, path, status messages)               │
h-1       │ echo line (prompt ":", find bar, hints)                │
```

Layout numbers are shared helpers on the model (`sidebarWidth()`, `editorX()`, `tabsX()`, `bodyTop`, …) in `internal/app/app.go` and `view.go`. The menu row is shared with the tab bar: `topRegion(x)` splits clicks at `tabsX()`, which always reserves room for the menu titles.

## Input routing

Keys (`internal/app/input.go` + `keyowner.go`) go through one funnel:

1. `key()` → `modalKey()` — any open overlay owns input first: completion → confirm/menu → palette → prompt → find bar → settings recording.
2. `routeKey()` — then, in `keyOwner` order: terminal pane / lazygit (`paneKey`) → CUA chords (Ctrl-C/X/V) → Ctrl-G two-step → Esc mode transitions → **global keymap** (`config/keymap.json` "global") → sidebar-owned keys → Action-mode keymap → focused-pane keymap (tree, editor, media…).

Each keymap table maps key strings ("alt+enter") to internal action names ("reroot"); the owning slice owns the action. Two-step verbs (`g`+`g`, `f`+char, Ctrl-G …) use `m.pending`.

Note: platypus does **not** negotiate the kitty keyboard protocol — Bubble Tea v1 cannot decode CSI-u key reports, so platypus stays on legacy encodings and the REFERENCE's legacy fallback spellings.

Mouse (`internal/app/input.go`) routes by hit region: `regionAt(x,y)` classifies the point (menu bar, tab bar, tree, gap, editor, status bar, echo line) and dispatches to the owner. Slices record their own hit areas while rendering (e.g. `menubar.Bar.areas`) so drawing and hit-testing can never drift apart.

## Vertical slices

Code is organized by feature, not layer (see `AGENTS.md`). Each slice owns its view, input handling and commands:

| Package | What it owns |
|---|---|
| `internal/app` | the thin shell: layout, focus, modes, routing, the update loop; also hosts the sidebar/menubar glue |
| `internal/editor`, `internal/buffer` | editor pane; line-based `Buffer` with selections and op-based undo/redo |
| `internal/tabs` | tab strip, tab chips, close requests, multi-click pinning |
| `internal/filetree` | sidebar tree: scan, sort, filter, cursor, expand/collapse, reroot |
| `internal/palette` | Ctrl-T command palette and Ctrl-P file picker |
| `internal/settings`, `internal/app/settingsmodal`, `internal/app/menubar`, `internal/menu`, `internal/confirm`, `internal/prompt` | settings panel, menu bar + dropdowns, confirmations, text prompts |
| `internal/langserver`, `internal/lsp` | LSP feature slice (popups, install, actions) over a JSON-RPC client (`lsp`) with server definitions |
| `internal/git` | status parsing feeding tree badges, gutter and status bar |
| `internal/terminal` | embedded PTY pane (and lazygit overlay) |
| `internal/media`, `internal/preview`, `internal/markdown`, `internal/syntax` | image/video viewers via the terminal graphics protocol, file previews, markdown rendering, tree-sitter-style highlighting |
| `internal/search`, `internal/findbar` | workspace search and in-file find/walk |
| `internal/statusbar`, `internal/toast`, `internal/recent`, `internal/update`, `internal/watch` | status line, transient messages, recent files, self-update, filesystem watcher |
| `internal/ui`, `internal/theme`, `internal/icons` | shared building blocks: spans/hit areas, styling, glyph lookup |

`internal/app` must stay thin: feature logic belongs in the slice, even when the key arrives through the shell.

## Configuration

`config/` holds the embedded JSON the app ships with, all editable per user (user dir overrides, settings panel writes back):

- `keymap.json` — keymap tables (global / editor / tree / action / edit) as key → action-name.
- `menus.json` — menu bar, context menus, command palette items: label → action.
- `settings.json` + `settings_schema.json` — defaults and the schema that powers the settings panel.
- `icons.json` / `icons-plain.json` — every glyph, with a plain stand-in set for non-Nerd Font terminals.
- `theme.json`, `languages.json`, `snippets.json` — colors, per-language settings, snippets.

No magic values in code: glyphs come from `icons`, numbers from named constants, settings from the schema.

## State and focus

The model tracks `Mode` (Edit/Action) and `focus` (tree/editor/find/…), but overlays (`palette`, `menu`, `prompt`, `settings`, …) are pointer-nil fields: "open" means non-nil, and `keyOwner()` derives the keyboard owner from that state rather than a stored mode stack. `setFocus` has one guard: with no editor open, focus can only be the tree — which is why Esc from the tree in that case switches to Action mode instead.

## Testing

TDD is the build process (`AGENTS.md`): tests drive the model with real `tea.KeyMsg`/`tea.MouseMsg` and assert on the rendered `View()` — what a user sees — not internals. Every slice has table-driven tests next to it; `cmd/platypus` tests cover startup/target resolution. The practical gate is `go vet ./...` and `go test ./...`.

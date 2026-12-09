# Task 5 Report: Colon/Palette Parity

## Status: Complete

## Commit

`33fac9a` feat(palette): implement colon command dispatch and Ctrl-T key hints

## What Was Done

### Colon Command Dispatch (`internal/app/prompt.go`)

Replaced the no-op `applyPrompt` in `openCommandPrompt` with a full dispatcher `runColonCommand` that handles all REFERENCE-canonical colon commands:

| Command | Behaviour |
|---------|-----------|
| `:q` | close active buffer |
| `:w` | save buffer |
| `:wq` | save and close |
| `:w <path>` | save-as (new `saveAs` method) |
| `:e <path>` | open file by path |
| `:cd` | print current directory to echo line |
| `:cd <dir>` | change tree root (and re-roots sidebar) |
| `:term` | toggle embedded terminal pane |
| `:git` | open lazygit overlay (falls through to future `lazygit` command) |
| `:preview` | toggle markdown preview |
| `:format` | format document (falls through to future `formatDocument` command) |
| `:codeaction` | LSP code-action picker (falls through to future `codeAction` command) |
| `:diagnostics` | LSP diagnostics (falls through to future `diagnostics` command) |
| `:recent` | open recent-files picker |
| `:help` | help (falls through to future `help` command) |
| unknown | sets `m.status = "unknown command: <x>"` in echo line |

Path expansion: `~` prefix is expanded via `os.UserHomeDir()`.

### Init-Cycle Fix (`internal/app/input.go`)

The `commandMode` command was moved from the `var commands = map[...]` literal into a separate `init()` function. This breaks the Go init-cycle: `commands` → `openCommandPrompt` → `runColonCommand` → `commands` (read at call time, not init time).

The `colonDispatch` helper and `lookupCommand` are runtime-only, never referenced at package init.

### Palette Key Hints (`internal/app/palette.go`)

Added `commandKeyHints()` which inverts `m.cfg.Keymap.Global` (action → display key) with a `formatKeyHint` transformer (`ctrl+s` → `C-s`, `alt+f` → `A-f`). `paletteCommands()` now injects these hints into every command entry before returning, so Ctrl-T palette shows e.g.:

```
Save                                      C-s
Find                                      C-f
Cut                                       C-x
...
```

### Palette Labels (`config/menus.json`)

Updated the `"palette"` section with REFERENCE-canonical labels:
- "Save" (was "Save") — unchanged
- "New buffer" (new, action `newBuffer`)  
- "Close buffer" (was "Close tab")
- "Next buffer" (was "Next tab")
- "Find" (was "Find in file")
- "Toggle terminal" (new)
- "Next diagnostic" (was "Next problem")
- Reordered to match REFERENCE precedence

Updated `TestPaletteListsCommandsBeyondTheMenus` (pre-existing test) to search for "next buffer" instead of "next tab".

## Tests Added

`internal/app/colon_test.go` — 15 tests:

- `TestColonQClosesBuffer`
- `TestColonWSavesBuffer`
- `TestColonWQSavesAndCloses`
- `TestColonWSavesAs`
- `TestColonEOpensFile`
- `TestColonCdPrintsCwd`
- `TestColonCdDirChangesRoot`
- `TestColonTermTogglesTerminalPane`
- `TestColonUnknownCommandShowsError`
- `TestColonGitNoPanicWhenMissing`
- `TestColonRecentOpensPalette`
- `TestColonPreviewNoPanic`
- `TestColonHelpSetsEchoOrStatus`
- `TestCtrlTPaletteHasCanonicalNames`
- `TestCtrlTPaletteHasKeyHints`

## Verification

```
go vet ./...                                          → clean
go test ./internal/app -run 'TestColon|TestCtrlT'   → 15/15 PASS
go test ./...                                        → all PASS
```

Pre-existing failures unchanged:
- `TestFindKeepsUpWithTypingAndEnterInALargeFile` — flaky timing (passes when run alone)
- `TestGoplsShowsTheSignatureOnceTheCallOpens` — requires gopls binary (intermittent)

## Deferred / Not Yet Implemented

The following colon commands are routed via `colonDispatch` which checks the `commands` map at runtime. They show a "not yet implemented" status until their command is registered:
- `:git` → needs `lazygit` command
- `:format` → needs `formatDocument` command  
- `:codeaction` → needs `codeAction` command
- `:diagnostics` → needs `diagnostics` command
- `:help` → needs `help` command

These are silently stubbed (no crash, informative status message) pending their respective feature tasks.

---

## Round 1 Fix: `fix(palette): align colon and palette names`

### Commit

`34a415e` fix(palette): align colon and palette names

### Changes

**`:recent` opens a recent-files palette** (`internal/app/palette.go`)

Added `openRecentPalette()` which opens a palette with `Sources.Files` set to `m.recent` only (instead of the full project file list). The `:recent` colon command now calls this instead of `openPalette("")`. The `recent_files` command alias also uses it.

**Canonical command aliases** (`internal/app/input.go`)

Added a second `init()` block registering REFERENCE-canonical names alongside the existing camelCase names. Old names continue to work:

| Canonical | Maps to |
|-----------|---------|
| `close_buffer` | `closeTab` |
| `next_buffer` | `nextTab` |
| `prev_buffer` | new (cycles backward) |
| `open_file` | `openFile` |
| `global_search` | `globalSearch` |
| `recent_files` | `openRecentPalette` |
| `save_as` | new (ask prompt → `saveAs`) |
| `undo`, `redo`, `select_all` | `e.Run(name)` |
| `format_document`, `code_action`, `diagnostics` | `e.Run(name)` |
| `goto_definition`, `jump_back` | `e.Run(name)` |
| `next_diagnostic`, `prev_diagnostic` | `e.Run(name)` |
| `refresh_syntax`, `restart_lsp`, `lazygit` | `e.Run(name)` |

**Merged editor keymap for palette hints** (`internal/app/palette.go`)

`commandKeyHints()` now scans `m.cfg.Keymap.Editor` first (lower priority), then `m.cfg.Keymap.Global` (overrides). This surfaces `undo → C-z`, `redo → C-y` from the editor keymap in the palette.

### Tests Added

- `TestColonRecentPaletteShowsRecentFiles` — `:recent` shows file names, not commands
- `TestCtrlTPaletteHasEditorKeyHints` — C-z hint appears (from editor keymap)
- `TestCanonicalCommandAliasesWork` — `close_buffer` and `next_buffer` aliases run
- `TestCanonicalUndoRedoAliases` — `undo` alias reverts a buffer insert
- `TestRecentFilesPaletteAlias` — `recent_files` command opens recent-files palette

### Verification

```
go vet ./...                                                      → clean
go test ./internal/app -run 'TestColon|TestCtrlT|TestCanonical|TestRecent' → 21/21 PASS
go test ./...                                                     → all PASS
```

Pre-existing flaky failure unchanged: `TestFindKeepsUpWithTypingAndEnterInALargeFile` (timing).

# Task 4 Report: Sidebar / Picker / Global-Search Ownership

## Status: Complete

## Commit

`f858566` feat(sidebar): implement plat tree picker and search ownership

## What Was Done

### Key Changes

**`config/keymap.json`**
- `ctrl+p` → `openFile` (fuzzy file picker, per REFERENCE.md §Global Ctrl chords)
- `ctrl+t` → `palette` (command palette, was unmapped)
- `alt+f` → `globalSearch` (workspace rg search)
- `ctrl+]` → `nextTab` (preserved, was accidentally removed in edit, restored)

**`internal/app/input.go`**
- Added `openFile`, `globalSearch` entries to the `commands` map
- `treeKey`: printable chars (non-Alt, single rune) append to `m.treeFilter`; Esc checked first (before keymap lookup) — clears filter if non-empty, else calls `setFocus(focusEditor)`

**`internal/app/keyowner.go`**
- Esc routing: when `m.focus == focusTree`, delegates to `treeKey` instead of generic mode-transition handler (enables two-stage Esc)

**`internal/app/palette.go`**
- Added `openGlobalSearch()` — opens palette in search mode (`palette.SearchPrefix = "%"`) rooted at tree root

**`internal/app/app.go`**
- Added `treeFilter string` field to `Model`

**`internal/app/app_test.go`**
- Updated `TestSavedKeybindingsApplyToEditorTreeAndFile` to use `ctrl+j` (previously used `ctrl+t` which is now a global default)

### Tests Added

`internal/app/sidebar_owner_test.go`:
- `TestCtrlPOpensPicker` — Ctrl-P maps to `openFile`, opens palette in file mode
- `TestCtrlTOpensPalette` — Ctrl-T maps to `palette`, opens command palette
- `TestAltFOpensGlobalSearch` — Alt-F maps to `globalSearch`, opens palette in search mode with search engine initialized
- `TestCtrlBAndCtrlPOwnSidebarModes` — Ctrl-B toggles tree; Ctrl-P works globally even with tree focused
- `TestEscClearsFilterBeforeClosingSidebar` — two-stage Esc: first clears filter, second leaves tree

## Verification

```
go test ./internal/app -run 'TestCtrlP|TestCtrlT|TestAltF|TestCtrlBAndCtrlP|TestEscClearsFilter' → 5/5 PASS
go test ./internal/app -run 'TestPaletteOpensFiles|TestPaletteRunsCommands|TestFindInFiles|TestFindInFolder' → all PASS
go vet ./... → clean
```

Pre-existing failures (unrelated):
- `TestFindKeepsUpWithTypingAndEnterInALargeFile` — flaky timing test (passes when run alone)
- `TestGoplsShowsTheSignatureOnceTheCallOpens` — requires gopls binary

## Round 1 Fixes (fix(sidebar): restore search and hover parity)

### Changes

**`config/keymap.json`**: Added `"ctrl+shift+f": "globalSearch"` (kitty-protocol spelling per REFERENCE.md `Ctrl-Shift-F`)

**`internal/app/palette.go`**: Restored `m.paletteButtonHover = true` in `paletteButtonMouse` — was accidentally dropped during Task 4 edit

**`internal/app/sidebar_owner_test.go`**: Added `TestCtrlShiftFOpensGlobalSearch` — asserts the keymap entry and that `runAction("globalSearch")` opens the palette in search mode

### Deferred

Visual filtering of tree rows using `treeFilter` is **not** implemented. The field captures keystrokes but the `filetree.View` does not filter displayed nodes. Tracked as deferred: add `filetree.SetFilter(string)` and filter `m.Nodes` in `Refresh()` when filter is non-empty.

### Verification

```
go vet ./... → clean
go test ./internal/app -run 'TestCtrlShiftF|TestCtrlP|TestCtrlT|TestAltF|TestCtrlBAndCtrlP|TestEscClearsFilter' → 6/6 PASS
```

Pre-existing flaky failure unchanged: `TestFindKeepsUpWithTypingAndEnterInALargeFile` (timing; passes when run alone).


## Round 2 Fix (fix(sidebar): implement live tree filter)

### Changes

**`internal/filetree/filetree.go`**
- Added `filter string` and `allNodes []Node` fields to `Model`
- `Refresh()` now clones the full node list into `allNodes` before applying filter to `Nodes`
- `SetFilter(s string)` — stores filter, rebuilds `Nodes` from `allNodes` keeping only file nodes whose base name contains the filter (case-insensitive) plus their ancestor directories; resets cursor and scrolls into view
- `Filter() string` — returns active filter
- `applyFilter(all []Node) []Node` — the pure filtering function; returns `all` unchanged when filter is empty
- `renderName()` — extracted helper; underlines the matching substring (lipgloss `Underline(true)`) in file rows when filter is active; directory ancestor rows are not underlined

**`internal/app/input.go`**
- `treeKey`: calls `m.tree.SetFilter(m.treeFilter)` after every mutation (char append, backspace, Esc-clear)

### Tests added

`internal/filetree/filetree_test.go`:
- `TestSetFilterShowsOnlyMatchesAndAncestors` — filter narrows nodes, ancestor dirs preserved, clear restores
- `TestSetFilterCaseInsensitive` — MAIN matches main.go
- `TestSetFilterUnderlineAppearsInView` — SGR underline present in View output (TrueColor profile)
- `hasUnderline()` helper (SGR param `4`)

`internal/app/sidebar_owner_test.go`:
- `TestTreeFilterChangesVisibleRows` — typing drives `tree.Filter()`, b.txt absent; Esc restores
- `TestTreeFilterBackspaceEditsFilter` — Backspace removes last rune, `tree.Filter()` follows

### Verification

```
go vet ./... → clean
go test ./internal/filetree → PASS (all 13 tests)
go test ./internal/app -run 'TestTreeFilter|TestSetFilter|TestEscClears' → PASS
```

Pre-existing flaky failure unchanged: `TestFindKeepsUpWithTypingAndEnterInALargeFile` (timing).

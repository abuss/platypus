# Plat Feature Parity Tracker

Checklist for porting `abuss/platypus` to the Go `platypus` editor.
Update an item only after its behavior is implemented and covered by a runnable test.

## Completed through the platypus base

- [x] Unicode rune buffer and line/column editing model
- [x] Undo and redo
- [x] Save, close buffer and quit
- [x] File tabs
- [x] File explorer
- [x] Command palette
- [x] Find
- [x] Clipboard copy/cut/paste
- [x] Mouse support
- [x] Ctrl+A/Ctrl-E line start/end in Edit mode
- [x] Settings and themes
- [x] Theme files: [editor] theme = "<name>" loads themes/<name>.toml beside the
      config; only a subset of its [ui] keys map to palette fields (status_mode,
      tab_*, sidebar_*, current_line_no, completion_sel, palette_sel,
      breadcrumbs, diag_info/hint are ignored)
- [x] Chroma syntax highlighting
- [x] Settings → Appearance → Syntax theme recolours every file type;
      tree-sitter files via a scope→chroma-token map, "auto" keeps the theme's scopes
- [x] LSP diagnostics
- [x] LSP completion and snippets
- [x] LSP hover
- [x] LSP go-to-definition
- [x] Format-on-save
- [x] Markdown preview
- [x] Media previews
- [x] Git diff support
- [x] Git gutter support
- [x] Recent-files support
- [x] Embedded PTY shell
- [x] Terminal pane toggle, resize and scrollback
- [x] Suspend-to-shell hook
- [x] Bracketed paste
- [ ] Kitty keyboard protocol: CSI-u keys are not decoded, so platypus does
      not request the protocol; chords with no legacy encoding (Ctrl-Shift-W,
      Ctrl-Shift-F, Ctrl-. code actions, Ctrl-< / Ctrl->) never arrive
- [x] Edit mode as the default typing state
- [x] Esc toggles Edit/Action mode
- [x] CUA copy/cut/paste in every mode
- [x] Grouped undo for change/replace selections
- [x] Character-jump prefix
- [x] New-buffer command
- [x] Mode indicator in status bar
- [x] `PLATYPUS_CONFIG` config override
- [x] `PLATYPUS_KEYDEBUG` key debug mode

## Rulings and deviations from REFERENCE

- A single open buffer keeps its tab chip. REFERENCE hides the tab row for
  one buffer; platypus keeps it pinned by `TestSingleBufferKeepsItsTabChip`
  so the close button stays reachable.
- Status bar right side shows `gitBranch, lsp, buffers, position, diagnostics,
  selection, cursor` and the cursor is the rightmost segment.
- Dirty buffers mark their tab with `+` (not plat's `*`).
- `Alt-↑`/`Alt-↓` move lines when the terminal pane is closed; REFERENCE only
  defines them as terminal-pane resize, which stays hardcoded when open.
- `h`/`j`/`k`/`l` stay unbound in Action mode (arrows are the motion keys, and
  typing them in Edit mode must insert text); `i` keeps selecting the word.
- `n`/`N` in Action mode repeat the last find, held in `Model.lastFind`, so
  they work after `Esc` closes the find bar.
- Global chords beyond the REFERENCE tables: `Ctrl-K` shows documentation,
  `Alt-S` opens settings and `Ctrl-_` toggles a line comment.
- The sidebar keeps `Delete` as the delete shortcut. The REFERENCE sidebar table
  names no delete key, and every other printable key is a filter character.
- Known gaps left open by this audit: the REFERENCE sidebar, prompt, popup-menu
  and terminal-pane key tables are not audited yet; `resize_sidebar.*` bindable
  names are registered but inert; the only two-step verbs
  are `f`/`F`, `g`, `Alt--` and `Ctrl-G`, no general chord state machine; stored
  config keys such as formatting options are not all wired into behavior.

## Selection and motion parity

- [ ] Forward/backward char-jump commands (no mode; direct keybinding pending)
- [ ] Text-object selection commands (no mode; direct keybinding pending)
- [ ] Match-bracket command (no mode; direct keybinding pending)
- [x] Shift-arrow and Shift-movement selection in Edit mode
- [x] Selection paste-after (`p`) and paste-before (`P`)
- [ ] CUA paste distinction: character register at caret, line register below
- [ ] Delete selection command separated from normal Delete
- [x] Change-selection workflow uses one undo step
- [x] No Helix-style `x` / `X` selection mode or bindings
- [x] Move current line or selection up
- [x] Move current line or selection down
- [ ] Indent and de-indent selection
- [ ] Indentation-aware newline behavior
- [ ] Complete motion keymap parity

## Editing commands

- [ ] Save As prompt
- [ ] Refresh syntax command
- [ ] Restart LSP command
- [ ] Toggle line comment on line or selection
- [ ] Paste text as one bracketed-paste operation
- [x] Previous/next find result commands (`n`/`N` repeat the last find after Esc)
- [ ] Prompt history and prompt-cycle behavior
- [ ] Command prefix behavior
- [x] Help/reference command (`?` in Action mode and `:help` open the
      keybindings page)
- [ ] Full 75-command keymap coverage

## Navigation and sidebar parity

- [x] Goto-prefix navigation (`g`/`Ctrl-G` then `d`/`o`/`g`, one shared table)
- [ ] Jump-back navigation stack
- [ ] File-symbols sidebar
- [ ] Workspace-symbols sidebar
- [ ] Diagnostics sidebar
- [ ] Previous diagnostic command
- [ ] Next diagnostic command
- [ ] Recent-files action in plat keymap
- [ ] Global workspace search with streaming `rg` hits
- [ ] Sidebar move, expand, collapse and resize parity
- [ ] Sidebar set root, refresh and submit parity

## LSP UI parity

- [ ] Code-action picker
- [ ] Rename prompt
- [ ] Explicit format-document command
- [ ] LSP completion trigger chord
- [ ] Hover popup chord
- [ ] Symbol navigation UI
- [ ] Code-action and rename client requests wired through the app
- [ ] Workspace-symbol client requests wired through the app

## Terminal parity

- [ ] PTY device-response handling
- [ ] Complete Kitty/CSI key encoding table
- [ ] Shift/Ctrl/Alt chord parity across supported terminals
- [ ] Terminal application-keypad mode
- [ ] Emulator scrollback integrated with terminal redraw
- [ ] Emulator state synchronization between PTY reader and UI
- [ ] Suspend protocol restores paste, mouse and kitty state correctly
- [ ] Real macOS terminal verification

## Previews, git and external tools

- [x] Lazygit full-screen overlay
- [x] LazyGit command palette entry
- [ ] External format integration parity
- [ ] External reload/reconcile parity
- [ ] Markdown preview implementation parity
- [ ] Read-only glow-style preview rendering parity
- [ ] Git gutter mark parity with plat semantics
- [ ] External branch/diff workflow parity

## Configuration and syntax parity

- [x] TOML configuration compatibility (`config/toml_test.go`)
- [x] Plat keymap remap format compatibility (`[keys]` overrides, unknown
      action suggestions, unbind)
- [ ] Context-sensitive escape behavior parity
- [x] Tree-sitter syntax highlighting (nine grammars)
- [ ] Additional plat grammar parity
- [x] Incremental tree-sitter edits (an edit keeps the surrounding highlight)
- [ ] Syntax refresh/rebuild command

## Platform and verification

- [x] Global+Action keymap audit after implementation
- [ ] Full feature smoke test
- [ ] `go test ./...` passes in normal environment
- [ ] gopls-dependent test suite passes in normal environment
- [ ] `go vet ./...` passes
- [ ] Manual Ghostty verification
- [ ] Manual iTerm2 verification
- [ ] Manual Linux terminal verification

## Verification rule

Mark `[x]` only when:

1. The behavior is reachable from the UI or keymap.
2. A test exists and demonstrates the behavior.
3. `go test ./...` or the feature's focused test passes.
4. Any new config/keybinding is documented.

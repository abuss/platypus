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
- [x] Chroma syntax highlighting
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
- [x] Kitty keyboard enhancement sequence
- [x] Edit mode as the default typing state
- [x] Esc toggles Edit/Action mode
- [x] CUA copy/cut/paste in every mode
- [x] Grouped undo for change/replace selections
- [x] Character-jump prefix
- [x] New-buffer command
- [x] Mode indicator in status bar
- [x] `PLATYPUS_CONFIG` config override
- [x] `PLATYPUS_KEYDEBUG` key debug mode

## Selection and motion parity

- [ ] Forward/backward char-jump commands (no mode; direct keybinding pending)
- [ ] Text-object selection commands (no mode; direct keybinding pending)
- [ ] Match-bracket command (no mode; direct keybinding pending)
- [x] Shift-arrow and Shift-movement selection in Edit mode
- [ ] Selection paste-after (`p`) and paste-before (`P`)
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
- [ ] Previous/next find result commands
- [ ] Prompt history and prompt-cycle behavior
- [ ] Command prefix behavior
- [ ] Help/reference command
- [ ] Full 75-command keymap coverage

## Navigation and sidebar parity

- [ ] Goto-prefix navigation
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

- [ ] Lazygit full-screen overlay
- [ ] LazyGit command palette entry
- [ ] External format integration parity
- [ ] External reload/reconcile parity
- [ ] Markdown preview implementation parity
- [ ] Read-only glow-style preview rendering parity
- [ ] Git gutter mark parity with plat semantics
- [ ] External branch/diff workflow parity

## Configuration and syntax parity

- [ ] TOML configuration compatibility
- [ ] Plat keymap remap format compatibility
- [ ] Context-sensitive escape behavior parity
- [ ] Tree-sitter syntax highlighting
- [ ] Additional plat grammar parity
- [ ] Incremental tree-sitter edits
- [ ] Syntax refresh/rebuild command

## Platform and verification

- [ ] Full plat keymap audit after implementation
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

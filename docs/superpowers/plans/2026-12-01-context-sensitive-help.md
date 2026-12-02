# Context-Sensitive Help Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add an in-editor help popup that shows compact, context-aware keybindings with remap-aware hints.

**Architecture:** Reuse the existing `PaletteMenu`, `PaletteKind`, palette key owner, rendering geometry, mouse hit-testing, filtering, and `key_hint` remap lookup. Add a Help palette variant and a small `HelpContext` enum; opening `Help` captures the current prompt/sidebar/terminal/mode context and builds read-only rows for that context.

**Tech Stack:** Rust, crossterm, ratatui, existing Platypus keymap/palette infrastructure.

**Spec:** GitHub issue #92 plus the conversation-approved design from 2026-12-01. The approved design requires `?` in Action mode or a `help` command, context-aware compact rows, remap-aware hints, reuse of existing palette infrastructure, and no framework/configuration changes.

## Global Constraints

- Existing key remaps must override default hints through `key_hint(Command, &app.config.keys, default_hint)`.
- `Esc` closes the help popup only and must not change the editor mode or underlying context.
- Help rows are read-only: Enter closes the popup and performs no command.
- Help must reuse existing palette geometry and mouse behavior; no separate popup framework.
- Action-mode `?` must open Help; `help` must be a bindable command name and a palette item.
- Narrow terminals must not panic or draw outside bounds.
- Existing command-palette filter, recent-picker behavior, and palette row layout remain backward compatible.

## Review Focus

- **A prompt, sidebar, terminal, or editor context opens help:** the popup must display rows for the context captured at open time; Task 2 owns `HelpContext` and `help_context()` tests.
- **A remapped help target is shown:** `key_hint` must win over a static default hint for a positive remap; Task 1 and Task 2 own remap tests.
- **Typing in help filters instead of executing characters:** help uses read-only palette filtering and Enter closes without routing; Task 3 owns these tests.
- **Escape and mouse close behavior do not leak:** help closes with Esc/outside click and does not enter Edit/Action or alter selection; Task 3 owns the routing tests.
- **A narrow terminal or empty filter does not overflow or panic:** popup geometry clamps width/height and help rows handle an empty result set; Task 3 owns narrow/empty tests.

---

### Task 1: Add the Help command and keybindings

**Files:**
- Modify: `src/keymap.rs`
- Test: `src/keymap.rs` existing `task8_tests`/keymap test modules

**Interfaces:**
- Consumes: existing `Command`, `PaletteItem`, `lookup`, `lookup_with`, `key_hint`, and `every_documented_name_maps_to_a_command` patterns.
- Produces: `Command::Help`, `help` command name, Action-mode `?` binding, and an appended `PALETTE_ITEMS` row.

- [ ] **Step 1: Write failing tests**

Add tests to `keymap.rs` that assert:
- `lookup(Mode::Action, None, Char('?', NONE)) == Some(Command::Help)`.
- `lookup(Mode::Edit, None, Char('?', NONE)) == Some(Command::InsertChar('?'))`, proving `?` stays text in Edit mode.
- `command_by_name("help") == Some(Command::Help)`.
- `PALETTE_ITEMS` contains `name == "help"`, `cmd == Command::Help`, and default hint `Some("?")`.
- `"help"` is in `every_documented_name_maps_to_a_command`'s expected names.

- [ ] **Step 2: Run the tests and verify they fail**

Run: `cargo test --lib action_question_maps_to_help`

Expected: FAIL because `Command::Help` and the test do not exist yet. If Rust cannot match a nonexistent test name, run `cargo test --lib help_command` and record the compile failure as the RED result.

- [ ] **Step 3: Add `Command::Help`**

Add `Help` near `CommandPalette` in `src/keymap.rs` with no associated payload.

- [ ] **Step 4: Add `help` command name lookup**

Add `"help" => Some(Command::Help)` to `command_by_name` and add `"help"` to the bindable-name test list.

- [ ] **Step 5: Add the Action-mode binding**

In `lookup`, Action mode add `KeyCode::Char('?') if plain => Some(Command::Help)` before generic character routing. Do not bind `?` in Edit mode.

- [ ] **Step 6: Append the palette item**

Append `PaletteItem { cmd: Command::Help, name: "help", desc: "show context-sensitive keybindings", default_hint: Some("?") }` at the end of `PALETTE_ITEMS`, preserving the existing last-row mouse test assumptions.

- [ ] **Step 7: Run keymap tests**

Run: `cargo test --lib help_command && cargo test --lib action_question_maps_to_help && cargo test --lib every_documented_name_maps_to_a_command`

Expected: both tests pass and every bindable name maps successfully.

- [ ] **Step 8: Commit**

```bash
git add src/keymap.rs
git commit -m "feat: add help command and action binding"
```

### Task 2: Build context-aware help rows

**Files:**
- Modify: `src/app.rs:1-175`, `src/app.rs:190-216`, `src/app.rs:2328-2498`, `src/app.rs:3137-3157`
- Test: `src/app.rs` existing palette and key-owner test modules

**Interfaces:**
- Consumes: `App.mode`, `App.prompt`, `App.sidebar`, `App.terminal`, `App.config.keys`, existing `key_hint`, `PaletteMenu`, and `PaletteKind`.
- Produces: `HelpContext` enum, `PaletteKind::Help(HelpContext)`, `App::help_context() -> HelpContext`, `App::open_help_menu()`, and `App::help_rows(&self, context) -> Vec<PaletteRow>`.

- [ ] **Step 1: Write failing tests**

Add tests in `src/app.rs` that assert:
- `help_context()` returns `HelpContext::Edit` for `Mode::Edit` and `HelpContext::Action` for `Mode::Action`.
- `help_context()` returns `HelpContext::Prompt` when `app.prompt.is_some()`.
- `help_context()` returns `HelpContext::Sidebar` when `app.sidebar.is_some()`.
- `help_context()` returns `HelpContext::Terminal` when `app.terminal.is_some()`.
- `Help` handler opens `PaletteKind::Help(...)`, closes completion, and leaves `palette_menu.is_some()`.
- Action `?` goes through lookup and opens help, with no edit/text insertion.
- Help rows for Action include `Esc`, `w/b`, `/`, `%`, `:`, and `g d/o` as descriptions or names.
- Help rows for Edit include `Esc`, `Enter`, `Tab`, arrows, and Ctrl-save hints.
- Calling `open_help_menu` with remapped `save` shows the remapped key hint in the row.

- [ ] **Step 2: Run tests and verify they fail**

Run: `cargo test --lib help_context && cargo test --lib help_menu`

Expected: compile or assertion failures for missing `HelpContext`, `PaletteKind::Help`, and `open_help_menu`.

- [ ] **Step 3: Add `HelpContext` and `PaletteKind::Help`**

In `src/app.rs`, add:
```rust
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum HelpContext { Edit, Action, Prompt, Sidebar, Terminal }
```

Add `Help(HelpContext)` to `PaletteKind`.

- [ ] **Step 4: Implement `help_context`**

Add `pub fn help_context(&self) -> HelpContext`:
1. Prompt wins if `self.prompt.is_some()`.
2. Sidebar wins if `self.sidebar.is_some()`.
3. Terminal wins if `self.terminal.is_some()`.
4. Otherwise map `Mode::Edit` to `Edit` and `Mode::Action` to `Action`.

Prompt and overlay ownership take precedence over mode, matching `key_owner` intent.

- [ ] **Step 5: Implement the compact help row source**

Add `fn help_rows(&self, context: HelpContext) -> Vec<PaletteRow>` returning static, compact rows. Access `self.config.keys` for remap-aware hints. Each row has `name`, `desc`, `cmd: Option<Command>`, `path: None`, and `default_hint`. Use existing commands where one command directly represents the action; use `None` for multi-key prefixes or text-only notes.

Minimum rows:
- Edit: `Esc`, `Enter`, `Tab`, arrows/Home/End/PageUp/PageDown, save/undo/redo/find/file picker/tree/palette.
- Action: arrows/w/b, f/F, Space, x/X, y/p/P/d/c, u/U, `/`, `%`, `g d/o`, `:`, Esc.
- Prompt: printable, Enter, Esc, arrows/history, Tab, Ctrl-G/C/Q cancel.
- Sidebar: arrows, type/filter, Backspace, Enter, Tab, Esc, Ctrl-R, Alt arrows.
- Terminal: shell pass-through, Ctrl-Backslash, Ctrl-Q, Ctrl-O, Alt-Up/Down, PageUp/PageDown.

Do not dump every palette command. Keep at most the existing palette row limit of 10 visible at one time.

- [ ] **Step 6: Implement `open_help_menu`**

Add `pub fn open_help_menu(&mut self)` that captures `help_context()`, builds rows, closes completion, and assigns:
```rust
PaletteMenu {
    filter: String::new(),
    sel: 0,
    top: 0,
    kind: PaletteKind::Help(context),
    rows,
}
```
Do not close sidebar or terminal; the underlying context remains visible.

- [ ] **Step 7: Route `Command::Help` and read-only Enter**

In `handle_command`, `Command::Help => self.open_help_menu()`.

In `palette_refilter`, when `PaletteKind::Help(context)`, filter its compact rows by subsequence over `name` and `desc`. The initial filter must show all rows.

In `handle_palette_key`, `Enter` with `PaletteKind::Help(_)` closes the menu and performs no command. `Esc`, arrows, Backspace, printable filter chars, and scroll remain the existing behavior.

- [ ] **Step 8: Run App tests**

Run: `cargo test --lib help_context && cargo test --lib help_menu && cargo test --lib key_owner_palette`

Expected: context tests and read-only help behavior pass; palette key-owner remains unchanged.

- [ ] **Step 9: Commit**

```bash
git add src/app.rs
git commit -m "feat: add context-aware help menu state"
```

### Task 3: Render and mouse behavior

**Files:**
- Modify: `src/render.rs:265-442`, `src/app.rs:2440-2498`, `src/app.rs` hit-test section
- Test: `src/render.rs` palette tests and `src/app.rs` mouse/palette tests

**Interfaces:**
- Consumes: `PaletteKind::Help(HelpContext)`, `PaletteMenu.rows`, existing `popup_geom`, `render_palette`, `key_hint`, and palette click hit-testing.
- Produces: a help title in the popup and a read-only row display using existing palette styles.

- [ ] **Step 1: Write failing rendering test**

In `src/render.rs`, add `help_popup_renders_context_title_and_no_action_hint` that opens help in Action mode, renders an 80x24 buffer, and asserts:
- the text `Help: Action` appears inside the popup;
- at least one row contains `Esc` and `enter edit mode`;
- no row executes by mouse Enter in this test.

- [ ] **Step 2: Write failing mouse test**

In `src/app.rs` or existing palette mouse tests, add `help_popup_click_outside_dismisses`:
- open help;
- click outside the popup geometry;
- assert `palette_menu.is_none()`.

Add `help_popup_row_enter_is_read_only`:
- open help;
- choose a row;
- press Enter;
- assert `palette_menu.is_none()` and `quit == false` and no handler command changed state.

- [ ] **Step 3: Run tests and verify fail**

Run: `cargo test --lib help_popup && cargo test --lib help_popup_row_enter_is_read_only`

Expected: tests fail because `Help` title and read-only kind behavior do not exist.

- [ ] **Step 4: Add context title**

Update `popup_geom` and `render_palette` so `PaletteKind::Help(context)` shows `Help: Edit`, `Help: Action`, `Help: Prompt`, `Help: Sidebar`, or `Help: Terminal` instead of the normal `> filter` line. Keep an editable filter line if filtering remains; format it as `Help: Action  > <filter>` on a single line with enough width clamp.

- [ ] **Step 5: Reuse existing row rendering**

Keep the existing border, row, selection, and scroll rendering. Use `key_hint` for rows that carry a command and remap-aware hints. Leave static action labels/hints as plain text.

- [ ] **Step 6: Make Enter read-only**

When `PaletteKind::Help(_)`, `handle_palette_key(Enter)` closes `palette_menu` and returns before recent/open/command dispatch.

- [ ] **Step 7: Verify mouse and narrow behavior**

Add or run existing hit-test tests for help:
- outside click closes help;
- inside row click closes help or only selects, but never executes a command.
- 20x8 render does not panic and clamps popup geometry.

Run: `cargo test --lib help_popup && cargo test --lib palette_row_click && cargo test --lib palette_render_narrow`

Expected: all pass.

- [ ] **Step 8: Commit**

```bash
git add src/render.rs src/app.rs
git commit -m "feat: render context-sensitive help popup"
```

### Task 4: Document Help and verify the feature

**Files:**
- Modify: `docs/REFERENCE.md`
- Modify: `README.md`
- Test: existing keymap/palette/render/App tests

**Interfaces:**
- Consumes: implemented `help` command and `?` binding.
- Produces: canonical documentation and concise README discoverability copy.

- [ ] **Step 1: Add documentation test or assertions**

Add keymap palette assertions already in Task 1 proving `help` is command-palette and bindable. No separate docs test framework is needed.

- [ ] **Step 2: Update reference keys**

In `docs/REFERENCE.md` Action mode add `?` / `help` opens context-sensitive keybindings.

In command palette add `help` with `?` default key.

In remapping bindable names add `help`.

- [ ] **Step 3: Update README**

In the Action mode table, add `?` to open context-sensitive help. In command palette documentation, mention `help` and that it reflects the current context.

- [ ] **Step 4: Run full verification**

Run:
```bash
cargo test
git diff --check
cargo fmt --all -- --check
```

`cargo fmt --all -- --check` may expose pre-existing repo-wide formatting; if it does, do not format unrelated files. Also run a changed-line rustfmt check if the repository workflow requires it.

Expected: all tests pass, 0 diff whitespace errors, and only known pre-existing formatting differences if any.

- [ ] **Step 5: Commit**

```bash
git add docs/REFERENCE.md README.md
git commit -m "docs: document context-sensitive help"
```

### Final Task: Whole-branch review and delivery

- [ ] Run `git diff ccecbf1..HEAD --stat` and inspect the complete branch diff.
- [ ] Review against `Review Focus` and fix only Critical/Important findings with TDD.
- [ ] Run `cargo test` and `git diff --check` after all fixes.
- [ ] Push `feat/context-sensitive-help` and open a PR; do not merge or delete the branch.

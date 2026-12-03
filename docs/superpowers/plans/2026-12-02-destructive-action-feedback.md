# Destructive Action Feedback Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Make replace-all, bulk rename, code actions, and dirty-buffer close/quit state what they will change, show the result in the echo line, and point at the undo key.

**Architecture:** Most undo batching already exists (`Document::replace_all_from`, `Document::apply_text_edits`, `History::push_batch`). This adds feedback around those paths, fixes the replace walkthrough's hidden status line, and makes quit-save cover every dirty buffer instead of only the active one.

**Tech Stack:** Rust, ratatui, ropey, crossterm.

**Spec:** GitHub issue #96; approved scope in the 2026-12-02 session.

## Global Constraints

- Undo stays one batch per affected buffer; do not add a global cross-buffer undo stack.
- Picker/prompt/walkthrough is the pre-execution summary; no new confirmation modal for rename or code actions.
- Hint the actual configured undo key via `keymap::key_hint(Command::Undo, &config.keys, Some("C-z"))`.
- Keep the echo line under terminal width; truncate pattern/replacement previews.
- Do not alter save/format semantics beyond the quit save-all fix.

## Review Focus

- Quit with 2+ dirty buffers where one cannot be saved: quit aborts, every buffer stays intact, error is visible.
- Replace walkthrough with a long pattern/replacement: echo line stays readable and does not cut off the key legend.
- Remapped `undo` key: feedback names the remapped key, not a hard-coded `C-z`.
- Replace walkthrough: status hint is visible while the prompt is still open.
- Rename prompt when the caret word is long or the user has already edited the new name.

---

### Task 1: Replace walkthrough feedback and visibility

**Files:**
- Modify: `src/app.rs` (`ReplaceFlow`, `highlight_flow_match`, `finish_replace_flow`)
- Modify: `src/render.rs` (prompt/status selection, cursor placement)
- Test: `src/app.rs` tests near `replace_walkthrough_steps...`
- Test: `src/render.rs` tests near `find_prompt_status...`

**Interfaces:**
- Produces: `App::undo_hint(&self) -> String`
- Produces: `ReplaceFlow { next: usize, done: usize }` unchanged
- Produces: a private `brief(&str) -> String` preview helper in `src/app.rs`

- [x] **Step 1: Write failing tests.** Update the walkthrough status assertions to require `replace 'X' → 'Y' at 1:2?`, `[0 done, 2 left]`, and `a=all`. Update completion assertions to require `1 replaced` plus `C-z to undo`. Add a render test: with `app.replace = Some(ReplaceFlow { next: 0, done: 0 })`, `app.prompt = Some(PromptKind::Find ...)`, and `app.status = Some(("replace 'foo' → 'bar' ...", false))`, the echo row contains the status and not `find >`. Add `brief_truncates_long_replace_previews` (40 chars in → 24 chars + `…`, 25 total). Add `undo_hint_uses_configured_key` using `[keys]\n"F5" = "undo"` and `App::new_with_config`; assert `app.undo_hint() == "F5"`.
- [x] **Step 2: Run the failing tests.** `cargo test replace_walkthrough_steps -- --nocapture` and `cargo test replace_flow_status -- --nocapture`. Expected: FAIL on the new strings and missing render behavior.
- [x] **Step 3: Implement.** Add `brief` and `App::undo_hint`. In `highlight_flow_match`, print `replace '<pattern>' → '<replacement>' at row:col? [done done, left left] (y/n, a=all, e=stop, Esc)`. In `finish_replace_flow`, append ` (<undo> to undo)` when `done > 0`. In `render`, when `app.replace.is_some()`, suppress the prompt line and do not park the cursor on the echo row.
- [x] **Step 4: Run tests.** `cargo test replace_` and `cargo test render::tests::replace_flow_status`. Expected: PASS; no other tests regress.
- [x] **Step 5: Commit.** `git add src/app.rs src/render.rs && git commit -m "feat: show replace walkthrough summary and undo hint (#96)"`

### Task 2: Rename prompt and result feedback

**Files:**
- Modify: `src/render.rs` (`Rename` prompt label)
- Modify: `src/app.rs` (`rename_pump` status)
- Test: `src/render.rs::rename_prompt_renders_prefilled_on_echo_line`
- Test: `src/app.rs::rename_pump_applies_workspace_edit_multi_doc`

**Interfaces:**
- Consumes: `App::word_at_caret() -> Option<String>`, `App::undo_hint() -> String`

- [x] **Step 1: Write failing tests.** Render: echo contains `rename 'greet' → greet`. Render fallback: empty doc + `PromptKind::Rename` line `new` still shows `rename > new`. Rename pump: status is `renamed 2 occurrence(s) in 2 file(s) (C-z undoes each buffer)`.
- [x] **Step 2: Run failing tests.** `cargo test rename_prompt_renders` and `cargo test rename_pump_applies`. Expected: FAIL.
- [x] **Step 3: Implement.** Render the old caret word before the editable new name; fall back to the old `rename > new` label when no word is found. In `rename_pump`, append ` (<undo> to undo)` for one file and ` (<undo> undoes each buffer)` for multiple files.
- [x] **Step 4: Run tests.** `cargo test rename`. Expected: PASS.
- [x] **Step 5: Commit.** `git add src/app.rs src/render.rs && git commit -m "feat: show rename target and undo hint (#96)"`

### Task 3: Code action result feedback

**Files:**
- Modify: `src/app.rs` (`accept_code_action`)
- Test: `src/app.rs::code_action_pump_builds_menu_and_enter_applies_multi_doc`

**Interfaces:**
- Consumes: `App::undo_hint() -> String`

- [x] **Step 1: Write failing test.** After Enter applies the two-doc action, status equals `applied 2 edit(s) in 2 file(s) (C-z undoes each buffer)`.
- [x] **Step 2: Run failing test.** `cargo test code_action_pump_builds_menu`. Expected: FAIL.
- [x] **Step 3: Implement.** Append the same one-file/multi-file undo hint used by rename.
- [x] **Step 4: Run tests.** `cargo test code_action`. Expected: PASS.
- [x] **Step 5: Commit.** `git add src/app.rs && git commit -m "feat: show undo hint after code actions (#96)"`

### Task 4: Dirty close/quit context and save-all

**Files:**
- Modify: `src/app.rs` (`finish_prompt` ConfirmQuit Save branch, new `save_all_dirty`)
- Modify: `src/render.rs` (`ConfirmQuit`, `ConfirmReload` labels)
- Test: `src/app.rs` near `ctrl_q_dirty_prompts_before_quitting` and `close_dirty_asks...`
- Test: `src/render.rs` near `confirm_prompt_renders_on_echo_line`

**Interfaces:**
- Produces: `App::save_all_dirty(&mut self) -> Result<(), String>`

- [x] **Step 1: Write failing tests.** App: quit with two dirty files, cycle to Save, submit; both files contain the edits and `quit == true`. App failure: first dirty file is mode `0o444`, quit Save aborts (`!quit`, error status, both buffers still dirty). Render close: echo contains `close ` + file name + `unsaved changes` + `SAVE`. Render quit: echo contains `quit 2 unsaved buffers` and `SAVE ALL`. Render reload: echo contains `reload ` + file name and `KEEP MINE`.
- [x] **Step 2: Run failing tests.** `cargo test quit_save_all` and `cargo test confirm_prompt`. Expected: FAIL.
- [x] **Step 3: Implement.** Add `save_all_dirty` that saves every dirty document and rebaselines each mtime, returning the first error. Use it for `ConfirmQuit` when `quit_after_confirm` is true; keep the active-only save for close. In render, name the active file for close/reload, show the dirty count and `SAVE ALL`/`DISCARD ALL` for quit, and use `KEEP MINE`/`RELOAD` for the reload choices.
- [x] **Step 4: Run tests.** `cargo test quit_` and `cargo test close_dirty` and `cargo test confirm_`. Expected: PASS.
- [x] **Step 5: Commit.** `git add src/app.rs src/render.rs && git commit -m "fix: make quit save every dirty buffer and name destructive targets (#96)"`

### Task 5: Documentation and full verification

**Files:**
- Modify: `docs/REFERENCE.md` (dirty prompts, replace walkthrough, Ctrl-Q row)
- Modify: `README.md` (rename and code-action result lines)

- [x] **Step 1: Update docs.** State that quit shows `SAVE ALL`/`DISCARD ALL` and saves every dirty buffer; replace shows pattern → replacement and the undo key; rename/code-action status includes the undo hint.
- [x] **Step 2: Run the full suite.** `cargo test`. Expected: all tests pass.
- [x] **Step 3: Run formatting/lint if configured.** `cargo fmt --check` and `cargo clippy --all-targets -- -D warnings` if the repo already uses them.
- [x] **Step 4: Commit.** `git add docs/REFERENCE.md README.md && git commit -m "docs: describe destructive operation feedback (#96)"`
- [ ] **Step 5: Push and open PR.** `git push -u origin feat/destructive-action-feedback`; `gh pr create --title "Strengthen feedback and undo for destructive actions (#96)" --body "..."`. Stop for user review and merge.

# Working on platypus

**platypus** is a mouse-friendly terminal IDE for macOS, written in Go with Bubble Tea. These rules apply to every change, whether a person or a coding agent makes it.

## Test-driven development first

TDD is how every change is made:

1. Write a test for the behaviour you want and watch it fail for the reason you expect.
2. Make the smallest change that makes it pass.
3. Clean up while the tests stay green.

Test what a user sees: drive the model with key and mouse messages and check the rendered view, not private details. Keep tests readable at a glance; prefer named helpers over dense table rows. A bug fix starts with a test that reproduces the bug.

## Vertical slice architecture

Code is organised by feature, not by layer. Each feature is a slice under `internal/` (explorer, tabs, palette, preview, settings, langserver, git, …) that owns its own view, input handling and commands.

- A new feature gets its own package; a change to a feature stays inside its slice.
- `internal/app` is a thin shell: layout, focus, routing and the update loop. Feature logic never goes there.
- Slices share only small building blocks: `internal/ui`, `internal/theme`, `config`.

## Scope

- Make the smallest complete change that solves the task. One fix or feature per pull request.
- No features, options, abstractions or refactors the task didn't ask for.
- Finish everything the change touches: callers, tests, config, docs.
- Reuse what exists before adding anything.
- Features that change behaviour need an agreed issue first; see [CONTRIBUTING.md](CONTRIBUTING.md).

## No magic values

- Icon glyphs go in `config/icons.json`, with a plain stand-in in `config/icons-plain.json`.
- Sizes, gaps and other numbers become named constants.
- New settings go in `config/settings.json` and `config/settings_schema.json`, so they appear in the settings panel.

## Code style

- Names should explain the code. Small functions with one job.
- No comments, except one line for a "why" the code can't show.
- Run `gofmt`. `go vet ./...` must be clean.

## Interface rules

- No F1–F12 bindings; they don't work on Mac keyboards. The Mac delete key arrives as `backspace`.
- Keyboard shortcuts show only in menus (dimmed, right-aligned) and in Settings → Keybindings; never in the status bar or hints.
- Menu labels never end in `…`.
- Design means layout: spacing and gaps before borders or colours.
- Supported terminals: Ghostty, cmux and iTerm2 on macOS.

## Commits and pull requests

- **Commits** use [Conventional Commits](https://www.conventionalcommits.org): `feat(palette): …`, `fix(editor): …`, `docs: …`, `refactor: …`, `chore(demos): …`. Small commits, each saying why, what changed and how it was checked.
- **Pull request titles** are plain words describing the fix or feature, e.g. "Palette finds files by folder name" or "Fix cursor jumping after undo". No Conventional Commits prefix.

## Done means

- The new behaviour has a test, and `go vet ./...` and `go test ./...` pass.
- You ran **platypus** (`make install`) and saw the change work.

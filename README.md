# platypus

A Go terminal editor with platypus's edit-as-home model: typing goes into the buffer by default; `Esc` enters action mode for motions and selection commands.

## Build

```sh
go build -o platypus ./cmd/platypus
./platypus [file-or-directory]
```

## Modes

- **Edit mode is home** — printable keys insert text and replace an active selection.
- **Esc enters Action mode** — arrows and `w`/`b` move, `Shift+arrows` extend selections, `Space` selects a character, `x` selects the line and `X` expands the selection to the line bounds, `y`/`p`/`P` copy and paste after or before, `d`/`c` delete and change, `u`/`U` undo and redo, `f`/`F` jump to characters, and `/` searches with `n`/`N` repeating the last find.
- **Esc exits Action mode** back to Edit mode.

CUA copy/cut/paste with `Ctrl+C` / `Ctrl+X` / `Ctrl+V` works in every mode.

## Default shortcuts

- `Ctrl-S` save
- `Ctrl-Q` quit
- `Ctrl-F` find, `n` / `N` repeat the last find in Action mode
- `Ctrl-Shift-F` search in files
- `Ctrl-P` open file, `Ctrl-T` command palette
- `Ctrl-B` toggle file tree
- `Ctrl-N` new buffer
- `Ctrl-O` suspend to shell
- `Ctrl-\` toggle embedded terminal
- `Ctrl-]` go to definition
- `Alt-H` / `Alt-L` previous and next buffer
- `Alt-Up` / `Alt-Down` move the line up or down, or resize the terminal pane when it is open
- `PgUp` / `PgDown` scroll terminal pane

Settings → Keybindings lists every binding and lets you click to record your own.

## Features

- Mouse-friendly file explorer, tabs, command palette, settings and themes
- Bubble Tea/Lip Gloss terminal UI
- Chroma syntax highlighting
- LSP diagnostics, completion, hover, definition and format-on-save
- Embedded PTY terminal with vt10x rendering and 2000-line scrollback
- Bracketed paste and kitty keyboard enhancement sequences
- Git gutter/diff support, Markdown preview and media previews

## Config

Config lives in `~/.config/platypus/config.toml`, or `$XDG_CONFIG_HOME/platypus/config.toml` when set. Point `PLAT_CONFIG=/path/config.toml` at the file directly; a missing file named by `PLAT_CONFIG` is an error, never silently defaulted. `PLATYPUS_CONFIG` overrides the config directory, where keymaps, themes and icons live beside it as JSON.

Set `PLATYPUS_KEYDEBUG=1` to show raw key names in the status bar.

## License

GPL-3.0. Source and license: [`LICENSE`](LICENSE).

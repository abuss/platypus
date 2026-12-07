# platypus

A Go terminal editor forked from [`tie`](https://github.com/haris-rancevas/tie), with platypus's edit-as-home model: typing goes into the buffer by default; `Esc` enters action mode for motions and selection commands.

## Build

```sh
go build -o platypus ./cmd/platypus
./platypus [file-or-directory]
```

## Modes

- **Edit** — printable keys insert text. Global shortcuts still dispatch.
- **Action** — arrow keys move or select, `w`/`b` move by word, `f` starts a character jump, `i`/`l`/`e` select word/line/expand, `d` deletes selection, `y` copies, `c` changes, and `g` starts goto prefix.
- `Esc` switches Edit ↔ Action.

## Default shortcuts

- `Ctrl-S` save
- `Ctrl-Q` quit
- `Ctrl-F` find
- `Ctrl-B` toggle file tree
- `Ctrl-P` command palette
- `Ctrl-N` new buffer
- `Ctrl-O` suspend to shell
- `Ctrl-\` toggle embedded terminal
- `Alt-Up` / `Alt-Down` resize terminal pane
- `PgUp` / `PgDown` scroll terminal pane

## Features

- Mouse-friendly file explorer, tabs, command palette, settings and themes
- Bubble Tea/Lip Gloss terminal UI
- Chroma syntax highlighting
- LSP diagnostics, completion, hover, definition and format-on-save
- Embedded PTY terminal with vt10x rendering and 2000-line scrollback
- Bracketed paste and kitty keyboard enhancement sequences
- Git gutter/diff support, Markdown preview and media previews inherited from tie

## Config

Config lives in `~/.config/platypus/config.json`, or `$XDG_CONFIG_HOME/platypus/config.json` when set. Override the directory with `PLATYPUS_CONFIG`.

Set `PLATYPUS_KEYDEBUG=1` to show raw key names in the status bar.

## License

GPL-3.0, inherited from tie. Source and license: [`LICENSE`](LICENSE).

# Configuration

Settings live in `~/.config/platypus/` (or `$XDG_CONFIG_HOME/platypus/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else keeps its default.

| File | Holds |
|---|---|
| `settings.json` | syntax theme, tab width, word wrap, explorer width, hidden files, media quality, status bar layout, … |
| `keymap.json` | keybindings for the editor, explorer and everywhere else |
| `icons.json` | file icons by name and extension, and interface glyphs |
| `icons-plain.json` | the plain symbol drawn for each icon in terminals without Nerd Font symbols (see [Icons](../README.md#icons)) |
| `languages.json` | language servers, how to install them, which file extensions use them, settings sent to each server, and `plainText`: file names and extensions that open as plain text when platypus has no colours for them |
| `snippets.json` | your own snippets, per language, in the VS Code format, e.g. `"typescript": { "log": { "prefix": "lg", "body": "console.log($1)" } }`; they add to the bundled [friendly-snippets](https://github.com/rafamadriz/friendly-snippets) and replace any with the same prefix |
| `menus.json` | menu bar, right-click menus and the command palette's commands |
| `theme.json` | editor colors; set only the ones you want to change |
| `themes/<name>.toml` | whole color themes, `[ui]` and `[syntax]` sections; picked by `theme = "<name>"` in the `[editor]` section of `config.toml`, with `[theme.ui]`/`[theme.syntax]` in `config.toml` overriding single colors on top |

The defaults are in [`config/`](../config).

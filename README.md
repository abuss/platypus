<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark.gif">
    <img src="docs/logo-light.gif" alt="tie" height="80">
  </picture>
</p>

<p align="center">A fast, mouse-friendly code editor for your terminal.</p>

<p align="center">
  <a href="https://github.com/haris-rancevas/tie/releases/latest"><img src="https://img.shields.io/github/v/release/haris-rancevas/tie" alt="Latest release"></a>
  <a href="https://github.com/haris-rancevas/tie/actions/workflows/test.yml"><img src="https://img.shields.io/github/actions/workflow/status/haris-rancevas/tie/test.yml?branch=main&label=tests" alt="Tests"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/haris-rancevas/tie?logo=go&logoColor=white" alt="Go version">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-blue" alt="License: GPL-3.0"></a>
  <br>
  <img src="https://img.shields.io/badge/platform-macOS-black?logo=apple&logoColor=white" alt="Platform: macOS">
  <a href="#install"><img src="https://img.shields.io/badge/works%20best%20in-Ghostty%20%C2%B7%20cmux-3551F3" alt="Works best in Ghostty and cmux"></a>
</p>

<p align="center"><img src="docs/media/hero.gif" width="75%" alt="Typing &quot;tie .&quot; in a terminal, opening foo.go from the explorer, then switching the syntax theme from the palette"></p>

**tie** is an IDE for people who live in the terminal but don’t want to learn Vim. Tabs, a file explorer, autocomplete, go to definition and the rest of the basics work out of the box, all with mouse support. One small binary, nothing to configure.

## Features

<table>
<tr>
<td width="50%" valign="top">
<h3>Command palette</h3>
<p>One box for files, <kbd>&gt;</kbd> commands and settings, <kbd>@</kbd> symbols, <kbd>#</kbd> tabs, <kbd>:</kbd> lines and <kbd>%</kbd> text in every file.</p>
<img src="docs/media/palette.gif" alt="Opening foo.go from the palette, setting the tab width to 8 so its indentation widens, then jumping to Greet with @">
</td>
<td width="50%" valign="top">
<h3>Language servers</h3>
<p>Documentation on hover and go to definition with <kbd>ctrl</kbd> + click.</p>
<img src="docs/media/lsp.gif" alt="Hovering Greet with the mouse for its documentation, then ctrl+clicking to its definition in foo.go">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Suggestions</h3>
<p>Suggestions with signatures and snippets as you type, alongside syntax highlighting, word wrap, undo/redo, find and mouse selection.</p>
<img src="docs/media/complete.gif" alt="Typing bar. to list its functions with their docs, accepting Longest, then filling in its argument with the signature shown above">
</td>
<td width="50%" valign="top">
<h3>Problems</h3>
<p>Errors and warnings in the gutter, at the end of the line, and as counts on tabs, the explorer and the footer.</p>
<img src="docs/media/problems.gif" alt="Calling an undefined function in main.go gives an error and a self-assignment in bar.go gives a warning; both show in the gutter, on the tabs and in the explorer, and hovering the warning shows its message">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Explorer and tabs</h3>
<p>File icons, git status, problem counts, live updates and right-click actions; tabs drag to reorder and open as previews.</p>
<img src="docs/media/explorer.gif" alt="Clicking folders open, opening bar.go, then creating notes.md from the right-click menu">
</td>
<td width="50%" valign="top">
<h3>Git</h3>
<p>Changed lines in the gutter, the branch in the footer, and the diff of the current file.</p>
<img src="docs/media/diff.gif" alt="Editing foo.go, saving from the File menu, then opening its diff from the View menu">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Themes and settings</h3>
<p>Syntax themes apply live while you browse them, and every keybinding can be changed from the same panel.</p>
<img src="docs/media/settings.gif" alt="Opening settings from the File menu, previewing syntax themes by hovering the dropdown, then the Suggestions section">
</td>
<td width="50%" valign="top">
<h3>Previews</h3>
<p>Markdown and JSON open rendered; images, GIFs and SVG show inline.</p>
<img src="docs/media/markdown.gif" alt="Opening README.md rendered with its image, switching between code and preview from the tab bar, then opening logo.png">
</td>
</tr>
</table>

## Install

> [!WARNING]
> **tie** currently supports the [Ghostty](https://ghostty.org), [cmux](https://cmux.com) and [iTerm2](https://iterm2.com) macOS terminals. Other terminals might not work as expected yet, but support will expand.

### Prebuilt binary

```sh
mkdir -p ~/.local/bin && curl -fsSL "https://github.com/haris-rancevas/tie/releases/latest/download/tie_Darwin_$(uname -m).tar.gz" | tar -xz -C ~/.local/bin tie
```

This downloads the latest [release](https://github.com/haris-rancevas/tie/releases/latest) for your Mac into `~/.local/bin`. File icons work out of the box in Ghostty and cmux; iTerm2 needs a [font](#icons) first.

### From source

You need Go 1.27 or newer.

```sh
tmp=$(mktemp -d) && git clone --depth 1 https://github.com/haris-rancevas/tie.git "$tmp" && make -C "$tmp" install; rm -rf "$tmp"
```

This builds **tie** in a temporary folder, puts the `tie` binary in `~/.local/bin`, then removes the folder. Add `BIN_DIR=/some/dir` after `install` to install somewhere else.

### Icons

File icons come from [Nerd Fonts](https://www.nerdfonts.com/). Terminals that cannot draw them get plain symbols instead. Restart **tie** after changing a font.

| Terminal | What to do |
| --- | --- |
| Ghostty, cmux | Nothing, they ship the icons. |
| iTerm2 | Run `brew install --cask font-symbols-only-nerd-font`, then in **Settings → Profiles → Text** tick **Use a different font for non-ASCII text** and pick **Symbols Nerd Font Mono**. Your text font stays as it is. |

### Optional extras

Autocomplete, errors and go to definition come from language servers. **tie** starts the right one when you open a file:

- <img src="https://img.shields.io/badge/-555?logo=go&logoColor=white" alt="Go" align="absmiddle"> [gopls](https://github.com/golang/tools/tree/master/gopls)
- <img src="https://img.shields.io/badge/-555?logo=rust&logoColor=white" alt="Rust" align="absmiddle"> [rust-analyzer](https://github.com/rust-lang/rust-analyzer)
- <img src="https://img.shields.io/badge/-555?logo=typescript&logoColor=white" alt="TypeScript" align="absmiddle"> <img src="https://img.shields.io/badge/-555?logo=javascript&logoColor=white" alt="JavaScript" align="absmiddle"> [typescript-language-server](https://github.com/typescript-language-server/typescript-language-server)
- <img src="https://img.shields.io/badge/-555?logo=python&logoColor=white" alt="Python" align="absmiddle"> [pyright](https://github.com/microsoft/pyright)
- <img src="https://img.shields.io/badge/-555?logo=c&logoColor=white" alt="C" align="absmiddle"> <img src="https://img.shields.io/badge/-555?logo=cplusplus&logoColor=white" alt="C++" align="absmiddle"> [clangd](https://github.com/clangd/clangd)
- <img src="https://img.shields.io/badge/-555?logo=lua&logoColor=white" alt="Lua" align="absmiddle"> [lua-language-server](https://github.com/LuaLS/lua-language-server)
- <img src="https://img.shields.io/badge/-555?logo=zig&logoColor=white" alt="Zig" align="absmiddle"> [zls](https://github.com/zigtools/zls)

If one is missing, **tie** prompts you to install it.

## Getting started

Open the current folder:

```sh
tie
```

Open another folder:

```sh
tie ~/code/project
```

Shortcuts match desktop IDEs, with <kbd>ctrl</kbd> instead of <kbd>cmd</kbd>. See them all in Settings → Keybindings.

## Configuration

Settings live in `~/.config/tie/`. The settings modal writes them for you; see [docs/configuration.md](docs/configuration.md) to edit them by hand.

## Media files

Images, GIFs and SVG open in their own tab in Ghostty and cmux. In other terminals the tab shows the file's type and size instead. Images inside rendered Markdown also show in iTerm2. Videos aren't played in any terminal. Media files over 1 MB don't open, to keep tie quick. Other files open as text when tie knows their format; anything else says its format isn't supported.

| | Images and SVG | GIFs | Images in Markdown |
| --- | --- | --- | --- |
| Ghostty | ✓ | ✓ | ✓ |
| cmux | ✓ | ✓ | ✓ |
| iTerm2 | | | ✓ |

## Credits

**tie** is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the interface, [Glamour](https://github.com/charmbracelet/glamour) for Markdown, [Chroma](https://github.com/alecthomas/chroma) for syntax highlighting, [Nerd Fonts](https://www.nerdfonts.com/) for icons, [fsnotify](https://github.com/fsnotify/fsnotify) for live file updates, [sahilm/fuzzy](https://github.com/sahilm/fuzzy) for palette search and suggestions, [oksvg](https://github.com/srwiley/oksvg) for SVG and [friendly-snippets](https://github.com/rafamadriz/friendly-snippets) for snippets.

---

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark.gif">
    <img src="docs/logo-light.gif" alt="tie" height="72">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/haris-rancevas/tie/issues/new">Report a bug</a> ·
  <a href="https://github.com/haris-rancevas/tie/issues/new">Request a feature</a> ·
  <a href="CONTRIBUTING.md">Contribute</a> ·
  <a href="https://github.com/haris-rancevas/tie/releases">Releases</a>
</p>

<p align="center">Released under <a href="LICENSE">GPL-3.0</a>.</p>

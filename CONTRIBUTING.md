# Contributing to platypus

Thanks for helping. **platypus** stays small on purpose, so contributions are welcome when they are small too.

## Before you start

- **Small fixes** (a typo, an obvious bug): open a pull request straight away.
- **Anything else** (a feature, a change in behaviour, a new setting): [open an issue](https://github.com/abuss/platypus/issues/new) first and agree on it, so your work isn't wasted.

## Keep it small

One fix or one feature per pull request. Split bigger work into steps that each make sense on their own, and leave out refactors, renames or extras the change doesn't need. A reviewer should be able to read the whole diff in one sitting.

## Coding standards

The standards live in [AGENTS.md](AGENTS.md), written so both people and coding agents can follow them. Read it before your first change. In short:

- **Test-driven development** is the primary way to work: a failing test first, then the code.
- **Vertical slice architecture**: each feature lives in its own package under `internal/`.
- **Small, complete changes** with no extras.

## Using an AI agent

Agents are welcome: about 90% of platypus's code was written with AI, so a pull request made with an agent is judged like any other. Coding agents read [AGENTS.md](AGENTS.md) automatically. You stay responsible for the result:

- run the change yourself, in the app and with the checks below;
- read and understand every line before you open the pull request;
- tick the "Made with an AI agent" box in the pull request.

## Run it locally

You need macOS and Go (version in `go.mod`).

```sh
make install       # builds platypus into ~/.local/bin
go vet ./...       # the same checks CI runs
go test ./...
```

Try your change in Ghostty, cmux or iTerm2. If it changes something shown in the README previews, re-record them with `make demos`.

## Pull requests

- **Title**: plain words describing the fix or feature, e.g. "Palette finds files by folder name" or "Fix cursor jumping after undo".
- **Commits**: [Conventional Commits](https://www.conventionalcommits.org), e.g. `feat(palette): …`, `fix(editor): …`, `docs: …`.
- **Description**: what changed, why, and how you checked it. Add a screenshot for anything visible.
- **Checks**: CI runs `go vet` and `go test` on every pull request; it must pass.

## License

By contributing you agree that your work is released under [GPL-3.0](LICENSE), like the rest of **platypus**.

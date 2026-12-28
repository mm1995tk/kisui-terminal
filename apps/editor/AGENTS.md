# AGENTS.md

Instructions for coding agents working in `apps/editor/`, on top of the [AGENTS.md of the repository](../../AGENTS.md) (one Go module, one flake and one CI are shared with kisui-terminal). Paths below are relative to `apps/editor/` unless they say otherwise. Humans: see [CONTRIBUTING.md](CONTRIBUTING.md) and the "Development" section of the [README](README.md).

## Project

- shijimi-editor is a terminal IDE written in Go. The binary is `shj`; its entry is `cmd/shj` at the root of the repository (`cmd/shijimi` is the same under the older name), which only calls `cli.Main` of `ui/cli`. The code depends in one direction, `ui/*` -> `internal/*` -> `core`: `internal/core/` is the editor itself (no UI), and `ui/` holds what a person meets: `ui/cli` (the command: its arguments, and which UI they start), `ui/tui` (the screen in a terminal), `ui/gui/backend` (the editor in a pane of kisui-terminal: it sends the screen as messages to the window), `ui/gui/frontend` (the TypeScript the window draws them with) and `ui/gui/schema` (the types of those messages, in Go and in TypeScript, both written by hand: change the two together; see [docs/design/gui-screen.md](docs/design/gui-screen.md)). The rest of `internal/` is what these share: the arguments (`args`), what others reach a running editor through (`reach`), the version and the channel (`buildinfo`), the settings of the UIs and what the core is told about the build (`config`), and the text in each language (`i18n`). It imports no UI, `core` does not import it, and `ui/gui/backend` imports no terminal library (`internal/core/deps_test.go`). kisui-terminal, the desktop app that runs `shj` in its panes, is at the root of this repository. `apps/editor/` imports nothing of it (`ui/cli/deps_test.go`), and it imports only `ui/gui/backend` of `apps/editor/`; a `shj` in a terminal and kisui-terminal meet through `docs/design/kisui-shj-protocol.md`, and the types are copied on both sides (`internal/core/internal/base/ctl` here). A package under `internal/` is for its owner's tree only.
- Call it **shijimi-editor** in user-facing text (README, manual, home page, release notes). Do not shorten it to "shijimi".

## Before you finish a change

Run these from the Nix devShell, at the root of the repository:

```sh
go test ./apps/editor/... ./cmd/...           # must pass
golangci-lint run ./apps/editor/... ./cmd/... # must report 0 issues (.golangci.yml)
nix fmt                                       # must leave no changes
```

## Rules that CI or tests enforce

- **Shared with kisui-terminal**: the rules on the version of Go, the dependencies, the hints of the language servers, exhaustive switches and struct literals are in [AGENTS.md of the repository](../../AGENTS.md).
- **UI strings**: code contains no UI text. Add a key to both `internal/i18n/en.go` and `internal/i18n/ja.go` and use `i18n.T("key")`. A test fails when the two tables differ.
  **Names of operations stay in English in the Japanese screen** (convention 8 below): the leaves and groups of the Space tree, the operations of the `?` lists, the entries of the command palette and the keys beside them, the key hints (`select`, `cancel`, `Enter:open`, and so on), buttons, and the headings of windows and guides, and the labels of their fields. Only sentences (hints, notices, errors, confirmations, descriptions) are Japanese. A key is a name of an operation if the word names the operation. Which keys are names of operations is decided in `internal/i18n/opnames.go`: by the prefix of the key (`operationNamePrefixes`, for example `space.`, `areakey.`, `cmd.`) and by a list of the other keys (`operationNameKeys`). Give a new key of a kind that has a prefix that prefix (a sentence must not take it), and add any other name of an operation to `operationNameKeys`. For those keys write the same English text in `ja.go` as in `en.go`; `internal/i18n/i18n_test.go` fails when they differ, and `ui/tui/i18n_test.go` fails when a label of the Space tree, of a `?` list or of the command palette is not in the table.
- **Closed interfaces** (exhaustive switches): the ones marked `//sumtype:decl` are `Event`, `Effect` and `lspReply` in `core`, `Event` in `internal/core/internal/base/keys`, and `Outcome` in the packages of `internal/core/internal/feature`.
- **Every field in a struct literal, in tests of `ui/`**: they cannot write a `core.Core` literal (some of its fields have types that `ui/` cannot name), so they make one with `New` (see `appWithTabs` in `ui/tui/testhelp_test.go`).
- **How values are written** (`internal/stylecheck`, a test that type-checks every package): a struct literal names its fields (`T{A: 1}`, never `T{1}`), and a pointer to a new struct is taken from a variable (`x := T{...}` and `&x`, never `&T{...}`; `new(T)` and `var x T` are fine). A struct made in a function gets its fields where it is made: after `var x T`, `x := T{...}` or `x := new(T)`, no `x.F = ...` follows; work the values out first, then write the literal.
- **Layers of core** (`internal/core/deps_test.go`): `core` is the only package of the editor that `ui/` and the rest of `internal/` import (their tests may import `internal/core/coretest` too). The parts lie under `internal/core/internal`, in three folders, and the imports go one way, `core` -> `feature` and `port` -> `base`:
  - `internal/core/internal/feature`: one package for each feature, with its state, what it does, the values it gives back and the types the UI draws it from. A feature does not import another feature, nor `port`; what crosses two of them is connected by `core`. It opens no tab, moves no focus and writes no status line either: its methods change its own state and give back what is left to do as values (`Outcome`, a closed interface of the package), and one function of `core` does it (`searched` for `search`, `agentDid` for `agent`, `diffDid` for `gitdiff`).
  - `internal/core/internal/port`: the connections to the outside (the language servers, the code hosts, the clipboard, the servers the editor runs). Only `core` imports it, and uses its types as they are, with no interface in between. It is not `core.Port` (`internal/core/port.go`), which is what `core` asks of the UI (`docs/design/gui-protocol.md`, section 1).
  - `internal/core/internal/base`: what the others share, one package for each concern. What decides whether something goes here is not how many use it but whether it can be written without `core`, `feature` and `port`. Packages of `base` may import one another.
- **What the UIs may use of the parts** goes in `internal/core/api_<package>.go`, one file for each package under `internal/core/internal` it comes from: aliases of types, constants, and functions that only pass their arguments on. What does more goes to another file of `core`. `internal/core/deps_test.go` checks it.
- **Helpers for tests** (`internal/core/deps_test.go`): a function that only tests use is exported from its package under `internal/core/internal/`, and the tests of `core` call it there. The tests of `ui/` cannot import `internal/core/internal/`, so `internal/core/coretest` hands them what `core` has no public name for; look for a public name first. Only `_test.go` files import `internal/core/coretest` and the fakes that lie under the package they stand in for (`internal/core/internal/port/lsp/lsptest`, `internal/core/internal/port/prhost/glabfake`); the name of such a package ends in `test` or `fake`.
- **Manual**: each page in `website/manual/docs/` exists as `name.en.md` and `name.ja.md`. When you change one, change the other in the same change. `website/manual/check-translations.sh origin/main` checks it, and CI runs it on pull requests (`.github/workflows/shijimi-editor-website.yml` of the repository).

## Conventions

- **Key operations** (the policy; code that does not yet follow it is brought in line by separate issues):
  1. **Operations go in the Space tree.** Give an operation a key under `Space` (the Space of Helix-mode Normal mode). Put only the operations used most often on the first level and the rest under groups, so the first level stays short and its guide stays readable. An operation that points at a place on the screen (dragging a border, clicking) may be mouse-only.
  2. **People do not type commands.** `:` opens no command line. The commands (`ExecCommand`) stay for `[keys.*]` in `config.toml` and for `shj exec`, and an operation that has a command also gets a key in the Space tree.
  3. **Keep the default shortcuts (keys that skip `Space`) few.** The defaults are only `Ctrl+S` (save), `Ctrl+Q` (quit) and ``Ctrl+` `` (show or hide the terminal; it is needed to leave the terminal panel). Users add shortcuts for the operations they use often in `[keys.*]` of `config.toml`.
  4. **One shortcut per operation.** Do not give the same operation two shortcuts under different names. (A Space-tree key plus one shortcut is fine.)
  5. **Keep the hands on the home position.** Directions and stepping are `h` `j` `k` `l`. Choosing a row of a list is `Ctrl+J` / `Ctrl+K` (`Down` / `Up` stay too). Do not add new Emacs-style keys (`Ctrl+N` / `Ctrl+P`).
  6. **Keys of a place go in that place's `?` list.** A key that works only while a place has focus (the file tree, CHANGES, a review card) does not overlap the Space tree; list it in what `?` shows in that place. Keys inside the editor (`K` for hover, `Ctrl+C` for a line comment, and so on) are keys of a place too, and do not overlap the Space tree.
  7. **One table makes both the guide and the keys.** The guide of the Space tree and the keys it actually accepts come from one definition.
  8. **Names of operations stay in English in the Japanese screen.** The operations in the Space menu, the `?` lists and the command palette, the key hints (`select`, `cancel`, and so on), and the headings of windows and guides are English even when the UI language is Japanese, so that the user and a coding agent point at an operation with the same word. Only sentences (hints, notices, errors, confirmations, descriptions) are Japanese.
- `README.md` and `README.ja.md` describe the same things. When you change one, change the other.
- One pull request is one change. Describe what changed and why, and link the issue if there is one.
- Commit messages and pull request text may be in Japanese or English. The existing history is in Japanese.
- Features and behavior changes need an agreed issue first (see CONTRIBUTING.md). Bug fixes do not.

## Releasing

- shj is released together with kisui-terminal, from the same commit, by `nightly.yml` and `release.yml`. Read [docs/releasing.md](docs/releasing.md) before you run either: how to choose the version of shj (the input `shj_bump`) is there.
- The tags and the branch of shj carry its name (`shj-v<version>`, `shj-nightly`, `shj-release`), because `v<version>` and `nightly` are kisui-terminal's. A Release of shj never gets the "Latest" mark: the updater of kisui-terminal follows it.
- The version is in `internal/buildinfo/VERSION` and nowhere else. Only the release workflow raises it.
- The rest (the input `ref`, the `diagnosed` branch, what to do when a request and the procedure disagree) is in [AGENTS.md of the repository](../../AGENTS.md).

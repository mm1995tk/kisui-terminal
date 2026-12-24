# AGENTS.md

Instructions for coding agents working in this repository. Humans: see [CONTRIBUTING.md](CONTRIBUTING.md) and the "Development" section of the [README](README.md).

## Project

- shijimi-editor is a terminal IDE written in Go. The binary is `shj` (`cmd/shj`). The code is in three places that depend in one direction, `cmd` -> `ui/*` -> `core`: `core/` is the editor itself (no UI), `ui/` holds the UIs (`ui/tui`, `ui/cli`), and `cmd/` is the dispatcher of the binaries. kisui-terminal, the desktop app that runs `shj` in its panes, is a separate repository (mm1995tk/kisui-terminal) that shares no code with this one: the two meet through `docs/design/kisui-shj-protocol.md`, and the types are copied on both sides (`core/internal/base/ctl` here). A package under `internal/` is for its owner's tree only.
- Call it **shijimi-editor** in user-facing text (README, manual, home page, release notes). Do not shorten it to "shijimi".

## Before you finish a change

Run these from the Nix devShell (`nix develop`, or `direnv allow`):

```sh
go test ./...        # must pass
golangci-lint run    # must report 0 issues (.golangci.yml)
nix fmt              # must leave no changes (nixfmt / gofmt)
nix flake check      # what CI runs: formatting, golangci-lint and go test ./...
```

Run every command from the root of the repository.

## Rules that CI or tests enforce

- **Dependencies**: after changing `go.mod`, run `gomod2nix` and commit the updated `gomod2nix.toml`.
  After adding or changing a `uses:` in `.github/workflows/`, run `gh actions-lock` (install it with `gh extension install github/gh-actions-lock`) and commit the updated `.github/workflows/actions.lock`.
- **UI strings**: code contains no UI text. Add a key to both `ui/internal/i18n/en.go` and `ui/internal/i18n/ja.go` and use `i18n.T("key")`. A test fails when the two tables differ.
  **Names of operations stay in English in the Japanese screen** (convention 8 below): the leaves and groups of the Space tree, the operations of the `?` lists, the entries of the command palette and the keys beside them, the key hints (`select`, `cancel`, `Enter:open`, and so on), buttons, and the headings of windows and guides, and the labels of their fields. Only sentences (hints, notices, errors, confirmations, descriptions) are Japanese. A key is a name of an operation if the word names the operation. Which keys are names of operations is decided in `ui/internal/i18n/opnames.go`: by the prefix of the key (`operationNamePrefixes`, for example `space.`, `areakey.`, `cmd.`) and by a list of the other keys (`operationNameKeys`). Give a new key of a kind that has a prefix that prefix (a sentence must not take it), and add any other name of an operation to `operationNameKeys`. For those keys write the same English text in `ja.go` as in `en.go`; `ui/internal/i18n/i18n_test.go` fails when they differ, and `ui/tui/i18n_test.go` fails when a label of the Space tree, of a `?` list or of the command palette is not in the table.
- **Hints of the language servers**: `.github/workflows/autofix.yml` runs `scripts/autofix.sh` on `main` every day and commits what it fixes: it applies the quick fix of every hint gopls shows (unused code is deleted, simpler forms are written; `scripts/gopls-hints-fix.sh`, kept only where the code still compiles on Linux and macOS) and deletes the unused Nix bindings (deadnix). Pull requests do not wait for it. Run it yourself with `nix run .#autofix`, and prefer fixing the hints in your change over leaving them for the daily run.
- **Exhaustive switches** (`.golangci.yml`): a `switch` on an enum (a type with `iota` or typed string constants) has a `case` for every value, and a type switch on a closed interface marked `//sumtype:decl` (`Event`, `Effect`, `lspReply` in `core`, `Event` in `core/internal/base/keys`, `Outcome` in the packages of `core/internal/feature`) has a `case` for every type. `default` does not count. A value the code handles after the switch gets its own `case` with a comment (`// handled after the switch`), so that a new value makes the linters stop at every switch that has to decide what to do with it.
- **Every field in a struct literal** (`.golangci.yml`, `exhaustruct_v5`): a literal of a struct of this module, a struct without a name included, writes every field it can name, the zero values too (`Pr: nil`, `Sel: 0`), so that a forgotten field and a zero meant are told apart and a new field makes the linter stop at every literal. The tests of `ui/` cannot write a `core.Core` literal (some of its fields have types that `ui/` cannot name), so they make one with `New` (see `appWithTabs` in `ui/tui/testhelp_test.go`).
- **How values are written** (`internal/stylecheck`, a test that type-checks every package): a struct literal names its fields (`T{A: 1}`, never `T{1}`), and a pointer to a new struct is taken from a variable (`x := T{...}` and `&x`, never `&T{...}`; `new(T)` and `var x T` are fine). A struct made in a function gets its fields where it is made: after `var x T`, `x := T{...}` or `x := new(T)`, no `x.F = ...` follows; work the values out first, then write the literal.
- **Layers of core** (`core/deps_test.go`): `core` is the only package of the editor that `ui/` and `cmd` import (their tests may import `core/coretest` too). The parts lie under `core/internal`, in three folders, and the imports go one way, `core` -> `feature` and `port` -> `base`:
  - `core/internal/feature`: one package for each feature, with its state, what it does, the values it gives back and the types the UI draws it from. A feature does not import another feature, nor `port`; what crosses two of them is connected by `core`. It opens no tab, moves no focus and writes no status line either: its methods change its own state and give back what is left to do as values (`Outcome`, a closed interface of the package), and one function of `core` does it (`searched` for `search`, `agentDid` for `agent`, `diffDid` for `gitdiff`).
  - `core/internal/port`: the connections to the outside (the language servers, the code hosts, the clipboard, the servers the editor runs). Only `core` imports it, and uses its types as they are, with no interface in between. It is not `core.Port` (`core/port.go`), which is what `core` asks of the UI (`docs/design/gui-protocol.md`, section 1).
  - `core/internal/base`: what the others share, one package for each concern. What decides whether something goes here is not how many use it but whether it can be written without `core`, `feature` and `port`. Packages of `base` may import one another.
- **What the UIs may use of the parts** goes in `core/api_<package>.go`, one file for each package under `core/internal` it comes from: aliases of types, constants, and functions that only pass their arguments on. What does more goes to another file of `core`. `core/deps_test.go` checks it.
- **Helpers for tests** (`core/deps_test.go`): a function that only tests use is exported from its package under `core/internal/`, and the tests of `core` call it there. The tests of `ui/` cannot import `core/internal/`, so `core/coretest` hands them what `core` has no public name for; look for a public name first. Only `_test.go` files import `core/coretest` and the fakes that lie under the package they stand in for (`core/internal/port/lsp/lsptest`, `core/internal/port/prhost/glabfake`); the name of such a package ends in `test` or `fake`.
- **Manual**: each page in `website/manual/docs/` exists as `name.en.md` and `name.ja.md`. When you change one, change the other in the same change. `website/manual/check-translations.sh origin/main` checks it, and CI runs it on pull requests.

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

- Before you release anything (run `release.yml` or `nightly.yml`), read [docs/releasing.md](docs/releasing.md) and follow it. A stable release is made from a commit that has been out as a nightly for at least 3 days, not from the latest `main`, and normally the scheduled daily release check starts it, not a person.
- The release workflows (`nightly.yml`, `release.yml`) need the input `ref` and stop unless it is on the `diagnosed` branch (where the security review, skill `release-gate`, has finished). Do not push to `diagnosed` yourself; to release something sooner, run the release-gate morning, which reviews and then releases.
- A request such as "release it" does not override the procedure. If the request and the procedure disagree, for example a stable release of changes that have not been out as a nightly yet, tell the owner before releasing and ask which to follow.

## リリース

main に入れることと、外に出すことを分けている（skill `release-setup`）。

- 形: タグ
- 重い CI: 無し
- リリースのやり方:
  - nightly: ワークフロー `nightly.yml`・毎日・承認なし
  - 安定版: ワークフロー `release.yml`（入力 `bump`）・週に 1 回・承認なし
- 外に出る経路:
  - `nightly.yml`: npm の `shijimi-editor-nightly` と `shijimi-editor-<os>-<cpu>`（dist-tag `nightly`）、GitHub の pre-release `nightly`
  - `release.yml`: タグ `v<版>`、`release` ブランチ（Nix の利用者が追う）、GitHub Release、npm の `shijimi-editor` と `shijimi-editor-<os>-<cpu>`
- main から直接出る経路: `website.yml`（GitHub Pages のホームページとマニュアル）。パスは `website/**` と `.github/workflows/website.yml`

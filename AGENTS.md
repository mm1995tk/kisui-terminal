# AGENTS.md

Instructions for coding agents working in this repository. Humans: see [CONTRIBUTING.md](CONTRIBUTING.md) and the "Development" section of the [README](README.md).

## Project

- kisui-terminal is a terminal-centered workspace (a desktop app, Tauri) that works closely with shijimi-editor. `ui/gui/` is the window: the web UI (Solid + TypeScript) in `ui/gui/src/` and the Tauri shell (Rust) in `ui/gui/src-tauri/`. `kisui` (Go) is its server, laid out as shijimi-editor is: `cmd/kisui` is only its `main`, `ui/cli` its commands (`kisui serve` / `kisui attach` and the rest), and `core/` what they run (`server/`, `attach/`, `relay/`, `proxy/`, `config/`, kisui's own copy of what it shares with `shj` (`ctl/`), and in `core/internal/` the parts only `core/` uses). A package that `ui/cli` uses must be directly under `core/`, because Go does not let `ui/` import `core/internal/`. `dict/` is every sentence kisui shows, in each language; both `ui/cli` and `core/` use it, and it imports no other package of this repository. `emulator/` is the Rust that wraps coneko-term into the wasm `kisui serve` runs. `go.mod`, `package.json` and `Cargo.toml` stay at the root. `extension/` is the Firefox extension that hands a passkey login back to the built-in browser (`docs/browser-extension.md`).
- Call it **kisui-terminal** in user-facing text (README, release notes). The editor is **shijimi-editor** (its binary is `shj`); do not shorten it to "shijimi".
- kisui-terminal imports no Go code of shijimi-editor, and shijimi-editor none of kisui-terminal. They meet through the agreement in `docs/protocol.md`; the types are copied on both sides (`core/ctl` on both sides). Keep it that way (a test, `ui/cli/deps_test.go`, fails otherwise). Add a feature to the agreement by adding a field or a request; see `docs/protocol.md` for when the version goes up.
- The `shj` kisui-terminal ships is the one shijimi-editor released (the flake input `shijimi-editor`, or the Release that `packaging/fetch-shj.sh` downloads). This repository does not build `shj`.

## Before you finish a change

Run these from the Nix devShell (`nix develop`, or `direnv allow`):

```sh
go test ./...        # must pass
golangci-lint run    # must report 0 issues (.golangci.yml)
npm test             # the web UI
npm run test:extension  # the browser extension (extension/)
cargo test           # the Tauri shell
nix fmt              # must leave no changes (nixfmt / gofmt / taplo / rustfmt / prettier)
nix flake check      # what CI runs: formatting, golangci-lint, go test ./..., the build (cargo test), npm test and the extension
```

Run every command from the root of the repository. `go.mod`, `package.json` and `Cargo.toml` (a workspace whose member is `ui/gui/src-tauri`) are all there. Do not `cd` into `ui/gui/`.

## Rules that CI or tests enforce

- **Dependencies**: after changing `go.mod`, run `gomod2nix` and commit the updated `gomod2nix.toml`.
  `package-lock.json` needs no generated file: the Nix build reads it directly (`importNpmLock` in `packaging/nix/kisui-terminal.nix`).
  After adding or changing a `uses:` in `.github/workflows/`, run `gh actions-lock` (install it with `gh extension install github/gh-actions-lock`) and commit the updated `.github/workflows/actions.lock`.
- **Hints of the language servers**: `.github/workflows/autofix.yml` runs `scripts/autofix.sh` on `main` every day and commits what it fixes: the quick fix of every hint gopls shows (unused code is deleted, simpler forms are written; `scripts/gopls-hints-fix.sh`, kept only where the code still compiles on Linux and macOS), the unused imports of TypeScript (the language server's "Remove Unused Imports"), the machine-applicable suggestions of clippy, and the unused Nix bindings (deadnix). Pull requests do not wait for it. Run it yourself in the devShell (`npm ci`, then `scripts/autofix.sh`), and prefer fixing the hints in your change over leaving them for the daily run.
- **Known vulnerabilities in dependencies**: `.github/workflows/audit.yml` runs `cargo audit` and `npm audit` on every pull request, on main, and once a day (run them yourself with `nix develop --command cargo audit` / `nix develop --command npm audit`). It fails on a vulnerability, not on a warning (unmaintained, unsound, yanked). Fix it by raising the dependency. Only when it cannot be raised, add the advisory to `ignore` in `.cargo/audit.toml`, with the reason and a date to look at it again. When the package that pulls in a vulnerable npm package does not accept the fixed version, raise it with `overrides` in `package.json`. Dependabot does not raise an override; remove it when the parent package accepts a fixed version (now: `parse5`, because `babel-plugin-jsx-dom-expressions` only accepts `^7.1.2` and the fix is in 8.1.1).
- **Dependencies that Dependabot leaves alone** (the `ignore` lists in `.github/dependabot.yml`; the CI of a pull request cannot check them). Raise them by hand, and `audit.yml` tells you when one has a vulnerability:
  - The macOS-only crates (`[target.'cfg(target_os = "macos")'.dependencies]` in `ui/gui/src-tauri/Cargo.toml`): CI does not compile them on macOS, so before merging, build on a Mac: `cargo build -p kisui-terminal --features custom-protocol,updater`.
  - `tauri` / `tauri-build` / `tauri-plugin-clipboard-manager` and `@tauri-apps/api` / `@tauri-apps/cli` / `@tauri-apps/plugin-clipboard-manager`: raise the crate and the npm package in one pull request, to the same major and minor (`tauri build` stops when they differ).
  - `javascriptcore-rs`: pinned to the version that `webkit2gtk` and wry use (1.x); raise it together with `webkit2gtk` when `tauri` / wry move to a newer one.
  - `coneko-term` (cargo and npm): raise both together. `update-flake.yml` raises both to the newest release every day (`scripts/update-coneko-term.sh`), so a pull request is only needed for a version it cannot take (one whose npm package gained dependencies).
  - `solid-js` (major only): solid-js 2 needs a `vite-plugin-solid` that supports it, and only a prerelease (3.0.0-next) exists. Moving to 2 rewrites a wide part of `ui/gui/src/`, so open an issue first. Remove the `ignore` when a stable `vite-plugin-solid` 3 is out.
  - Other crates also have code that only compiles on macOS (for example `tauri-plugin-updater`, `tauri-plugin-dialog`, `notify-rust`, `rusqlite`). When a pull request that changes `Cargo.lock` breaks the macOS build, the macOS build of `nightly.yml` fails after the merge; revert that pull request or fix it.
- **Exhaustive switches** (`.golangci.yml`): a `switch` on an enum (a type with `iota` or typed string constants) has a `case` for every value, and a type switch on a closed interface marked `//sumtype:decl` has a `case` for every type. `default` does not count. A value the code handles after the switch gets its own `case` with a comment (`// handled after the switch`), so that a new value makes the linters stop at every switch that has to decide what to do with it.
- **Every field in a struct literal** (`.golangci.yml`, `exhaustruct_v5`): a literal of a struct of this module, a struct without a name included, writes every field it can name, the zero values too (`Args: nil`, `Line: 0`), so that a forgotten field and a zero meant are told apart and a new field makes the linter stop at every literal.
- **Layout of the window's code** (`ui/gui/src/`): `ui/` is display and input, `features/` is the state, operations and rules of each feature, `infrastructure/` is the code that talks to the outside (the Tauri shell, `kisui serve`, storage). `features/` must not import `ui/`, `@tauri-apps/*`, `infrastructure/tauri/` or `infrastructure/storage/`; a feature declares the interface it needs and `ui/gui/src/index.tsx` passes the real one. Read `docs/design/frontend-structure.md` before you add or move a file. `ui/gui/src/architecture.test.ts` fails when a dependency points the wrong way, and `ui/gui/src/ui/main-window/cssOrder.test.ts` fails when the order of the CSS changes.
- **UI strings of kisui** (`dict/`): a sentence is a method of `dict.Dict`, in the file of its subject (`db.go`, `pane.go`, ...; the help of a command goes with its subject), with both languages in one `d.pick({ja: ..., en: ...})`. The comment of the method says when and where its text is shown (which command, stdout or stderr, which part of the Window), so read every caller before you write it. The heading row of a table is `d.columns(...)`, one text for each column. How to write a command is `d.usage({cmd: ..., args: ..., note: ...})`, with the arguments made by the functions in `usage.go` (`arg`, `opt`, `oneOf`, `value`, ...), so that the command and its flags are written once. What goes into the sentence is an argument of the method, never a format the caller fills in. Ask for it with `dict.Current().PaneOutside()`; where the language is not chosen yet, or another function chooses the sentence, pass the method itself (`dict.Dict.PaneOutside`, a `dict.Sentence`). golangci-lint stops at a `pick` that leaves a language out, and a test fails when a sentence is empty or lacks one of its arguments in a language.
- **UI strings of the window** (`ui/gui/src/`): never write a sentence in the code. Add a key to both `ui/gui/src/i18n/en.ts` and `ui/gui/src/i18n/ja.ts` and ask for it with `T("key", { name: value })` (`{name}` is a slot; both languages need the same slots). `ui/gui/src/i18n/i18n.test.ts` fails when the two tables differ. The language is `ui-language` in the local `config.toml` (`en` by default), read once at startup by `index.tsx`, so build a sentence when it is shown, not in a way that needs the language before startup. **Names of operations stay in English in the Japanese window** (buttons, menu items, the operations in the leader guide and in the `?` key lists, the key hints such as `select` / `cancel`, and the headings of dialogs and popups), so that the user and a coding agent point at an operation with the same word; only sentences (hints, notices, errors, confirmations, descriptions) are Japanese. The headings of the rows in the bottom bar of a window (`KeyFooter`; they say what the operations of the row act on, such as 選んでいるタブ) are descriptions: Japanese when `ui-language` is `ja`, English when it is `en` (keys `<window>.foot.<name>`); the operations in those rows are operation names, English in both languages (keys `<window>.keys.<name>`). A key is an operation name if the word names the operation. Which keys are operation names by their name (for example `leader.` except `leader.foot.`, `place.` except `place.*.lead`, `button.`) is decided by `OPERATION_NAME_PATTERNS` in `ui/gui/src/i18n/operationNames.ts`; add any other one to `OPERATION_NAME_KEYS` in `ui/gui/src/i18n/operationNames.ts`, and write the same English text in `ja.ts` (`i18n.test.ts` fails when they differ).
- **Keys while the IME is converting** (`ui/gui/src/`): never read `e.isComposing` or `e.keyCode` directly. Skip the keys of Japanese conversion with `isComposingKey(e)` from `ui/gui/src/features/commands/ime.ts` (on macOS, the `Enter` that confirms a conversion can come with `isComposing` false and `keyCode` 229). `ui/gui/src/features/commands/ime.test.ts` fails when a file reads them directly, or looks at `Enter` / `Escape` without calling `isComposingKey`.
- **`core/internal/emulator/emulator.wasm`**: after changing `emulator/` or `Cargo.lock`, rebuild it on x86_64-linux and commit it (`scripts/build-emulator.sh`, or the `emulator-wasm` artifact of the CI `check` run; see CONTRIBUTING.md). A wasm built on macOS or aarch64-linux does not match. When `checks.emulator-wasm` fails on a Dependabot pull request (an update that reaches the crates the wasm uses), download the `emulator-wasm` artifact of that pull request's `check` run and commit it to the pull request.
- **No import of shijimi-editor** (`ui/cli/deps_test.go`).
- **Mascot format**: the skill `agent-plugin/skills/make-mascot/SKILL.md` (the Claude Code / Codex plugin `kisui-mascot`) carries the `mascot.toml` format in its own text, because the repository is not there where it is installed. When you change the format in `docs/mascot.md` (scenes, keys, defaults, image rules), change the skill too.

## Conventions

- **Operations go in the leader tree.** When you add or change an operation, put it in the leader tree (Cmd+K on macOS, Ctrl+Shift+K elsewhere) in `docs/key-design.md`, and update `docs/keys.md`. The leader tree is kisui-terminal's own key space, so a key there cannot clash with a program in the terminal (the shell, `shj`). An operation that points at a place on the screen (dragging a border, clicking a URL in the terminal, dropping files from the OS) may be GUI-only, with no reason needed. Keep the default shortcuts (keys that skip the leader) few; users will be able to add shortcuts for the operations they use often in the config file (the mechanism is #199, not built yet). While the terminal has focus, do not take a shortcut that a program in it (the shell, `shj`) needs; check it against the table in `docs/key-design.md` first. Where the terminal does not have focus (the built-in browser page, the file tree, CHANGES, and so on), a shortcut does not clash with those programs, so you may put one there (for example, Cmd+R reloads while the built-in browser is shown). An operation that only works inside one area (the file tree, CHANGES, the video or image pane) is an area key: it goes in the `?` list of that area, not in the leader tree.
- **Use the words in `docs/glossary.md`** in conversations, issues, pull requests, commits, documents, and code comments. Do not invent a name that is not in the glossary. When you add a new part to the screen, add it to the glossary first.
- `README.md` and `README.ja.md` describe the same things. When you change one, change the other.
- One pull request is one change. Describe what changed and why, and link the issue if there is one.
- Commit messages and pull request text may be in Japanese or English. The existing history is in Japanese.
- Features and behavior changes need an agreed issue first (see CONTRIBUTING.md). Bug fixes do not.
- A change to the agreement with `shj` (`docs/protocol.md`) needs a matching change in shijimi-editor; link the two pull requests.

## Releasing

- Before you release anything (run `release.yml` or `nightly.yml`, or open a pull request that changes the version), read [docs/releasing.md](docs/releasing.md) and follow it. This includes how to choose the version: while the version is 0.x, a release that adds user-visible features raises minor, not patch.
- The release workflows (`nightly.yml`, `release.yml`, `amo.yml`) need the input `ref` and stop unless it is on the `diagnosed` branch (where the security review, skill `release-gate`, has finished). Do not push to `diagnosed` yourself; to release something sooner, run the release-gate morning, which reviews and then releases.
- A request such as "release it" does not override the procedure. If the request and the procedure disagree, for example on which commit to release or which part of the version to raise, tell the owner before releasing and ask which to follow.

## リリース

main に入れることと、外に出すことを分けている（skill `release-setup`）。

- 形: タグ
- 重い CI: 無し
- リリースのやり方:
  - nightly: ワークフロー `nightly.yml`・毎日・承認なし
  - Firefox の拡張機能: ワークフロー `amo.yml`・毎日・承認なし
  - 安定版: ワークフロー `release.yml`（入力 `bump`）・週に 1 回・承認なし
- 外に出る経路:
  - `nightly.yml`: pre-release `nightly`（.dmg・自動更新の `latest.json`・リモートに入れる kisui と shj）を作り直す。
  - `release.yml`: 版を上げたコミットとタグ `v<版>` を main に push し、その Release（Latest。安定版の自動更新が見る）を作る。
  - `amo.yml`: `extension/` を addons.mozilla.org に出す（`extension/manifest.json` の版が公開中のものと違うときだけ）。
- main から直接出る経路: Claude Code と Codex のプラグイン `kisui-mascot`（`agent-plugin/`・`.claude-plugin/`・`.agents/plugins/`。プラグインのマーケットプレイスは既定のブランチを読む）。ほかに、Nix の flake を ref なしで入れる利用者（`github:mm1995tk/kisui-terminal`）も main を読むが、リポジトリ全体に当たるので、ここのパスには数えない。

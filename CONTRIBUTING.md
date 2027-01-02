# Contributing

Thank you for your interest. kisui-terminal is a small project developed by one person, so the rules are short. This repository also holds shijimi-editor (`shj`), in `pane-apps/editor/`; the same rules hold for it. You can write issues and pull requests in English or Japanese.

## Issues first

Features and behavior changes need an agreed issue before a pull request: open one and describe the problem and the change you have in mind. Bug fixes do not need an issue; a pull request with the fix is enough (open an issue first if the fix is large).

- **Bug reports**: include the version (`kisui --version`, or `shj --version`), the OS, and the steps to reproduce; for `shj` outside kisui-terminal, the terminal too.
- **Security issues**: do not open a public issue. Use "Report a vulnerability" in the Security tab.

## Development

```sh
nix develop            # or: direnv allow
npm ci
go test ./...          # kisui and shj
golangci-lint run      # kisui and shj (.golangci.yml)
npm run lint           # the rules of the web UI (oxlint)
npm test               # the web UI
cargo test             # the native side
npm run storybook      # the web UI components in a browser (docs/design/storybook.md)
nix fmt                # format everything
nix flake check        # every check CI runs
```

Everything runs from the root of the repository. To run the app, build a kisui and start Tauri with `SHIJIMI_KISUI` pointing at it, or `nix run .#dev` outside the devShell (see the README).

Run `scripts/tidy.sh` before you push (outside the devShell: `nix run .#tidy`): `go mod tidy`, `gomod2nix`, `go fix` and `nix fmt`. CI runs it and fails if it changes anything.

When you add or change a `uses:` in `.github/workflows/`, run `gh actions-lock` ([install it](https://github.com/github/gh-actions-lock) with `gh extension install github/gh-actions-lock`) and commit `.github/workflows/actions.lock`. CI checks it with `gh actions-lock --verify`.

### shijimi-editor

- `go test ./pane-apps/editor/...` runs its tests alone. `shj` imports nothing of kisui-terminal but `support/`.
- User-visible strings go in [`pane-apps/editor/internal/dict/`](pane-apps/editor/internal/dict/), in the file of their subject, in both languages. A linter and a test check that no language is left out.
- The manual has an English page (`name.en.md`) and a Japanese page (`name.ja.md`). When you change one, change the other too. If you cannot write one of the languages, say so in the pull request. See "Editing the manual" in its [README](pane-apps/editor/README.md).

## Rebuilding `pane-apps/terminal/backend/emulator/emulator.wasm`

kisui embeds the committed `pane-apps/terminal/backend/emulator/emulator.wasm` (the Rust in `pane-apps/terminal/backend/emulator/wasm/`), so `go build` needs no Rust. When you change `pane-apps/terminal/backend/emulator/wasm/` or `Cargo.lock`, rebuild it and commit the result; `nix flake check` fails when the committed file and the source disagree.

The bytes of a wasm depend on the machine that built it (OS and CPU), so it is always built on **x86_64-linux**, with the source paths pinned by `--remap-path-prefix` (see `emulatorWasm` in `flake.nix`). The check runs only on x86_64-linux for the same reason.

- On x86_64-linux: `scripts/build-emulator.sh`.
- On macOS (or aarch64-linux): run the same script with an x86_64-linux Nix builder (for example the `nix-darwin` linux-builder with Rosetta), or let CI build it. Push the change, open the `emulator-wasm` artifact of the failed `check` run (the job uploads it on purpose), copy `emulator.wasm` over `pane-apps/terminal/backend/emulator/emulator.wasm`, and commit it. Never take the file out of build logs.

## Rebuilding the table of characters of the Workspace context

A value of the Workspace context (a URL, a path, a title, and the names shown with them) is made only of the characters in one table, and kisui, the native side and the window all judge with it. The rule is in `app/core/contextrule` (`contextrule.go`); the table is `app/core/contextrule/allowed.json`, and the window and the native side hold generated copies (`app/desktop/src/features/workspace_context/allowed_chars.ts`, `app/desktop/native/src/context_rule_table.rs`). `app/core/contextrule/cases.json` is a list of values with the answer all three must give. Tests fail when a copy differs from the table, when the table differs from what the generator writes, or when one of the three answers a case differently.

```sh
scripts/build-contextrule.sh   # runs the generator (app/core/contextrule/gen) and nix fmt
```

Run it and commit the result:

- after changing `app/core/contextrule/blank.tsv` or the generator;
- after raising Go, when `go test ./app/core/contextrule/...` says the table changed. The table is built from the Unicode data of Go's `unicode` package, so its Unicode version follows the Go toolchain (`unicode` in `allowed.json` says which).

The table is the characters of the general categories L, M, N, P and S, without the ones Unicode says are not shown by default (`Default_Ignorable_Code_Point`) and without the ones listed by hand in `app/core/contextrule/blank.tsv`: characters that are in those categories but draw as nothing. That list was chosen by reading the names of the characters, so when the Unicode version goes up, look at the new characters again: `go run ./app/core/contextrule/gen -candidates <UnicodeData.txt>` prints the allowed characters whose name suggests a blank (`FILLER`, `BLANK`, `EMPTY` and the like) with a copy of `UnicodeData.txt` of that version. Add a row to `blank.tsv` with the reason, and a case to `cases.json`.

## Updating the Public Suffix List

The native side embeds a copy of the [Public Suffix List](https://publicsuffix.org/list/) (maintained by Mozilla, MPL-2.0) in `app/desktop/native/assets/public_suffix_list.dat`, and reads it with its own code (`app/desktop/native/src/public_suffix.rs`) to refuse names such as `.com` or `.github.io` in `[gui.browser] passkey_sites`. The license is next to it (`public_suffix_list-LICENSE.txt`), and the `// VERSION:` line at the top of the list says which version is bundled.

The daily `update-flake.yml` workflow refreshes it together with `flake.lock`. To refresh it by hand:

```sh
scripts/update-public-suffix-list.sh   # downloads the list from publicsuffix.org and replaces the bundled copy
cargo test                             # the tests of public_suffix.rs and config.rs must still pass
```

Then commit `app/desktop/native/assets/public_suffix_list.dat`.

## Pull requests

- One pull request is one change. Say what changed and why.
- `README.md` and `README.ja.md` describe the same things: change both.
- A change to how kisui-terminal and `shj` talk (`docs/protocol.md`) changes both sides, here and in `pane-apps/editor/`, in one pull request.
- CI runs `nix flake check`, `nix run .#tidy` (it must leave no diff) and builds the native side with the updater. For a pull request that changes only shj (`pane-apps/editor/`, `docs/editor/`, `cmd/shj` and `cmd/shijimi`), it runs only the checks of shj and the `go test` of kisui.

By sending a pull request, you agree that your contribution is licensed under the [MIT License](LICENSE).

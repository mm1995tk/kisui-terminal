# Contributing to shijimi

Thank you for your interest in shijimi. It lives in `apps/editor/` of the repository [mm1995tk/kisui-terminal](https://github.com/mm1995tk/kisui-terminal) and is developed by one person, so contributions are accepted as follows. You can write issues and pull requests in English or Japanese.

## What to send

- **Bug reports**: open an issue. Include the shijimi version (`shj --version`), the OS, the terminal, and the steps to reproduce.
- **Bug fixes**: send a pull request directly. If the fix is large, open an issue first.
- **New features and changes in behavior**: open an issue first and wait for a reply before you write code. A pull request for a feature that was not agreed on in an issue may be closed.
- **Security issues**: do not open a public issue. Follow [SECURITY.md](SECURITY.md) if it exists; otherwise use "Report a vulnerability" in the Security tab.

## Development

Use the Nix devShell of the repository. With direnv, `.envrc` enters it automatically. `go.mod`, the flake, the scripts and the workflows are at the root of the repository, shared with kisui-terminal (the desktop app that runs `shj` in its panes), so every command runs from there:

```sh
nix develop            # or: direnv allow
go test ./apps/editor/...
scripts/tidy.sh        # go mod tidy / gomod2nix / go fix / nix fmt
nix flake check        # every check CI runs, kisui-terminal's too
```

`shj` does not import the code of kisui-terminal (kisui-terminal may import `ui/gui/backend/`, to run the editor in a pane of its own). A change to how the two talk (`docs/design/kisui-shj-protocol.md`) changes both sides in one pull request.

- Run `scripts/tidy.sh` before you push (outside the devShell: `nix run .#tidy`). CI runs it and fails if it changes anything (it also updates `gomod2nix.toml` after you change `go.mod`).
- When you add or change a `uses:` in `.github/workflows/`, run `gh actions-lock` ([install it](https://github.com/github/gh-actions-lock) with `gh extension install github/gh-actions-lock`) and commit `.github/workflows/actions.lock`. CI checks it with `gh actions-lock --verify`. Dependabot updates actions and the `flake.lock` inputs other than nixpkgs once a week, and regenerates the lockfile in the same pull request.
- User-visible strings go in [`internal/dict/`](internal/dict/), in the file of their subject, in both languages. A linter and a test check that no language is left out.
- The manual has an English page (`name.en.md`) and a Japanese page (`name.ja.md`). When you change one, change the other too. If you cannot write one of the languages, say so in the pull request.

See "Development" and "Editing the manual" in the [README](README.md) for details.

## Pull requests

- Keep one pull request to one change.
- Make sure `nix flake check` passes and `scripts/tidy.sh` leaves no changes.
- Describe what changed and why, and link the issue if there is one.

By sending a pull request, you agree that your contribution is licensed under the [MIT License](LICENSE).

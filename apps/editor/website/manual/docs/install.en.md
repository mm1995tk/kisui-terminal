# Installation and startup

## Installation

Run one of the following.

```sh
nix run github:mm1995tk/kisui-terminal/shj-release#shijimi-editor   # run it right away without installing
nix profile install github:mm1995tk/kisui-terminal/shj-release#shijimi-editor
go install github.com/mm1995tk/kisui-terminal/cmd/shj@shj-release      # installs the shj command
go install github.com/mm1995tk/kisui-terminal/cmd/shijimi@shj-release  # installs the same thing as shijimi
npm install -g shijimi-editor                                          # installs both shj and shijimi (Linux, and macOS on Apple silicon)
```

All of them get the latest release: the Nix commands and `go install` follow the `shj-release` branch, and npm takes the binaries published at release time. Unreleased changes on `main` are not included.

To try the unreleased changes on `main`, install the nightly build. It installs as `shj-nightly` (and `shijimi-nightly`) next to `shj`, reads `~/.config/shijimi-editor-nightly/` ([Configuration files](config.md#nightly-build)), uses its own socket directory, and has the `[experimental]` settings (features being tried out) on by default. Nix builds it from the newest `main` at install time; npm takes the build published every day.

```sh
nix run github:mm1995tk/kisui-terminal#shijimi-editor-nightly
nix profile install github:mm1995tk/kisui-terminal#shijimi-editor-nightly
npm install -g shijimi-editor-nightly   # Linux, and macOS on Apple silicon
```

To install it with home-manager, see [Nix and home-manager](nix.md).

## Requirements

shijimi alone is enough for editing. The following features need other commands.

| Feature | Required command |
| --- | --- |
| Comparing with the base of a pull request in diff mode | GitHub: [gh](https://cli.github.com/). Run `gh auth login` first. GitLab: [glab](https://gitlab.com/gitlab-org/cli) 1.139.0 or later. Run `glab auth login` first. Forgejo and Gitea: [tea](https://gitea.com/gitea/tea) 0.13 or later. Run `tea login add` first |
| Git status in the file tree, diff mode | `git` |
| LSP | A language server for each language (`gopls`, `rust-analyzer`, and so on) |
| mermaid diagrams | [mermaid-cli](https://github.com/mermaid-js/mermaid-cli) (`mmdc`) |
| Writing the configuration in Nix | `nix` |
| Copying to and pasting from the system clipboard (`Space y` / `Space p`) | `wl-copy` and `wl-paste` on Wayland, `xclip` or `xsel` on X11, `pbcopy` and `pbpaste` on macOS (included with macOS). If none is available, only shijimi's internal clipboard is used |
| Opening the pull request in an external browser (`Space v o`) | `xdg-open` on Linux, `open` on macOS (included with macOS) |
| Icons in the file tree | A terminal configured with a Nerd Font |

## Starting

```sh
shj            # open the current directory
shj ./src      # open a directory
shj main.go    # edit only that file (single-file mode)
shj --preview notes.md   # open a Markdown file with the preview shown
shj --tui      # in kisui-terminal, stay in the terminal
```

`shijimi` works the same as `shj` (installing with Nix gives you both).

When you give it a file, shijimi opens in single-file mode, which edits only that file. It is meant to be called from `$EDITOR`. It does not start the file tree, LSP, terminal, diff mode or the Claude Code IDE integration, and it does not use tabs. When you close the file with `Ctrl+Q` or `Space q q`, shijimi exits, so the caller can wait for it to finish and move on. A path that does not exist is opened as an empty buffer, and the file is created when you save. Giving a directory behaves as before.

With `--preview` (`shj --preview notes.md`), the Markdown preview appears beside the file as soon as it opens, the same as the first press of `Space m`. A file that is not Markdown opens as usual. `--preview` needs a file, not a directory. To open a file whose name begins with `-`, write it after `--` (`shj -- -x.md`); an option shj does not know is an error, not a file name.

In a pane of kisui-terminal, `shj` opens the editor in that pane: the window of kisui-terminal draws it in place of the terminal, and the terminal comes back when you close it. `shj` waits until then, so it works as `$EDITOR` too (`EDITOR=shj git commit`), with the environment variables and the folder of that terminal. `shj --tui` keeps the editor in the terminal, as everywhere else; so do tmux, screen, zellij and herdr inside a pane.

## Quitting

Press `Ctrl+Q`. With unsaved files, the status line asks first: `y` discards them and quits, `n` or `Esc` goes on editing. Pressing `Ctrl+Q` again is not an answer. You can also quit with `Space q q`, which does not quit while files are unsaved.

!!! note "Files with the same name as a subcommand"
    When the first argument is `diff` or `skill`, it is treated as a subcommand.
    To open a file with the same name, write it like `./diff`.
    The subcommands are described in [AI agent integration](agent.md).

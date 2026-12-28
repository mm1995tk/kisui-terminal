# <img src="website/manual/docs/assets/icon.png" alt="" width="32" align="top"> shijimi

English | [日本語](README.ja.md)

An integrated development environment for the terminal (TUI). The screen is laid out like VS Code. Editing is Helix-style modal editing. The command is `shj`.

Home page: <https://mm1995tk.github.io/kisui-terminal/shijimi-editor/> / Manual (English, with a Japanese version): <https://mm1995tk.github.io/kisui-terminal/shijimi-editor/manual/> (source in [`website/home/`](website/home/) and [`website/manual/`](website/manual/))

The UI is in English by default. To switch it to Japanese, set `ui-language = "ja"` in `config.toml` (see [UI language](#ui-language)).

## Features

- **Modal editing**: Helix-style modal editing (normal / insert / select, `:` commands)
- **Multiple cursors** (Helix-style): `C` / `Alt+C` copy the cursor to the line below / above, `s` splits a selection by a regex, `,` goes back to one cursor. Inserting, deleting, `c` and so on apply to every cursor
- **File tree** (shows Git status as M / U / A)
- **LSP**: diagnostics, completion, hover, signature help, go to definition, references, rename, code actions, symbol list, formatting
- **LSP configuration** is written in a `languages.toml` that is compatible with Helix's (`.shijimi-editor/languages.toml` or `~/.config/shijimi-editor/languages.toml`). If you are coming from Helix, copy your `languages.toml` to `~/.config/shijimi-editor/`
- **Diff mode** (`Space g h` compares the working tree with `HEAD`; `Space g p` compares it with the base of a pull request; `Space g x` switches what is compared, among PR base ← working tree, PR base ← `HEAD` and `HEAD` ← working tree): switches the whole editor to diff mode. Changed files are listed in a tree (CHANGES), and a changed file opens as the **whole file** in a split (or unified) diff. The right side is editable when it is the working tree. The bar on the right edge shows where the changes are, and the parts that changed inside a line are highlighted (see below)
- **Image preview** (PNG / JPEG / GIF / BMP / WebP / TIFF)
- **Markdown preview** (`Space m`): renders headings, lists, code and tables, and shows them beside the buffer you are editing. Press it again to show only the preview at full width. Mermaid code blocks are shown as diagrams, and an image written alone on a line is shown as an image (see below)
- **Send the current context to an agent** (`Space a` / command palette): formats the selection (or the cursor line) as `path:line-line`, the text, and the diagnostics on those lines, and after you check it in a preview, pastes it into the terminal panel (it does not press Enter)
- **Claude Code IDE integration**: Claude Code running in the terminal panel can get the selection, the open files and the diagnostics, and you approve its changes as a diff (Claude Code writes the file after you approve; see "Agent integration" below)
- A title line with the open file, syntax highlighting, Quick Open, project-wide search, a terminal panel, mouse support

## Installation

> shijimi-editor used to be the repository mm1995tk/shijimi-editor. If you installed it from there: npm needs nothing. With Nix, change the input to `github:mm1995tk/kisui-terminal/shj-release` and the package to `shijimi-editor` (`shijimi-editor-nightly` for the nightly). With `go install`, use the path below. The old ones stay at v0.13.0.

```sh
nix run github:mm1995tk/kisui-terminal/shj-release#shijimi-editor   # run it right away
nix profile install github:mm1995tk/kisui-terminal/shj-release#shijimi-editor
go install github.com/mm1995tk/kisui-terminal/cmd/shj@shj-release      # installs the shj command
go install github.com/mm1995tk/kisui-terminal/cmd/shijimi@shj-release  # installs the same thing as shijimi
npm install -g shijimi-editor                                          # installs both shj and shijimi (Linux, and macOS on Apple silicon)
```

All of them get the latest release: the Nix commands and `go install` follow the `shj-release` branch, and npm takes the binaries published at release time. The same binaries are also attached to each [GitHub Release](https://github.com/mm1995tk/kisui-terminal/releases?q=shj-v) whose tag starts with `shj-v`, as `shj-<os>-<cpu>` (`shj-linux-x64`, `shj-linux-arm64` and `shj-darwin-arm64`; macOS on Intel is not supported). Unreleased changes on `main` are not included.

To try the unreleased changes on `main`, install the nightly build. It installs as `shj-nightly` (and `shijimi-nightly`) next to `shj`, reads `~/.config/shijimi-editor-nightly/` (falling back to `~/.config/shijimi-editor/` while that directory does not exist), uses its own socket directory, and has the `[experimental]` settings (features being tried out) on by default. Nix builds it from the newest `main` at install time; npm takes the build published every day (the `nightly` dist-tag, version `X.Y.Z-nightly.<yyyymmdd>.<sha>`), and the same binaries are attached to the [`shj-nightly` pre-release](https://github.com/mm1995tk/kisui-terminal/releases/tag/shj-nightly) as `shj-nightly-<os>-<cpu>`.

```sh
nix run github:mm1995tk/kisui-terminal#shijimi-editor-nightly
nix profile install github:mm1995tk/kisui-terminal#shijimi-editor-nightly
npm install -g shijimi-editor-nightly   # installs shj-nightly and shijimi-nightly (Linux, and macOS on Apple silicon)
npx shijimi-editor-nightly              # run it without installing
```

To compare with the base of a pull request you need [gh](https://cli.github.com/) and `gh auth login`. For a merge request on GitLab you need [glab](https://gitlab.com/gitlab-org/cli) 1.139.0 or later and `glab auth login` instead. A repository whose `origin` is on `gitlab.com` is taken as GitLab; for a GitLab server of your own, write its host name in `~/.config/shijimi-editor/config.toml`:

```toml
[pr.hosts]
"git.example.com" = "gitlab"
```

For a pull request on Forgejo or Gitea you need [tea](https://gitea.com/gitea/tea) 0.13 or later and `tea login add`. A repository whose `origin` is on `codeberg.org` or `gitea.com` is taken as Forgejo or Gitea; for a server of your own, write its host name the same way, with `"forgejo"` or `"gitea"`:

```toml
[pr.hosts]
"code.example.com" = "forgejo"
```

Every other host is taken as GitHub. The differences on GitLab and on Forgejo are in the manual ([GitLab](https://mm1995tk.github.io/kisui-terminal/shijimi-editor/manual/review/#gitlab-merge-requests), [Forgejo and Gitea](https://mm1995tk.github.io/kisui-terminal/shijimi-editor/manual/review/#forgejo-and-gitea-pull-requests)).

### kisui-terminal

[kisui-terminal](https://github.com/mm1995tk/kisui-terminal) is a separate app that works closely with shijimi-editor: it splits a window into panes and runs terminals (with `shj` inside), videos, images, PDFs and browser pages in them. It has its own version and releases, and ships with the `shj` it was tested with (inside its panes that `shj` runs first, whatever version you installed yourself). How to install it is in its README. `shj` works in a terminal of it as it does in any other terminal.

## Usage

```sh
shj            # open the current directory
shj ./src      # open a directory
shj main.go    # edit just one file (single-file mode, for $EDITOR)
shj --preview notes.md   # open a Markdown file with the preview shown
shj --tui      # in kisui-terminal, stay in the terminal
```

`shijimi` works the same as `shj` (installing with Nix gives you both).

Given a file, shj starts in single-file mode. It does not start the file tree, LSP, terminal or diff mode, and exits when you close it with `Ctrl+Q` or `Space q q` (see [Installation and startup](website/manual/docs/install.en.md) in the manual). `--preview` shows the Markdown preview beside the file as it opens (a file that is not Markdown opens as usual). A file name that begins with `-` goes after `--` (`shj -- -x.md`); an unknown option is an error.

In a pane of kisui-terminal, `shj` opens the editor in that pane: the window of kisui-terminal draws it in place of the terminal, and the terminal comes back when you close it. `shj` waits until then, so it works as `$EDITOR` too (`EDITOR=shj git commit`), with the environment variables and the folder of that terminal. `shj --tui` keeps the editor in the terminal, as everywhere else; so do tmux, screen, zellij and herdr inside a pane.

## Settings

Files are read in the following order, and later ones win (`languages.toml` uses Helix's format. If you are coming from Helix, copy your `languages.toml` to `~/.config/shijimi-editor/` and remove the keys shijimi-editor does not read). If a file has a mistake (a syntax error, a value of the wrong type), shijimi-editor does not start and prints the file, line and reason. Keys it does not read are ignored with a warning.

1. Built-in defaults (gopls / rust-analyzer / typescript-language-server and others)
2. `~/.config/shijimi-editor/languages.toml`, `languages.local.toml`, `config.toml`, `config.local.toml`
3. The project's `.shijimi-editor/languages.toml`, `languages.local.toml`, `config.toml`, `config.local.toml`

In each folder, `config.local.toml` wins over `config.toml`, and `languages.local.toml` over `languages.toml`. The `.local` files are for what you change on your own machine only: the `config.toml` that home-manager writes is read-only, and a project's `.shijimi-editor/config.toml` is shared through git. In a project, add `.shijimi-editor/*.local.toml` to `.gitignore`.

The commands the editor runs (`command`, `args` and `environment` of a language server, `formatter`, `editor.mermaid-command`) and `[keys]` / `[pr]` are read only from your own `~/.config/shijimi-editor/`; in a project's `.shijimi-editor/` they are a mistake.

`~/.config` means `$XDG_CONFIG_HOME` when it is set. It is read from there on every OS, macOS included (not from `~/Library/Application Support`).

### UI language

The language of the UI text (status line, command palette, error messages, `shj --help`) is English by default. Set `ui-language` in `config.toml` to switch it.

```toml
ui-language = "ja"   # "en" (default) or "ja"
```

shijimi does not choose the language from `LANG` or other environment variables. Any value other than `en` and `ja` is ignored. `Space o r` applies a change without restarting.

Names of operations stay in English in Japanese too: the Space menu, the `?` lists, the command palette, the key hints (`Enter:open`, `Esc cancel`, …) and the headings of windows. This way you and a coding agent point at an operation with the same word. Only sentences (hints, notices, errors, confirmations, descriptions) are in Japanese.

### Theme

Switch with `theme` in `config.toml`, or with `Space o t` while running. You can also choose it from the command palette ("Settings: Switch theme").

- Built in: `github-dark` (default), `dark-plus`, `light-plus`
- Helix's `github_dark*` maps to `github-dark`, and `github_light*` and `light` map to `light-plus`

```toml
theme = "github_light"
```

### Example LSP settings (`~/.config/shijimi-editor/languages.toml`)

```toml
[language-server.my-gopls]
command = "gopls"
args = ["serve"]
config = { gofumpt = true }          # sent as initializationOptions
environment = { GOFLAGS = "-tags=integration" }

[[language]]
name = "go"
language-servers = ["my-gopls"]
roots = ["go.mod"]
indent = { tab-width = 4, unit = "\t" }
```

Supported keys: `command`, `args`, `config` and `environment` of `[language-server.*]`; `name`, `language-id`, `file-types`, `roots`, `language-servers` and `indent.unit` of `[[language]]`.

### TypeScript 7 (tsgo)

TypeScript and JavaScript (TSX and JSX too) use TypeScript 7, the Go port, without any settings when it is installed. The built-in server `tsgo` runs the first of these, with `--lsp --stdio`:

1. `tsgo` on your PATH
2. `tsc` on your PATH whose `tsc --version` is 7 or later (Nix installs TypeScript 7 as `tsc`). An older `tsc` is never started as a language server.

When neither is found, `typescript-language-server --stdio` is used as before. `tsc --version` runs once, when a TypeScript or JavaScript file is first opened, and does not hold up typing.

- The settings that apply are those of `[language-server.tsgo]` (`args`, `environment`, `config`). With `command` there in your own folder, that command is used as it is.
- To keep `typescript-language-server`, write `language-servers = ["typescript-language-server"]` for the language. Writing anything in `[language-server.typescript-language-server]` (in your own folder or the project's `.shijimi-editor/`) also keeps it, so that its `config` is not dropped.
- To name the Go port, write `language-servers = ["tsgo"]`. It uses a `tsc` of version 7 too.
- After installing the Go port or changing these settings, press `Space l R` to apply it to the open files (`Space o r` applies it only to files opened afterwards).

### Editor settings (`config.toml`)

```toml
[editor]
line-number = "relative"  # how line numbers are shown
file-icons = true         # Nerd Font icons in the file tree and the copy icon of the title row; false shows ▸/▾ and "copy"
mermaid-command = "mmdc -q -i {in} -o {out} -b transparent -s 2"  # external command that turns mermaid into a PNG; empty disables it
watch-files = true        # detect and reflect file changes by other processes (such as AI agents). A file with unsaved edits waits for :reload
mouse-hover = true        # show the LSP hover when the pointer rests on a word in the editor for 0.5 seconds. false disables it (and stops receiving motion-only mouse events)

# Indent guides (a faint vertical line at each indent level). false disables them
[editor.indent-guides]
render = true

# Auto save (on by default; saves when editing pauses for 1 second; unnamed files are not saved)
[editor.auto-save.after-delay]
enable = true
timeout = 1000            # milliseconds
```

### home-manager

Import `homeManagerModules.shijimi-editor` of the flake of kisui-terminal, whose repository holds shijimi-editor too. `settings` is written to `~/.config/shijimi-editor/` as `config.toml`, and `languages` as `languages.toml`.

```nix
{
  # inputs.kisui-terminal.url = "github:mm1995tk/kisui-terminal/shj-release";
  imports = [ inputs.kisui-terminal.homeManagerModules.shijimi-editor ];
  programs.shijimi-editor = {
    enable = true;
    settings = { editor.line-number = "relative"; };
    languages = {
      language-server.gopls.command = "gopls";
      language = [ { name = "go"; language-servers = [ "gopls" ]; } ];
    };
  };
}
```

With herdr, `programs.shijimi-editor.herdr.enable = true` makes `programs.shijimi-editor.herdr.keysCommand` a list for herdr's `[[keys.command]]` that runs `shj exec ':sh hide'` (hide the pane) on `herdr.hideKey` (default `prefix+t`). shijimi-editor does not write herdr's `config.toml`; put the list into your own herdr config. It is an empty list while `herdr.enable` is `false`.

```nix
programs.shijimi-editor.herdr.enable = true;
xdg.configFile."herdr/config.toml".source = toml.generate "herdr-config.toml" {
  # ...your herdr settings...
  keys.command = config.programs.shijimi-editor.herdr.keysCommand;
};
```

### Markdown preview and mermaid

In a `.md` file, `Space m` (or the command palette) opens a preview to the right of the buffer. It follows your edits and scrolls with the cursor. Press it again to show only the preview at full width, and a third time to close it. At full width, scroll with `j` / `k` or the mouse wheel.

Mermaid diagrams are turned into PNGs with [mermaid-cli](https://github.com/mermaid-js/mermaid-cli) (`mmdc`) and shown. If `mmdc` is not on the PATH, or rendering fails, the source and the error are shown instead of the diagram. `mermaid-command` replaces it with another command (`{in}` is the input, `{out}` the output PNG). Rendered images are kept in `~/.cache/shijimi/mermaid`.

An image written alone on a line, `![alt](path)`, is shown as an image in the same way. The path is relative to the Markdown file. Images in the middle of a sentence, and images that are not files (such as `https://`), are shown as text.

## Keys (Helix mode)

### Normal mode

| Key | Action |
| --- | --- |
| `h j k l` | Move (a number before it gives a count) |
| `w` `b` `e` | Move while selecting a word |
| `x` | Select a line (press again to extend) |
| `%` / `;` | Select all / collapse the selection |
| `v` | Select mode |
| `d` `c` `y` | Delete / change / yank |
| `p` `P` | Paste after / before |
| `i` `a` `I` `A` `o` `O` | Go to insert mode |
| `u` `U` | Undo / redo |
| `f` `t` `F` `T` + a character | Find a character in the line |
| `r` + a character | Replace |
| `>` `<` | Indent |
| `J` | Join lines |
| `mm` | Go to the matching bracket |
| `gg` `ge` `gh` `gl` `gs` / `<number>g` | Jump |
| `gd` `gr` | Go to definition / references |
| `Ctrl+O` `Ctrl+I` | Go back / forward to where you jumped from |
| `Ctrl+Alt+D` `Ctrl+Alt+U` | Scroll down / up while the cursor stays on its line (like `Ctrl+D` / `Ctrl+U` otherwise: line by line while held on terminals that report key release, half a screen per press elsewhere). At the top or bottom edge of the screen the cursor stays on the edge and is pushed along |
| `]d` `[d` | Next / previous diagnostic |
| `]m` `[m` | Next / previous mark of an agent (`shj mark`), on into the next file |
| `ga` | Go back and forth between the last file and this one |
| `/` `?` `n` `N` `*` | Search in the file (`Ctrl+F` in Insert mode). The keys of the box it opens are those of the `Space /` window: `↑` `↓` go from match to match, `Alt+C` `Alt+W` `Alt+R` switch the conditions, `Enter` stays at the match, and `Esc` goes back to where you were. Every match is highlighted, and the box shows which one you are at. `Esc` also puts out the highlights after you choose a match |
| `K` | Hover, in sections (diagnostics, signature, doc). While it is shown, `Tab` goes to the next section, `y` (or a heading's copy icon) copies the current one, `Ctrl+D` / `Ctrl+U` (`PgDn` / `PgUp`, wheel) scroll, and `z` shows it large |
| `Ctrl+C` | Toggle a line comment |

### Space menu

When you press `Space`, a popup at the bottom right of the editor area lists the keys you can press next (only the ones that work now). Close it with `Esc` or any key with no assignment. A group key (`b` `l` `k` `g` `v` `w` `o` `q`) opens the list of its keys, for example `Space b s` saves.

| Key | Action |
| --- | --- |
| `Space f` | Open a file (also at a line, as in `main.go:120`) |
| `Space b` | Buffers and files: `b` open buffers (the one seen last first), `s` save, `S` save all, `n` new file, `d` close, `o` close the others, `D` close all, `r` reload from disk, `y` / `Y` copy the relative / absolute path |
| `Space /` | Search and replace in the whole project (floating window; see "Search in files") |
| `Space e` | Go to the file tree |
| `Space t` | Toggle the terminal |
| `Space m` | Toggle the Markdown preview (side by side → full width → closed) |
| `Space a` | Send the current context to the agent |
| `Space y` `Space p` `Space P` | Copy to / paste from the system clipboard (after / before) |
| `Space r` | Pick from the yank history and paste (`Enter` after, `Shift+Enter` before, `Ctrl+Y` copies to the clipboard) |
| `Space l` | LSP: `r` rename, `.` code actions (apply a diagnostic hint), `s` / `S` symbol list (in the file / in the whole project), `d` diagnostics list, `f` format, `p` signature help, `R` restart the language server |
| `Space k` | Marks of agents (`shj mark`): `n` / `p` next / previous mark (the same as `]m` / `[m`), `d` remove the mark of the cursor's line (done), `D` remove all the marks of the file, `l` list of marks |
| `Space g` | Diff mode: `p` open / close it compared with the base of the pull request, `h` open / close it compared with `HEAD`, `x` switch what is compared (PR base ← working tree → PR base ← `HEAD` → `HEAD` ← working tree), `c` go to CHANGES |
| `Space v` | Review menu (when comparing with the base of a pull request) |
| `Space w` | Window: `v` split the editor in two side by side, `h` `l` `w` move the focus, `q` `o` close the split, `r` resize mode, `b` show / hide the file tree |
| `Space o` | Settings: `t` switch the theme, `r` reload the config files |
| `Space q` | Quit: `q` quit (not while files have unsaved changes), `Q` quit without saving, `w` save all and quit, `r` restart in the newest version (only in a pane of kisui-terminal) |
| `Space ?` | Command palette |

### Insert mode

`Esc` goes back to normal mode. Completion appears automatically when you type `.` or similar, or after 2 characters (`Ctrl+X` to trigger it by hand). Confirm with `Tab` / `Enter`. A snippet completion is inserted with its placeholder selected, and `Tab` / `Shift+Tab` move between placeholders.

### `:` commands

These are not typed in the editor: `:` opens nothing, and you operate the editor from the Space menu and the command palette. Use them as the value of a key in `[keys.*]` of `config.toml` and with `shj exec`.

`:w` `:w <path>` `:wa` `:q` `:q!` `:wq` `:wqa` `:o <path>` `:n <path>` `:bc` `:bc!` `:fmt` `:reload` `:<line number>` `:sh <command>` `:grep [-x exclude-glob] [-i include-glob] <text>` `:replace [-x exclude-glob] [-i include-glob] <text> => <replacement>` `:pr [number]` `:gitdiff [on|off|head|pr|pr-head|cycle|split|unified]` `:preview` `:lsp-restart` `:config-reload`

### Global

The shortcuts that skip `Space` are only these three. Everything else is in the Space menu above (`Space ?` lists it); to give an operation a shortcut, write it in `[keys.normal]` of `config.toml` (for example `":write"`). The other keys go to the editor (`Ctrl+B` pages up, for example).

| Key | Action |
| --- | --- |
| `Ctrl+S` | Save |
| `Ctrl+Q` | Quit |
| ``Ctrl+` `` | Toggle the terminal (inside the terminal, too: the terminal has the keyboard, so this is the way out of it) |

### File tree

`j/k` move, `Enter` open, `h/l` collapse / expand, `a` new file, `A` new folder, `r` rename, `d` delete, `y` copy the relative path, `Y` copy the absolute path, `R` refresh, `Esc` back to the editor.

### Diff mode

Diff mode compares two sides: the left (before) is `HEAD` or the base of the pull request, and the right (after) is the working tree or `HEAD`. These three pairs are available, all on the same screen:

| Pair (left ← right) | What it shows |
| --- | --- |
| PR base ← working tree | What the pull request becomes once everything here is pushed (includes untracked files) |
| PR base ← `HEAD` | The pull request as a reviewer sees it now (when everything is pushed) |
| `HEAD` ← working tree | The changes not committed yet (includes untracked files) |

The PR base is `git merge-base <PR base> HEAD`. The key you open diff mode with decides the first pair, and `Space g x` (`x` in CHANGES) switches to the next pair in the order of the table. Pressing the key you opened it with again reloads it, pressing the other key switches to its pair, and `Space g q` closes diff mode whichever pair it shows.

| Key | First pair |
| --- | --- |
| `Space g h` | `HEAD` ← working tree |
| `Space g p` | PR base ← working tree. Opens the PR of the current branch. For a PR on another branch, run `gh pr checkout` first (needs `gh`; on GitLab, `glab mr checkout` and `glab`; on Forgejo and Gitea shijimi-editor checks it out with git) |

- When the current branch has no pull request, only `HEAD` ← working tree is available: `Space g x` says so and stays.
- The commands `:gitdiff head`, `:gitdiff pr` and `:gitdiff pr-head` (in `[keys.*]` or `shj exec`) open a pair directly (`HEAD` ← working tree, PR base ← working tree, PR base ← `HEAD`).
- From the top, the screen is the header (the two sides compared, such as `main (PR base) ← HEAD`), the sidebar and the diff, the help line (the keys you can use now), and the status line.
- The sidebar is split 7:3 vertically, and **CHANGES** (a tree of the changed files) appears in the lower 3. A folder with a single child is collapsed like `internal/config`. `Tab` moves between it and the file tree.
- A file without changes opens in the normal editor. A changed file opens as the whole file in **Split** (the left side on the left, the right side on the right). A new file (including an untracked one) opens in a single editor. Lines are not colored, the bar on the right edge turns all green, and the `+N` / `-N` in the file name row at the top remain.
- When the right side is the working tree, it can be edited and saved as usual. The diff updates right away when you edit. When the right side is `HEAD`, it shows the file as `HEAD` has it and cannot be edited (the file name row says `HEAD · read-only`); you can still move, select, search and copy.
- The left side (before the change) can hold the cursor too: move to it with `Space w h` or a click, select with the same keys and the mouse as on the right, and copy (`y`). It cannot be edited. `Space w l` or a click goes back to the right side, and `Space w w` switches. The left side exists in Split only, and not for a new file
- You can also switch to **Unified** (`s`, the command palette, or a click on `[split ⇄ unified]` at the right of the file name row).
- The bar on the right edge of the diff shows where the changes are by color (green: added, red: deleted, blue: modified). The range now shown is brighter, and clicking scrolls to that position.
- In a line where only a part changed, the changed part is highlighted in a darker color.
- While comparing with the base of a pull request, you can review with `Space v` (comments on lines, ranges and files, replies, resolving, applying suggestions, viewed, submitting an approval and so on, and copying or opening the PR URL with `Space v y` / `Space v o`). You can comment only on files whose right side is the same as the PR's latest commit. See "Diff mode" in the manual for details.

| Key (with CHANGES focused) | Action |
| --- | --- |
| `j/k` | Move |
| `Enter` / `l` | Open the file |
| `s` | Toggle split / unified |
| `x` | Switch what is compared |
| `r` | Refresh the list |
| `Tab` | Go to the file tree |
| `Esc` | Go to the editor |

## Limitations

- The terminal panel is a login shell (`$SHELL -l`) on a PTY. `.zshrc` and the like are read, and `vim` / `top` / `lazygit` work. While it has focus, almost every key goes to the shell (the global ones are only `Ctrl+Q` / ``Ctrl+` ``). `Ctrl+J` goes to the shell, so you can enter a newline in Claude Code even on a terminal that sends Shift+Enter as LF. There is one terminal (for several, use a multiplexer such as herdr or tmux); when the shell exits the panel closes, and the next time it opens a new shell starts. You can scroll back through the output with the mouse wheel.
- Images and mermaid diagrams are drawn with the Kitty graphics protocol. You need a terminal that supports it (Kitty / Ghostty / WezTerm and others).

## Development

The source is in `apps/editor/` of the repository [mm1995tk/kisui-terminal](https://github.com/mm1995tk/kisui-terminal). Use the Nix devShell there. With direnv, `.envrc` enters it automatically. `go.mod`, the flake and the scripts are at the root of the repository, shared with kisui-terminal, so every command runs from there.

```sh
nix develop            # or: direnv allow
go test ./apps/editor/...
go build ./cmd/shj
nix flake check        # every check CI runs, kisui-terminal's too
scripts/tidy.sh        # go mod tidy / gomod2nix / go fix / nix fmt
```

Run `scripts/tidy.sh` before you push (outside the devShell, `nix run .#tidy` does the same); CI runs it and fails if it changes anything. It also updates `gomod2nix.toml` after you change `go.mod`.

User-visible strings live in one table per language, [`internal/i18n/en.go`](internal/i18n/en.go) and [`internal/i18n/ja.go`](internal/i18n/ja.go). Code asks for a string with `i18n.T("key")` and does not contain UI text. When you add a string, add the key to both tables (a test checks that they match). A key that holds a name of an operation (see [`internal/i18n/opnames.go`](internal/i18n/opnames.go)) has the same English string in `ja.go` too (a test checks it).

### Search in files

`Space /`, "Search: Search / replace in the project" in the command palette, and the commands `:grep` and `:replace` all open the same floating window (almost the full screen, leaving one column or row on each side). At the top are the conditions (four fields, Search, Replace, Include and Exclude, in bordered boxes in two columns, where the border color of the selected field changes; the toggles are below them), the matched lines (Matched) are at the lower left, and the lines around the selected one (View) at the lower right. When you change a condition, it searches again automatically after a short wait. When the Replace field has text, View also shows the `-` / `+` diff.

| Key | Action |
| --- | --- |
| `Tab` / `Shift+Tab` | Next / previous field |
| `↑` `↓` / `Ctrl+K` `Ctrl+J` / `PgUp` `PgDn` | Select a matched line |
| `Enter` | Open the selected line in its file |
| `Ctrl+X` (`Alt+X`) | Exclude the selected line from the replacement / put it back (an excluded line is marked `x`) |
| `Alt+C` / `Alt+W` / `Alt+R` / `Alt+P` | Match case / whole word / regex / preserve case when replacing |
| `Alt+1` | Replace only the selected line (the panel stays open and moves to the next match) |
| `Alt+Enter` | Replace every target line |
| `Esc` | Close |

- Replace All opens the target files as buffers and replaces in them. The disk does not change until you save, and `u` / `Ctrl+Z` undoes it.
- When regex is on, you can use captures such as `$1` in the Replace field. When it is off, `$` is just a character.
- When there are more than 5000 results, Replace All is unavailable until you narrow the conditions.
- The search covers text files under Git (including untracked files that are not ignored). Outside Git it searches everything except build directories. It also searches the unsaved content of open buffers.
- The arguments of `:grep -x '*.lock,dist/**' -i '*.go' foo` and `:replace foo => bar` open the window with those values in the fields. `:grep` / `:replace` with no arguments opens it with the previous conditions.

### Excluding and including files in search

In the Include and Exclude fields, write comma-separated globs (for example `*.lock,dist/**`). With `:grep` / `:replace` you can also give them with `-x` / `--exclude=` (exclude) and `-i` / `--include=` (include). The initial values come from the `[search]` setting. Put anything you always want applied in `~/.config/shijimi-editor/config.toml` or `.shijimi-editor/config.toml`.

```toml
[search]
exclude = ["*.lock", "dist/**"]
include = []
```

## Agent integration

### Claude Code IDE integration

shijimi supports Claude Code's IDE integration protocol (the same one as the VS Code extension and claudecode.nvim). On startup it starts a WebSocket MCP server on a free port of 127.0.0.1, and writes the destination and an authentication token to the lock file `~/.claude/ide/<port>.lock` (0600; under `ide/` of `CLAUDE_CONFIG_DIR` if it is set). It removes the file on exit.

When you start `claude` in shijimi's terminal panel, it connects automatically through the environment variables `CLAUDE_CODE_SSE_PORT`, `ENABLE_IDE_INTEGRATION=true` and `FORCE_CODE_TERMINAL=true`. A Claude Code running in another terminal can be chosen with `/ide` if its working directory is under shijimi's root.

Tools the agent can use:

| Tool | What it does |
|------|------|
| `getCurrentSelection` / `getLatestSelection` | The selection (or the cursor position) and its file |
| `getOpenEditors` / `getWorkspaceFolders` | The open files / the roots |
| `getDiagnostics` | LSP diagnostics (all files if the URI is omitted) |
| `openFile` | Open a file (select a range with `startText` / `endText`) |
| `openDiff` | Show a change as a diff. **`y` approves, and `n` or `Esc` rejects.** Claude Code writes the file after you approve |
| `closeAllDiffTabs` / `close_tab` | Reject and close the diffs that are waiting |
| `checkDocumentDirty` / `saveDocument` | Check for unsaved changes / save |

- Whenever the selection or the cursor moves, it sends `selection_changed`.
- While connected, `Space a` (send the current context to the agent) sends `at_mentioned` instead of pasting. When not connected, it shows the preview and pastes into the terminal as before.
- Connections without an authentication token, and connections from a browser (with an `Origin` header), are refused.

### Control socket

A running shijimi creates a Unix socket (0600) and tells its location through the environment variable `SHIJIMI_SOCKET`. From a shell in the terminal panel you can run the following. Only operations that the IDE integration lacks are kept.

When `SHIJIMI_SOCKET` is not set (for example in a shell command bound to a key of the herdr terminal multiplexer, which passes only its own variables), `shj` looks for a running shijimi by itself. The socket is `$XDG_RUNTIME_DIR/shijimi-<uid>/<pid>.sock` (`shijimi-nightly-<uid>` for the nightly build; under the temporary directory when `XDG_RUNTIME_DIR` is not set), and shijimi started inside herdr (`HERDR_ENV=1`) also links it as `herdr-<HERDR_WORKSPACE_ID>/<HERDR_PANE_ID>.sock` in that directory. Inside a herdr workspace (`HERDR_WORKSPACE_ID` set), `shj` uses the link of its pane `HERDR_PANE_ID`, or the only shijimi running in the workspace; outside herdr it uses the only shijimi running for your user. Sockets that no longer accept a connection are skipped, and shijimi removes its own files when it quits. When none is found, or more than one, `shj` writes an error and exits with code 1 (set `SHIJIMI_SOCKET` to choose one).

- `shj diff [path]`: switch to diff mode (base `HEAD`). With `path`, opens that file as a diff
- `shj exec ":<command>"`: run a `:` command as it is (for example `shj exec ":preview"`). On success it writes the status-line text to standard output; on failure it writes the error text to standard error and exits with code 1. It returns an error without running commands that quit or discard (`:q` `:q!` `:wq` `:bc!` and so on), commands that open a picker when given no argument (`:o` `:theme` `:grep` `:replace` `:symbol` `:action`, and `:pr` with a non-numeric argument), and `:reload` and `:bc` on a file with unsaved changes

- `shj point <path> <line>[-<last line>] [text]`: point at lines of a file (for example `shj point server.go 35-37 "pass the timeout to the Store"`). shijimi-editor opens the file (its diff, at the changed side, when it is in the CHANGES list of diff mode), moves the cursor to the first line, lights the lines in yellow for 3 seconds and shows the text in a bubble under them. The bubble stays until the next key in the editor (`Esc` only closes it) or the next pointing. Without text there is no bubble. The keys stay where they are. A file that does not exist, a line outside the file, or an image, a video or a PDF is an error (exit code 1). Lines count from 1
- `shj tour <file.json>`: show a tour, the places an agent wants you to see, in order (`-` reads the JSON from standard input). The JSON is an array of stops: `[{"path": "server.go", "line": "35-37", "text": "..."}, ...]`. Each stop is shown as `shj point` shows it, with the heading `Tour 2/5` on the bubble (a stop without text gets a bubble with only the heading and the keys), and its lines stay lit until you move on. While the editor has the keys in Normal mode, `n` goes to the next stop, `p` to the previous one and `q` ends the tour (`n` on the last stop ends it too); the usual `n` and `p` come back when it ends. `Esc` only closes the bubble, and the status line keeps `TOUR 2/5`. Every stop is checked first: when one cannot be shown, it is an error that names it (exit code 1) and nothing changes. A new tour replaces the one running

- `shj mark add <path> <line> <text>` / `shj mark list` / `shj mark clear [path]`: leave a "look at this later" mark on a line, list the marks (one `path:line: text` a line), or remove all of them or those of one file. A line with a mark has a purple `◆` left of its line number and its text on a row of its own under it; CHANGES shows how many marks each file has (`◆2`). `]m` / `[m` go through the marks, `Space k d` removes the one on the cursor's line and `Space k l` lists them. A mark stays until you remove it, also after shijimi-editor is closed: the marks are kept per folder in your state directory (`~/.local/state/shijimi-editor/marks/`), not in the repository, and are never sent to GitHub. A mark remembers the number and the text of its line, and moves to the nearest line with the same text when the file changes. Lines count from 1; a file that does not exist, a line outside the file, an image, a video or a PDF, or no text is an error (exit code 1)

When the first argument is `diff` / `exec` / `point` / `tour` / `mark` / `skill`, it is treated as a subcommand. Write a file with the same name as `./diff`.

`shj skill install [destination]` writes a skill (`SKILL.md`) that describes how to use this command. Without a destination it writes to `~/.claude/skills/shijimi/`.

> `shj open` and `shj status` were removed and replaced by the IDE integration (`openFile` / `getOpenEditors` / `getCurrentSelection`).

### Inside a terminal multiplexer

When shijimi runs in a terminal multiplexer, `[experimental]` `multiplexer` is `true` in `config.toml` (the default is `true` in the nightly build and `false` in the stable build; the old key `herdr` is read as the same key) and the multiplexer is supported, ``Ctrl+` ``, `Space t`, `:sh`, `:sh <command>`, `:run` and `:!` use a pane of the multiplexer instead of the terminal panel. The multiplexer then detects the state of the agents run in the pane, notifies you and restores them.

Which multiplexer is used is set by `multiplexer` in `[terminal]`: `"auto"` (default), `"herdr"`, `"tmux"`, `"zellij"`, `"cmux"` or `"none"`. `"auto"` follows the parent processes of shijimi and takes the first multiplexer it finds, that is the innermost one when several are nested (for example tmux inside herdr); with none, or in a terminal of kisui-terminal, the terminal panel is used. `"none"` always uses the terminal panel. herdr, tmux, zellij, and cmux (macOS only) are supported. Without a supported multiplexer, or with `multiplexer = false`, the terminal panel is used as before.

The rest of this section describes [herdr](https://herdr.dev) (`HERDR_ENV=1`); tmux is described at the end.

- The first time, a pane is created right below shijimi's pane (`herdr pane split`) in the workspace root, with `SHIJIMI_SOCKET` and the IDE integration variables, and gets focus. The next time, the same pane is shown again; when it has ended, a new one is created. Pressing the key again hides it (zooms shijimi's pane), and `shj exec ":sh hide"` in the pane does the same. The key moves focus to the pane when it is shown; to come back, use herdr's key (`Ctrl+B` `k` by default).
- `:sh <command>` runs the command in the pane. `Space a` pastes the context into the pane without Enter (`at_mentioned` is unchanged while the IDE integration is connected).
- The pane ends with `exit` or herdr's `Ctrl+B x`, and shijimi closes the pane it created when it quits.
- The screen, scrolling, copying with the mouse and OSC 52 of the pane are herdr's, and shijimi's own keys (`Ctrl+Q`, ``Ctrl+` ``) do not work in it.

tmux 3.1 or later (`TMUX` set) works the same way. The pane is created with `tmux split-window -v -l 30%` below shijimi's pane (the one in `TMUX_PANE`), with the variables passed by `-e`; it is hidden and shown again by zooming shijimi's pane (`resize-pane -Z`), text is sent with `send-keys`, and the pane is closed with `kill-pane` when shijimi quits. To go back from the pane, use tmux's own keys (prefix, then an arrow key). shijimi does not set up tmux keys.

zellij 0.44 or later (`ZELLIJ` set; checked with 0.45.1) works the same way. The pane is created with `zellij action new-pane --direction down` below shijimi's pane, starting the shell through `env` to pass the variables, and gets focus (`focus-pane-id`). It is hidden and shown again with `toggle-fullscreen` on shijimi's pane, text is sent with `write-chars` (a command line) or `paste` (the context), and the pane is closed with `close-pane` when shijimi quits. Every action names the pane by `--pane-id`, so it works wherever the focus is. zellij has no way to set the size of a tiled pane, so the new pane takes half of the height (not 30%). To go back from the pane, use zellij's own keys (`Alt+Up` by default, or `Ctrl+P` then an arrow key). shijimi does not set up zellij keys or layouts.

cmux (macOS only; `CMUX_WORKSPACE_ID` and `CMUX_SURFACE_ID` set) also works, with these differences. The pane (a cmux "surface") is created below shijimi's surface with `cmux new-split down --surface <the surface of shijimi> --focus true --command ...`. `new-split` has neither a working directory nor an environment option, so the command that cmux types into the new pane's shell is `cd <root> && exec env <variables> <shell>`, which you can see in the pane. Text is sent with `cmux paste` (and `cmux send-key enter` for a command that is run), and the pane is closed with `cmux close-surface` when shijimi quits. cmux has no zoom, so hiding the pane only moves the focus back to shijimi's surface; the pane stays on the screen, and the next ``Ctrl+` `` moves the focus to it again. To go back to shijimi yourself, use cmux's keys for moving between panes. It is not chosen on Linux. The cmux commands were written from its CLI documentation and source and have not been tried in a real cmux yet.


## Editing the manual and the home page

The manual is built from `website/manual/` with [MkDocs Material](https://squidfunk.github.io/mkdocs-material/). The home page is the plain HTML in `website/home/`. When you push to `main`, GitHub Actions publishes both to GitHub Pages: the home page at `/kisui-terminal/shijimi-editor/` and the manual under its `manual/`. To preview the manual locally, run in `apps/editor/`:

```sh
pip install -r website/manual/requirements.txt
mkdocs serve --config-file website/manual/mkdocs.yml
```

The manual has an English page (`name.en.md`, the default) and a Japanese page (`name.ja.md`) for each page. When you change one, change the other too. `website/manual/check-translations.sh` checks that every page has both languages and the same structure, and CI runs it on pull requests (it also fails when only one language of a page changed; add `[skip-i18n-check]` to the pull request title to skip that part, for a typo fix for example).

The screenshots and the demo video of the home page (`website/home/images/`) are recorded with [vhs](https://github.com/charmbracelet/vhs), and the ones with images and mermaid diagrams are taken in kitty, because they need the Kitty graphics protocol. After a change to the screen, run `website/home/screenshots/record.sh` (it needs Nix) to record them again. The scenes are in `website/home/screenshots/tapes/` (vhs) and `website/home/screenshots/kitty/` (kitty).

## License

[MIT](LICENSE)

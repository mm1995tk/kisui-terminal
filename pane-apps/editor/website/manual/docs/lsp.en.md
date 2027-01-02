# LSP

shijimi uses language servers (LSP) to provide the following features.

| Feature | Key |
| --- | --- |
| Diagnostics | `]d` / `[d` to move, `Space l d` for a list |
| Completion | Automatic. `Ctrl+X` / `Ctrl+Space` for manual |
| Hover | `K` |
| Signature help (parameter display) | Automatic. `Space l p` for manual |
| Go to definition | `gd` |
| References | `gr` |
| Rename | `Space l r` |
| Code actions (quick fixes and refactorings) | `Space l .` |
| Symbol list (in the file) | `Space l s` |
| Symbol search (whole project) | `Space l S` |
| Format | `Space l f` |

## Code actions

`Space l .` lists the code actions available at the cursor. Choosing one applies it.

- The fix for a diagnostic hint (for example, gopls's "Loop can be simplified using slices.Contains") appears in this list.
- When there is a selection, the code actions for the selected range are shown. When there is no selection and the cursor is outside a diagnostic's range, the diagnostics on the cursor's line are used.
- Changes are not saved. Review them, then save with `Ctrl+S`.

## Symbol list

`Space l s` lists the functions, types, variables and so on in the open file. Choosing one jumps to its line.

- The list shows the kind (function, type, variable, and so on) and the line number. Nested symbols also show the names of their enclosing symbols.
- You can filter by typing.

`Space l S` searches the whole project for symbols by name.

- When you type a name, shijimi queries the language server and builds the list. The query is sent after you stop typing.
- Choosing one opens the file and jumps to the line of the definition.

## The hover popup

The hover popup (from `K` or the mouse) is split into sections.

- **Diagnostic**: the diagnostics at that position (errors, warnings and so on). Their severity is shown in color next to the heading. Where the diagnostic comes from (for example `compiler(UnusedVar)`) is a link when it has a page that explains it.
- **Signature**: the signature of the type or function (code).
- **Doc**: the documentation. URLs and Markdown links open in the browser when clicked.

A line separates the sections. The `●` left of a heading marks the current section; the others have `○`. The popup also opens where there is no hover information but there is a diagnostic.

While the popup is open, these keys work (the bottom row of the popup lists them too). Any other key closes it.

| Key | Action |
| --- | --- |
| `Tab` | Go to the next section, from the last one back to the first. The kind of section you chose is remembered, and the next popup starts there |
| `y` | Copy the current section only (a diagnostic's message, the signature's code, or the doc's text) |
| `Ctrl+D` / `Ctrl+U` | Scroll |
| `z` | Show the popup large in the middle of the editor (about two thirds of it). Press again to go back |

Clicking the copy icon at the right end of a heading also copies that section. Clicking a heading makes its section the current one.

## Hover with the mouse

If you rest the mouse on a word in the editor for 0.5 seconds, the hover for that position appears. The cursor does not move.

- The popup appears at the mouse position. It stays open while the mouse is over the popup, and you can scroll it with the wheel.
- It closes when the mouse leaves the word (moving to another character of the same word does not close it) and the popup, when you click outside the popup, or when you press a key.
- Press the left button inside the popup and drag to select its text; when you release, the selected text is copied to the clipboard (as in the terminal panel). The popup stays open, and the drag stops at the edge of the popup. Headings and the lines between sections are not copied.
- It opens only while the editor has focus. Any key other than [the popup's keys](#the-hover-popup) closes it.
- Nothing is shown when the language server is not running, when there is no hover information, or on errors.
- You can turn it off with `mouse-hover = false` under `[editor]` ([Configuration files](config.en.md)). When turned off, mouse movement events without a button press are not received either.

## Built-in settings

The settings for the following language servers are built in. If the server is on your PATH, it works without any configuration.

| Language | Server |
| --- | --- |
| Go | `gopls` |
| Rust | `rust-analyzer` |
| TypeScript / JavaScript (including JSX and TSX) | `tsgo` (TypeScript 7) when installed, otherwise `typescript-language-server` ([below](#typescript-7-tsgo)) |
| Python | `pylsp` |
| C / C++ | `clangd` |
| Nix | `nil` |
| Haskell | `haskell-language-server-wrapper` |
| Lua | `lua-language-server` |
| Bash | `bash-language-server` |
| Zig | `zls` |
| TOML | `taplo` |
| YAML | `yaml-language-server` |
| JSON | `vscode-json-language-server` |

Built-in `gopls` has `config = { semanticTokens = true }`, so semantic tokens are on by default. To turn them off, write `[language-server.gopls.config]` with `semanticTokens = false` in your settings.

`config` is merged key by key with the built-in one, and your values win. Nested tables are merged recursively; arrays are replaced. For example, `config = { gofumpt = true }` keeps `semanticTokens = true`.

### TypeScript 7 (tsgo) {#typescript-7-tsgo}

TypeScript and JavaScript (TSX and JSX too) use TypeScript 7, the Go port, without any settings when it is installed. Its built-in server is `tsgo`, with `args = ["--lsp", "--stdio"]`. Its command is the first of these that is found:

1. `tsgo` on your PATH. Only the Go port uses this name, so its version is not checked.
2. `tsc` on your PATH whose `tsc --version` is `Version 7` or later. Nix, for one, installs TypeScript 7 as `tsc`. An older `tsc` (version 6 and before, the Node.js one) is never started as a language server.

When neither is found, `typescript-language-server --stdio` is used as before, and so is its error when it is not installed either.

- **When it is looked for**: when a TypeScript or JavaScript file is opened for the first time in the session. Opening other files and starting the editor run nothing more. `tsc --version` runs in the background, so typing and drawing go on; it is given 2 seconds, and a `tsc` that does not answer in time is taken as not the Go port. Until it answers, the file is not open on the TypeScript server (hover and the like say that the server does not support them, as while a server is starting), and the status line shows no server for it. The answer is kept until `Space l R`.
- **The settings that apply**: those of `[language-server.tsgo]` (`args`, `environment`, `config`), whether the server was chosen by itself or by `language-servers = ["tsgo"]`, and whichever command it runs. The `config` of `[language-server.typescript-language-server]` does not reach it.
- **A command of your own**: with `command` in `[language-server.tsgo]` in your own `~/.config/shijimi-editor/languages.toml`, that command is used as it is, without looking for `tsgo` or `tsc`. When it is not found, it is an error; `typescript-language-server` is not used in its place.
- **Keeping `typescript-language-server`**: write `language-servers = ["typescript-language-server"]` for the language (`typescript`, `tsx`, `javascript`, `jsx`). Writing anything in `[language-server.typescript-language-server]`, even only `config`, in your own folder or in the project's `.shijimi-editor/` (`languages.local.toml` too), also keeps it: that `config` would not reach `tsgo`.
- **Naming the Go port**: write `language-servers = ["tsgo"]`. It uses a `tsc` of version 7 or later too, when there is no `tsgo`. When neither is found, it is an error.

```toml
# ~/.config/shijimi-editor/languages.toml
[[language]]
name = "typescript"
language-servers = ["typescript-language-server"]   # keep the Node.js server for .ts
```

Which server an open file uses is chosen when it is opened. After installing the Go port, or after changing `language-servers`, `[language-server.tsgo]` or `[language-server.typescript-language-server]`, press `Space l R` to choose again for the open files. `Space o r` applies the change only to files opened afterwards.

## Colors from semantic tokens

When the language server returns semantic tokens, their colors are drawn over the editor's colors (from lexical analysis). Type names and variable names, and control keywords such as `return` and `if` and other keywords, get different colors, as in VS Code's Dark+ / Light+.

- The lexical colors are always there. They do not disappear while the language server is starting or while the result is being fetched again after an edit. Lines you have not edited keep the colors of the previous result.
- Without a language server, or with one that does not support semantic tokens, only the lexical colors are used.
- The same mechanism works with any language server. The mapping of colors is part of each theme, so switching the theme also changes the semantic token colors. Kinds that are not in the mapping (strings, numbers, comments, and so on) keep the lexical colors.
- To turn semantic tokens off, use the setting of each language server. For gopls, it is `semanticTokens = false` (see above).

## Writing settings

Settings go in `languages.toml`, which uses Helix's format.
If you are moving from Helix, copy your `languages.toml` to `~/.config/shijimi-editor/` and delete the keys that are not in the table below; shijimi-editor ignores keys it does not read and shows them as a warning ([Configuration files](config.en.md#unknown-keys-are-ignored)).
Where files are read from and in what order is described in [Configuration files](config.en.md).

```toml
# ~/.config/shijimi-editor/languages.toml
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

The supported keys are as follows.

| Section | Keys |
| --- | --- |
| `[language-server.*]` | `command` `args` `config` `environment` |
| `[[language]]` | `name` `language-id` `file-types` `roots` `language-servers` `indent.tab-width` `indent.unit` `formatter` |

`roots` is the names of the files that decide which folder a language server starts in. The editor looks for them from the folder of the file up to the folder you opened. An earlier name wins: the next one is looked for only when the earlier one is nowhere on the way. For example, Rust has `["Cargo.lock", "Cargo.toml"]`, so every crate of a Cargo workspace uses one `rust-analyzer`, started in the folder that has `Cargo.lock`.

`command`, `args` and `environment` of a `[language-server.*]`, and `formatter`, choose what the editor runs, so they are read only from your own `~/.config/shijimi-editor/`. In a project's `.shijimi-editor/languages.toml` they are a mistake ([Configuration files](config.en.md#if-a-file-has-a-mistake)). A project can choose among the servers you have (`language-servers`) and set their `config`:

```toml
# .shijimi-editor/languages.toml
[language-server.gopls]
config = { gofumpt = true }

[[language]]
name = "go"
language-servers = ["gopls"]
```

## The width of the indentation

One setting, `indent.tab-width` in `[[language]]`, is both the width of the indentation and how wide a tab looks. It is a number from 1 to 16.

```toml
# ~/.config/shijimi-editor/languages.toml
[[language]]
name = "typescript"
indent = { tab-width = 4 }
```

- In a language written with spaces, it is the number of spaces of one level.
- In a language written with tabs (such as Go), and in a file written with tabs, it is how wide a tab looks.
- Without it, it is 2 for TypeScript and JavaScript (TSX and JSX too), JSON, YAML, CSS, Nix, TOML and the shell, and 4 for the others.

Tab, a new line, `>` / `<` and the formatting of the language server (`Space l f`) use the same indentation. `Spaces: 2` at the bottom right is the indentation now. A file written with tabs is indented with tabs. Go files and Makefiles always use tabs.

After you change the settings, open the editor again, or press `Space o r` (reload the settings) and then `Space l R` (restart the language servers). The files that are open follow the new settings too.

How many spaces the file you opened uses does not count. A TypeScript file written with 4 spaces becomes 2 when it is formatted, unless your settings say otherwise.

To choose between tabs and spaces too, write `indent.unit`: `unit = "\t"` is a tab, and `unit = "  "` is 2 spaces. It takes priority over how the file is written.

## Formatting with a formatter

`Space l f` normally asks the language server to format.
If you want to use a formatting tool that does not run as a language server (oxfmt, nixfmt, and so on), or you have two or more language servers and want to choose which one formats, write `formatter` in `[[language]]`.
For languages that have a `formatter`, it takes priority over the language server.

```toml
[[language]]
name = "typescript"
formatter = { command = "oxfmt", args = ["--stdin-filepath", "%{buffer_name}"] }

[[language]]
name = "nix"
formatter = { command = "nixfmt" }
```

- `%{buffer_name}` in `args` is replaced with the path of the file being formatted (relative to the project root).
- The command runs in the project root.
- The buffer content (including unsaved content) is passed on standard input, and standard output becomes the new content.
- Only the changed lines are replaced, so the cursor and scroll position do not move. Formatting can be undone with a single undo (`u` / `Ctrl+Z`).
- If the command exits with a non-zero status, is not found, or does not finish in 10 seconds, the buffer is left unchanged. The first line of standard error is shown in the status line.
- There is no format on save, because auto save would move the text you are typing every time. Format with `Space l f`.

## Restarting

| Command | Action |
| --- | --- |
| `Space l R` | Restart the language server |
| `Space o r` | Reload the configuration files |

## Signature help (parameter display)

When you type the `(` of a function or the `,` between arguments, the function's parameter list appears one line above the cursor. The current parameter is bold.

- It disappears with `)` or `Esc`. It also disappears when the cursor moves to another line.
- To show it manually, use `Space l p` (it works outside insert mode too). `Ctrl+Shift+Space` cannot be used because terminals send it as the same signal as `Ctrl+Space`.
- The characters that trigger it automatically are the `triggerCharacters` reported by the language server. If it reports none, they are `(` and `,`.

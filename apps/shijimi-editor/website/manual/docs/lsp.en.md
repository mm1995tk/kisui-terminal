# LSP

shijimi uses language servers (LSP) to provide the following features.

| Feature | Key |
| --- | --- |
| Diagnostics | `]d` / `[d` to move, `Space l d` for a list |
| Completion | Automatic. `Ctrl+X` / `Ctrl+Space` for manual |
| Hover | `K` |
| Signature help (parameter display) | Automatic. `Space l p` / `:signature` for manual |
| Go to definition | `gd` |
| References | `gr` |
| Rename | `Space l r` |
| Code actions (quick fixes and refactorings) | `Space l .` / `:action` |
| Symbol list (in the file) | `Space l s` / `:symbol` |
| Symbol search (whole project) | `Space l S` / `:symbol-all` |
| Format | `Space l f` / `:fmt` |

## Code actions

`Space l .` (or `:action`) lists the code actions available at the cursor. Choosing one applies it.

- The fix for a diagnostic hint (for example, gopls's "Loop can be simplified using slices.Contains") appears in this list.
- When there is a selection, the code actions for the selected range are shown. When there is no selection and the cursor is outside a diagnostic's range, the diagnostics on the cursor's line are used.
- Changes are not saved. Review them, then save with `:w`.

## Symbol list

`Space l s` (or `:symbol`) lists the functions, types, variables and so on in the open file. Choosing one jumps to its line.

- The list shows the kind (function, type, variable, and so on) and the line number. Nested symbols also show the names of their enclosing symbols.
- You can filter by typing.

`Space l S` (or `:symbol-all`) searches the whole project for symbols by name.

- When you type a name, shijimi queries the language server and builds the list. The query is sent after you stop typing.
- Choosing one opens the file and jumps to the line of the definition.

## Hover with the mouse

If you rest the mouse on a word in the editor for 0.5 seconds, the hover for that position appears. The cursor does not move.

- The popup appears at the mouse position. It stays open while the mouse is over the popup, and you can scroll it with the wheel.
- It closes when the mouse leaves the word (moving to another character of the same word does not close it) and the popup, when you click outside the popup, or when you press a key.
- Press the left button inside the popup and drag to select its text; when you release, the selected text is copied to the clipboard (as in the terminal panel). The popup stays open, and the drag stops at the edge of the popup. `y` and `[Copy]` still copy the whole Markdown source.
- It opens only while the editor has focus. The popup does not take keys; pressing a key closes it.
- Nothing is shown when the language server is not running, when there is no hover information, or on errors.
- You can turn it off with `mouse-hover = false` under `[editor]` ([Configuration files](config.md)). When turned off, mouse movement events without a button press are not received either.

## Built-in settings

The settings for the following language servers are built in. If the server is on your PATH, it works without any configuration.

| Language | Server |
| --- | --- |
| Go | `gopls` |
| Rust | `rust-analyzer` |
| TypeScript / JavaScript (including JSX and TSX) | `typescript-language-server` |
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

## Colors from semantic tokens

When the language server returns semantic tokens, their colors are drawn over the editor's colors (from lexical analysis). Type names and variable names, and control keywords such as `return` and `if` and other keywords, get different colors, as in VS Code's Dark+ / Light+.

- The lexical colors are always there. They do not disappear while the language server is starting or while the result is being fetched again after an edit. Lines you have not edited keep the colors of the previous result.
- Without a language server, or with one that does not support semantic tokens, only the lexical colors are used.
- The same mechanism works with any language server. The mapping of colors is part of each theme, so switching the theme also changes the semantic token colors. Kinds that are not in the mapping (strings, numbers, comments, and so on) keep the lexical colors.
- To turn semantic tokens off, use the setting of each language server. For gopls, it is `semanticTokens = false` (see above).

## Writing settings

Settings go in `languages.toml`, which uses Helix's format.
If you are moving from Helix, copy your `languages.toml` to `~/.config/shijimi-editor/` and delete the keys that are not in the table below; shijimi-editor ignores keys it does not read and shows them as a warning ([Configuration files](config.md#unknown-keys-are-ignored)).
Where files are read from and in what order is described in [Configuration files](config.md).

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
| `[[language]]` | `name` `language-id` `file-types` `roots` `language-servers` `indent.unit` `formatter` |

`command`, `args` and `environment` of a `[language-server.*]`, and `formatter`, choose what the editor runs, so they are read only from your own `~/.config/shijimi-editor/`. In a project's `.shijimi-editor/languages.toml` they are a mistake ([Configuration files](config.md#if-a-file-has-a-mistake)). A project can choose among the servers you have (`language-servers`) and set their `config`:

```toml
# .shijimi-editor/languages.toml
[language-server.gopls]
config = { gofumpt = true }

[[language]]
name = "go"
language-servers = ["gopls"]
```

## Formatting with a formatter

`:fmt` normally asks the language server to format.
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
- There is no format on save, because auto save would move the text you are typing every time. Format with `:fmt`.

## Restarting

| Command | Action |
| --- | --- |
| `:lsp-restart` | Restart the language server |
| `:config-reload` | Reload the configuration files |

## Signature help (parameter display)

When you type the `(` of a function or the `,` between arguments, the function's parameter list appears one line above the cursor. The current parameter is bold.

- It disappears with `)` or `Esc`. It also disappears when the cursor moves to another line.
- To show it manually, use `:signature` (it works outside insert mode too). `Ctrl+Shift+Space` cannot be used because terminals send it as the same signal as `Ctrl+Space`.
- The characters that trigger it automatically are the `triggerCharacters` reported by the language server. If it reports none, they are `(` and `,`.

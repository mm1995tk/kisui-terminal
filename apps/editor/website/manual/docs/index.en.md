# shijimi

shijimi is a terminal-based integrated development environment (TUI). The command is `shj`.

- The screen layout follows **VS Code**.
- Editing is Helix-style modal editing.

## Features

| Feature | Description | Page |
| --- | --- | --- |
| Modal editing | Helix-style normal / insert / select modes. Multiple cursors | [Editing (Helix mode)](editing-helix.en.md) |
| File tree | Shows the Git status as M / U / A | [Files and search](files.en.md) |
| Search and replace | Search and replace across the whole project (floating window) | [Files and search](files.en.md) |
| LSP | Diagnostics, completion, hover, signature help, go to definition, references, rename, code actions, symbol list, formatting | [LSP](lsp.en.md) |
| Diff mode | Edit while viewing whole files as diffs. The base is `HEAD` or the base of a pull request | [Diff mode](review.en.md) |
| Preview | Markdown (including mermaid) and images | [Preview](preview.en.md) |
| Terminal | A terminal panel at the bottom of the screen | [Terminal](terminal.en.md) |
| Browser | Where URLs open | [External browser](browser.en.md) |
| Agent integration | Claude Code IDE integration. Pass the selection to an AI agent | [AI agent integration](agent.en.md) |

## Where to start

1. [Installation and startup](install.en.md)
2. [Understanding the screen](screen.en.md)
3. [Editing (Helix mode)](editing-helix.en.md)

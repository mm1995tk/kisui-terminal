# AI agent integration

shijimi works with an AI agent that runs in the terminal panel (such as Claude Code), through the IDE integration, the context you send it, and the `shj` commands it runs.

## Claude Code IDE integration

shijimi supports Claude Code's IDE integration protocol, the same protocol used by the VS Code extension and claudecode.nvim.

- On startup, it starts a WebSocket MCP server on a free port of `127.0.0.1`.
- It writes the connection target and an authentication token to the lock file `~/.claude/ide/<port>.lock` (permission 0600). If `CLAUDE_CONFIG_DIR` is set, it writes under `ide/` there. The file is removed on exit.
- When you start `claude` in shijimi's terminal panel, it connects automatically.
- Claude Code running in an outside terminal can be selected with `/ide` if its working directory is under shijimi's root.
- Connections without the authentication token, and connections from a browser (with an `Origin` header), are rejected.

### Tools available to the agent

| Tool | Content |
| --- | --- |
| `getCurrentSelection` / `getLatestSelection` | The selection (or the cursor position if none) and the file |
| `getOpenEditors` / `getWorkspaceFolders` | Open files / roots |
| `getDiagnostics` | LSP diagnostics. All files if the URI is omitted |
| `openFile` | Open a file. Select a range with `startText` / `endText` |
| `openDiff` | Show a change as a diff. **`y` approves, `n` or `Esc` rejects** |
| `closeAllDiffTabs` / `close_tab` | Reject and close pending diffs |
| `checkDocumentDirty` / `saveDocument` | Check whether there are unsaved changes / save |

- Even if you approve in `openDiff`, shijimi does not write the file. Claude Code writes after the approval.
- While the diff of `openDiff` is shown, `?` shows the list of its keys at the bottom right of the screen. `Esc` or `?` closes only the list (without the list, `Esc` rejects).
- Whenever the selection or the cursor moves, shijimi sends `selection_changed`.

## Sending the current context to the agent

Run it with any of these:

- `Space a`
- The command palette

The selection (or the cursor line if nothing is selected) is formatted as follows:

1. `path:start-line-end-line`
2. The selected text (a code block)
3. Diagnostics (errors, warnings and so on) that touch those lines

When connected through the IDE integration, the formatted text is sent to Claude Code as `at_mentioned`.
When not connected, it appears in a preview.

| Key | Action |
| --- | --- |
| `Enter` | Paste into the terminal panel (does not send `Enter`) |
| `Esc` / `q` | Cancel |
| `j` / `k` | Scroll the preview |

- Available only for saved files.
- Parts beyond 200 lines are omitted.

## Controlling shijimi from the shell

On startup, shijimi creates a Unix socket (permission 0600).
Its location is placed in the environment variable `SHIJIMI_SOCKET` of the shell in the terminal panel.
The following command is available in that shell. Only operations that the IDE integration lacks are kept.

When `SHIJIMI_SOCKET` is not set, `shj` looks for a running shijimi by itself.
The socket is `$XDG_RUNTIME_DIR/shijimi-<uid>/<pid>.sock` (`shijimi-nightly-<uid>` for the nightly build; under the temporary directory when `XDG_RUNTIME_DIR` is not set).
shijimi started inside the herdr terminal multiplexer (`HERDR_ENV=1`) also links it as `herdr-<HERDR_WORKSPACE_ID>/<HERDR_PANE_ID>.sock` in that directory.
Inside a herdr workspace (`HERDR_WORKSPACE_ID` set), `shj` uses the link of its pane `HERDR_PANE_ID`, or the only shijimi running in the workspace.
Outside herdr, it uses the only shijimi running for your user.
Sockets that no longer accept a connection are skipped, and shijimi removes its own files when it quits.
When none is found, or more than one, `shj` writes an error and exits with code 1. Set `SHIJIMI_SOCKET` to choose one.
This lets a shell command bound to a key of herdr run `shj exec ":sh hide"`, for example.

| Command | Action |
| --- | --- |
| `shj diff [path]` | Switch to diff mode (base `HEAD`). With a path, opens that file in diff view |
| `shj point <path> <line>[-<last line>] [text]` | Point at lines of a file. See [Pointing at lines](#pointing-at-lines) |
| `shj tour <file.json>` | Show a tour of places, which you step through. See [Tours](#tours) |
| `shj mark add <path> <line> <text>` / `shj mark list` / `shj mark clear [path]` | Leave a "look at this later" mark on a line, list the marks, remove them. See [Marks](#marks) |

!!! note "Removed commands"
    `shj open` and `shj status` were removed. They were replaced by the IDE integration's `openFile` and `getOpenEditors` / `getCurrentSelection`.

### Pointing at lines

When an agent explains a change to you, it can show you the place it talks about with `shj point`:

```sh
shj point server.go 35-37 "The request's context gets s.timeout and goes to the Store."
```

- shijimi-editor opens the file and moves the cursor to the first of the lines, scrolling so that they are in view. When the file is in the CHANGES list of diff mode, it opens its diff and points at the lines of the right side (after the change).
- The lines turn yellow for 3 seconds, with a yellow band left of the line numbers. Lines of a diff turn yellow too.
- The text appears in a bubble right under the lines, as wide as the pane, with the heading `AI`. The lines below move down to make room, so the bubble does not hide them. It stays until you press the next key in the editor or the agent points again. `Esc` only closes it; any other key closes it and then works as usual. Without text, only the lines are lit.
- The keys stay where they are: while the agent runs in the terminal panel, you go on talking to it.
- Lines count from 1. Without a last line, it points at one line. A file that does not exist, a line outside the file, or an image, a video or a PDF is an error: `shj` writes it to standard error and exits with code 1.

### Tours

When an agent explains a pull request, it can line up the places it wants you to see as a tour, and you step through them at your own pace:

```sh
shj tour tour.json     # - reads the JSON from standard input
```

```json
[
  {"path": "server.go", "line": "35-37", "text": "The request's context gets s.timeout"},
  {"path": "store.go",  "line": "12",    "text": "The list is sorted by name here"}
]
```

- The tour starts at the first stop. Each stop is shown as [`shj point`](#pointing-at-lines) shows it: the file (or its diff) opens, the cursor goes to the first line and the text appears in a bubble with the heading `Tour 2/5`.
- The lines of the stop stay yellow until you move to another stop.
- The status line shows `TOUR 2/5` on yellow right of the mode, so that you know a tour is on and where you are, also after closing the bubble.
- While the editor has the keys in Normal mode, the tour takes these keys before the editor (the usual `n` and `p` come back when the tour ends):

| Key | Action |
| --- | --- |
| `n` | Go to the next stop. On the last stop, end the tour |
| `p` | Go back to the previous stop |
| `q` | End the tour |
| `?` | Show the list of the tour's keys at the bottom right of the screen. `Esc` or `?` closes it |

- The bubble shows the keys you can use there: no `p prev` on the first stop and no `n next` on the last. A stop without text still gets a bubble, with only its heading and keys.
- `Esc` only closes the bubble. The tour goes on, and `n` / `p` show the bubble again.
- Files cannot be edited during a tour, because an edit would make its lines and its explanations out of date. A key that edits tells you so on the status line. End the tour with `q` to edit. Changes you had not saved yet can still be saved.
- Every stop is checked before the tour starts. When one cannot be shown (no such file, a line outside the file, an image, a video or a PDF), `shj` writes an error that names the stop and exits with code 1, and nothing changes. A new tour replaces the one running.
- Paths are relative to the current directory, as in `shj point`.

### Marks

While an agent explains a pull request or reviews a change, it can leave a "look at this later" mark on a line it cannot decide about at once. A mark stays until you remove it, also after shijimi-editor is closed. It is only on your machine and is never sent to GitHub.

```sh
shj mark add server.go 37 "Check what happens when List is slow"
shj mark list              # the marks, one "path:line: text" a line
shj mark clear [path]      # remove all the marks, or those of one file
```

- A line with a mark has a purple `◆` left of its line number, and its text on a row of its own right under it (purple text on a light purple background). The row has no line number and the cursor does not stop on it. In a split diff, the other side gets an empty row there so that the two sides stay level.
- The CHANGES list shows how many marks each file has (`◆2`, left of the numbers of added and deleted lines).
- When the cursor is on a line with a mark, the row of keys at the foot (the status line outside diff mode) shows `]m:next mark  [m:prev mark  Space k d:done (remove)  Space k l:list`.
- The keys:

| Key | Action |
| --- | --- |
| `]m` / `[m` | Go to the next / previous mark, on into the next file |
| `Space k n` / `Space k p` | The same as `]m` / `[m` |
| `Space k d` | Remove the mark of the cursor's line (you have looked at it) |
| `Space k D` | Remove all the marks of this file |
| `Space k l` | List the marks; picking one goes there |

- A mark remembers the number and the text of its line. When the file changes and the text moves, the mark moves to the nearest line with the same text; when no line has it, the mark stays on its number.
- The marks are kept per folder in a file of your state directory (`$XDG_STATE_HOME/shijimi-editor/marks/`, or `~/.local/state/shijimi-editor/marks/`), next to the list of trusted folders. Nothing is written in the repository.
- Lines count from 1, and a mark is on one line. Adding a mark to a line that has one replaces its text. A file that does not exist, a line outside the file, an image, a video or a PDF, or no text is an error (exit code 1). Paths are relative to the current directory, as in `shj point`.

## Inside herdr, tmux, zellij and cmux

When shijimi runs in herdr (`HERDR_ENV=1`), tmux (`TMUX` set), zellij (`ZELLIJ` set) or cmux on macOS (`CMUX_SURFACE_ID` set) and `[experimental]` `multiplexer` is `true`, ``Ctrl+` ``, `Space t` and `Space a` use a pane of the multiplexer instead of the terminal panel ([Terminal](terminal.en.md#inside-a-terminal-multiplexer)).
The pane gets the same environment variables, so `claude` started there connects to the IDE integration, and `Space a` pastes the context into the pane without sending Enter (while connected, `at_mentioned` is sent as before).

## Installing the skill

```sh
shj skill install [destination]
```

This writes a skill (`SKILL.md`) that describes how to use `shj diff`, `shj exec`, `shj point`, `shj tour` and `shj mark`.
If you omit the destination, it writes to `~/.claude/skills/shijimi/`.
Claude Code reads this skill and becomes able to open diffs in shijimi.

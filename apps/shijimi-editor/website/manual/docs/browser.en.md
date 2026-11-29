# External browser

shijimi-editor has no built-in browser and no command that opens a URL. Open web pages in the browser on your own machine. For a development server running on a remote VM, forward the port yourself with `ssh -L <local port>:127.0.0.1:<server port> <host>` and open `http://localhost:<local port>` in your local browser. In kisui-terminal you do not need to (see below).

## Opening a URL

- In a terminal, use the terminal's own way: click the URL (iTerm2, WezTerm, Ghostty, kitty and others open it with a click or a key).
- In kisui-terminal, click a URL on the screen (`Cmd`/`Ctrl` + click). It opens in the default browser of your own machine. For a `localhost` URL shown in a terminal on a remote (ssh) machine, kisui-terminal relays the port over ssh (`kisui relay`) and opens the page through it. See the manual of kisui-terminal.
- `Space v o` in [diff mode](review.md) opens the pull request in an external browser. When `shj` runs in a pane of kisui-terminal, kisui-terminal opens it in the browser of your own machine, even over SSH. Otherwise it uses `xdg-open` on Linux and `open` on macOS, and over SSH it does not open it but copies the URL. It also copies the URL if it cannot be opened.

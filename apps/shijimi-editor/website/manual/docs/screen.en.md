# Understanding the screen

The screen has the same layout as VS Code.

| Place | Contents | Toggle |
| --- | --- | --- |
| Left | File tree | `Space w b` |
| Top | Title line (the path of the open file, and ● when unsaved) | — |
| Center | The contents of the open file: editor, preview, browser, and so on | — |
| Bottom | Terminal panel | ``Ctrl+` `` |
| Right | Suggestions panel ([AI agent integration](agent.md)) | `Space i` |
| Very bottom | Status bar | — |

While in [diff mode](review.md), a header is added at the top and a help line above the status bar.

## Moving focus

- `Space e`: move to the file tree.
- `Space g c`: in diff mode, move to CHANGES.
- `Esc` in the file tree: go back to the editor.
- `Space i`: move to the suggestions panel. Press it again to close.
- Clicking with the mouse also moves focus there.

## Status bar

On the left, from the left, it shows:

1. The mode (when the editor has focus in Helix mode): `NOR` (normal), `INS` (insert), `SEL` (select). Keys you have pressed partway, such as `Space`, are shown too.
2. Only during a tour, where you are in it, on yellow (in the form `TOUR 2/5`; see [Tours](agent.md#tours))
3. The Git branch name (in the form `⎇ main`)
4. When focus is not on the editor, the name of that place ("File tree", "Terminal", "Suggestions"; English in the Japanese screen too)
5. The number of diagnostics (`● errors  ▲ warnings`)
6. When the suggestions panel is not shown, the number of suggestions (`Suggestions N (Space i)`)

On the right, it shows:

1. The cursor position (`line:column`). With multiple cursors, the number of cursors. During a selection, the number of selected characters
2. The indentation (`Spaces: 4` or `Tab`)
3. The language name and the LSP status

## Resizing panes

Press `Space w r` to enter resize mode.

| Key | Action |
| --- | --- |
| `←` / `→` (`h` / `l`) | Move the left/right border of the focused pane 2 columns left / right |
| `↑` / `↓` (`k` / `j`) | Move the top/bottom border of the focused pane 2 rows up / down |
| `<` / `>` | Boundary between the editor and the preview |
| `=` | Reset to the initial values |
| `Esc` | Leave resize mode |

The focused pane decides which border the arrow keys move. The borders they move are drawn in the accent color while resize mode is on (in diff mode, the boundary between the explorer and CHANGES is the CHANGES heading row, which is drawn in the accent color). A border you drag with the mouse is drawn the same way.

| Focused pane | `←` / `→` | `↑` / `↓` |
| --- | --- | --- |
| Explorer / CHANGES | Right edge of the sidebar | In diff mode, the boundary between the explorer and CHANGES. Otherwise the top of the terminal |
| Editor | In a split diff, the `│` between left and right. Otherwise the border with the preview or the suggestions panel. If there is neither, the right edge of the sidebar | Top of the terminal |
| Terminal | Right edge of the sidebar | Top of the terminal |
| Suggestions panel | Left edge of the suggestions panel | Top of the terminal |

You can also change them by dragging the border with the mouse.
In diff mode, dragging the boundary between the explorer and CHANGES (the CHANGES heading row) changes the height ratio of the top and bottom. Neither becomes smaller than 3 rows. `=` resets it to 7:3. The ratio is kept when you change the height of the terminal.
The sizes are kept until you quit shijimi.

In kisui-terminal, the border you can move is the one between the sidebar and the terminals to its right. Drag it with the mouse, and double-click it to reset it. `Alt+R` enters resize mode: `←` `→` (`h` `l`) move the border, `=` resets it, and `Esc`, `Enter`, `q` or `Alt+R` leave the mode. The border is drawn in the machine color while it moves. The terminals laid out side by side have no borders to move. kisui-terminal keeps the size when you restart it. kisui-terminal takes `Alt+R` itself, so it does not reach a `shj` in a terminal.

In kisui-terminal, `Ctrl+Shift+M` (on a Mac, `Cmd+Shift+Enter`) hides every terminal pane except the focused one. Press it again to bring them back. Hidden terminals keep running and come back as they were. It works in whichever pane has the focus, whether or not `shj` is running there.

## Switching files

There is no tab bar. The files you have opened are kept in a list, and only the current one is shown, with its path on the title line. To see two files at once, [split the editor](#split-editor).

| Key | Action |
| --- | --- |
| `Space b b` / Quick Open (`Space f`) | Pick from the open files / any file |
| `ga` | Go back and forth between the last file and this one |
| `Ctrl+O` / `Ctrl+I` | Go back / forward to where you jumped from |
| `Space b d` | Close the current file (remove it from the list) |

## Split editor

You can split the editor into two panes side by side, to read two files together (an implementation and its test, for example). Each pane has its own title line. There is no up-and-down split and no third pane. Most of the time there is one pane.

| Key | Action |
| --- | --- |
| `Space w v` | Split. The current file stays on the left, and the right pane, which takes the focus, shows the last file (`ga`). If there is none, the file picker opens |
| `Space w h` / `Space w l` / `Space w w` | Move the focus to the left pane / the right pane / the other pane (also: click or scroll in a pane). In diff mode they move the cursor to the left / right side of the diff |
| `Space w q` / `Space w o` | Close the split. `q` keeps the other pane's file and `o` keeps the focused pane's file. The closed file stays in the list of open files |

`:vsplit` (`:vs`) and `:only` do the same from the command line, and the command palette has them too.

- `Space b b`, `ga` and `Ctrl+O` / `Ctrl+I` act on the focused pane. Each pane keeps its own last file for `ga`. The other pane is not touched; a file the other pane shows is swapped into this pane.
- The same file is never in both panes. Opening a file that the other pane shows (from the file tree, for example) moves the focus to that pane.
- `Space b d` closes the focused pane's file. The split closes too, and the other file fills the area.
- The two panes are the same width (the mouse cannot resize them). The split needs an editor area at least 41 columns wide.
- In diff mode the editor is one pane, and the split comes back when you leave diff mode. The Markdown preview and images work inside a pane.

## Command palette

Open the command palette with `Space ?`.
Type part of a name and choose the operation to run. You can run operations whose keys you do not remember from here.

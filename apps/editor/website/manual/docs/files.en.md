# Files and search

## Opening files

| Method                   | Action                                           |
| ------------------------ | ------------------------------------------------ |
| `Space f`                | Quick Open. Type part of a file name and pick it |
| `Space b b`              | Pick from the list of open buffers               |
| `Space b n`              | New file (asks for a name)                       |
| `Enter` in the file tree | Open the selected file                           |

## Saving

| Method      | Action               |
| ----------- | -------------------- |
| `Ctrl+S`    | Save                 |
| `Space b a` | Save to another path |
| `Space b S` | Save all             |

**Auto save** is enabled by default. It saves when editing pauses for 1 second. Unnamed files are not saved. While the editor asks whether to discard the changes, it does not save them; it does once you choose to keep them. You can turn it off with `[editor.auto-save.after-delay] enable = false` (see [Configuration](config.md)).

## File tree

`Space w b` toggles it. `Space e` moves focus to it, with its cursor on the file being edited.

The editor in a pane of [kisui-terminal](https://github.com/mm1995tk/kisui-terminal) shows the file tree and CHANGES in the sidebar of kisui-terminal, with the same keys. A `shj` in a terminal shows them in its own screen, in kisui-terminal too.

The sort order is: folders starting with a dot, other folders, files starting with a dot, other files. Within each group, names are sorted by letters, ignoring case.

Files and folders matched by `.gitignore` are shown dimmed. They get no Git status letter (M / U / A).

| Key                 | Action                                                                                                                                                                    |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `j` / `k`           | Move down / up                                                                                                                                                            |
| `Ctrl+D` / `Ctrl+U` | Half a screen down / up                                                                                                                                                   |
| `g` / `G`           | First / last                                                                                                                                                              |
| `Enter` / `o`       | Open the file and move to the editor. Toggle a folder                                                                                                                     |
| `l`                 | Open the file as a preview (focus stays in the tree). Expand a folder                                                                                                     |
| `h`                 | Collapse the folder. If already collapsed, go to the parent folder                                                                                                        |
| `a` / `n`           | New file                                                                                                                                                                  |
| `A` / `N`           | New folder                                                                                                                                                                |
| `r`                 | Rename                                                                                                                                                                    |
| `d` / `Delete`      | Delete. The status line asks first: `y` deletes, `n` or `Esc` keeps it                                                                                                    |
| `y` / `Y`           | Copy the relative / absolute path of the selected item ("File: Copy relative path" and "File: Copy absolute path" in the command palette use the file of the current tab) |
| `R`                 | Refresh the tree                                                                                                                                                          |
| `Esc` / `q`         | Back to the editor                                                                                                                                                        |
| `Tab`               | Move to CHANGES (in diff mode); otherwise back to the editor                                                                                                              |
| `?`                 | Show the list of these keys at the bottom right of the screen. `Esc` or `?` closes it                                                                                     |

You can also copy the path of the current file by clicking the copy icon at the start of the title row of the editor (the header row in diff mode). It copies the relative path, as `Space b y` does. After the copy, the icon turns green with a check for a moment. With `file-icons = false`, the word `copy` stands in for the icon and changes to `copied`.

### Opening as a preview

Clicking a file or pressing `l` opens it as a **preview**. A preview is not kept in the list of open files unless you edit it.

- There is only one preview. Opening another file as a preview replaces it, so files you only looked at do not pile up in the list of open files.
- A preview becomes a normal open file when you do any of the following:
  - Edit the buffer
  - Double-click the file in the file tree, or press `Enter` / `o`
- A file that is already open does not become a preview; shijimi just switches to it.
- Files opened from anywhere other than the file tree, such as Quick Open, search results, or CHANGES in diff mode, open as normal open files.

### Git status markers

| Character | Meaning                            |
| --------- | ---------------------------------- |
| `M`       | Modified                           |
| `U`       | Untracked                          |
| `A`       | Added (staged)                     |
| `D`       | Deleted                            |
| `R`       | Renamed                            |
| `•`       | Folder that contains changed files |

## Searching in a file

| Method    | Action                                                                                           |
| --------- | ------------------------------------------------------------------------------------------------ |
| `/` / `?` | Search forward / backward. Opens the find box. While you type text (Insert mode), press `Ctrl+F` |
| `n` / `N` | Go to the next / previous match                                                                  |
| `*`       | Search for the word under the cursor                                                             |

The find box is at the top right of the current pane in the GUI, and on the row above the text in the TUI. As you type, every match is highlighted and the cursor goes to the nearest match after it. The current match has a color of its own, and the box shows which match it is and how many there are, such as "3 / 12".

The keys of the box are the same as in the window that searches the project.

| Key                         | Action                                                                        |
| --------------------------- | ----------------------------------------------------------------------------- |
| `↑` `↓` / `Ctrl+K` `Ctrl+J` | Go to the previous / next match. Past the end it goes on from the other end   |
| `Enter`                     | Stay at the current match and close the box. With no match the box stays open |
| `Alt+C`                     | Match case                                                                    |
| `Alt+W`                     | Whole word                                                                    |
| `Alt+R`                     | Regular expression                                                            |
| `Esc` / `Ctrl+C`            | Close the box and go back to where you were before the search                 |

- You can also press the keys shown in the box with the mouse. A press outside the box stays at the current match and closes it.
- The matches stay highlighted after you choose one. `Esc` or a change to the text puts them out, and `n` / `N` highlights them again.
- A box with nothing typed shows what you searched for last. Press `Enter` or `↓` to search for it again with the same conditions.
- In a diff, only the side that the cursor is on is searched. In the GUI the box is over that side too.

## Searching and replacing in the project

Any of the following opens the same floating window.

- `Space /` (Helix mode)
- "Search: Search / replace in the project" in the command palette

The window is laid out as follows.

- Top: the conditions. Four fields (search, replace, include, exclude) and toggles.
- Bottom left: the matching lines (Matched).
- Bottom right: the surroundings of the selected line (View). When the replace field has text, a `-` / `+` diff is also shown.

When you change the conditions, it searches again automatically after a short delay.

The bottom row of the window shows the keys you can use now (the keys that act on the selected line are left out while no line is selected). They come in the order `Enter`, `Tab`, `Esc`, replace, exclude, and when the row is too narrow, the ones that do not fit are left out. The keys of the toggles (`Alt+C` and so on) are shown in the toggles row, before each toggle. Pressing `?` in the window types it as text to search for.

| Key                                         | Action                                                                                       |
| ------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `Tab` / `Shift+Tab`                         | Next / previous field                                                                        |
| `↑` `↓` / `Ctrl+K` `Ctrl+J` / `PgUp` `PgDn` | Select a matching line                                                                       |
| `Enter`                                     | Open the selected line in its file                                                           |
| `Ctrl+X` (`Alt+X`)                          | Exclude / include the selected line from the replacement. Excluded lines are marked with `x` |
| `Alt+C`                                     | Match case                                                                                   |
| `Alt+W`                                     | Match whole words                                                                            |
| `Alt+R`                                     | Regular expression                                                                           |
| `Alt+P`                                     | Preserve case when replacing                                                                 |
| `Alt+1`                                     | Replace only the selected line (the panel stays open and moves to the next match)            |
| `Alt+Enter`                                 | Replace all target lines                                                                     |
| `Esc`                                       | Close                                                                                        |

### What is searched

- Text files under Git control are searched. Untracked files that are not ignored are included.
- Outside Git, everything is searched except build directories.
- Unsaved content of open buffers is also searched.

### Include and exclude

In the "Include" and "Exclude" fields, write comma-separated globs (for example: `*.lock,dist/**`).
The initial values come from the `[search]` setting.

With the commands `:grep` and `:replace` (in `[keys.*]` or `shj exec`), you can also give them as arguments. `-x` can also be written as `--exclude=`, and `-i` as `--include=`.

```text
:grep -x '*.lock,dist/**' -i '*.go' foo
:replace foo => bar
```

- With arguments, the window opens with the values already in the fields.
- `:grep` / `:replace` with no arguments opens it with the previous conditions.

Put settings that should always apply in `[search]`.

```toml
[search]
exclude = ["*.lock", "dist/**"]
include = []
```

### Replacing

Type text in the replace field and press `Alt+Enter` to run.

- Replaced files are opened as buffers. The disk does not change until you save. You can undo with `u` / `Ctrl+Z`.
- When regular expressions are enabled, you can use captures such as `$1` in the replace field. When disabled, `$` is a literal character.
- If there are more than 5000 results, you cannot replace all until you narrow the conditions.

## Reflecting external changes

When another process, such as an AI agent, changes a file, shijimi reloads it automatically.

- Files with unsaved edits are not reloaded. Press `Space b r` to reload them.
- To turn this off, set `watch-files = false` under `[editor]` ([Configuration files](config.md)).

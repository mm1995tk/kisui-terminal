# Editing (Helix mode)

Helix-style modal editing.

## Modes

| Mode | Status bar | How to enter | How to leave |
| --- | --- | --- | --- |
| Normal | `NOR` | At startup. `Esc` | — |
| Insert | `INS` | `i` `a` `I` `A` `o` `O`, `c` | `Esc` |
| Select | `SEL` | `v` | `v` or `Esc` |

As in Helix, you edit by selecting first and then acting.
For example, select a word with `w`, then delete it with `d`.

## Normal mode

### Movement

| Key | Action |
| --- | --- |
| `h` `j` `k` `l` (arrow keys also work) | Move left / down / up / right. A number before it repeats (for example `5j`) |
| `w` `b` `e` (`W` `B` `E`) | Move while selecting a word |
| `Home` / `End` | Start / end of line |
| `PgUp` `Ctrl+B` / `PgDn` `Ctrl+F` | Page up / down |
| `Ctrl+U` / `Ctrl+D` | Move up / down. In terminals that report key release (those supporting the kitty keyboard protocol), it scrolls one line at a time while the key is held. Otherwise it moves half a screen and puts the cursor line in the middle of the screen |
| `Ctrl+Alt+U` / `Ctrl+Alt+D` | Scroll the screen up / down, leaving the cursor on its line. Same timing as above (one line at a time while held, or half a screen per press). When the cursor reaches the top or bottom edge, it stays on the edge and is pushed along |
| `\` | Show line numbers the other way from the setting (`editor.line-number`): absolute ⇄ relative. In terminals that report key release, only while the key is held. Otherwise each press switches between the two |
| `zh` / `zl` (`Alt+PgUp` / `Alt+PgDn`) | Scroll the view half a screen left / right without moving the cursor. It stops at the left edge and where the end of the longest line is visible. The horizontal mouse wheel and `Shift` + wheel do the same |
| `G` | Last line |
| `f` `t` `F` `T` + character | Find a character in the line (`f` `t` forward, `F` `T` backward) |
| `mm` | Go to the matching bracket |
| `mi` / `ma` + object | Select the inside (`mi`) or the outside (`ma`) of a text object. Objects: `w` word, `W` word split by spaces, `p` paragraph, brackets `(` `)` `[` `]` `{` `}` `<` `>` (either side of the pair works), quotes `'` `"` `` ` ``. `maw` includes the space after the word, and `ma(` includes the brackets. Each cursor selects its own. Tree-sitter objects (`f` `t` `a` `c` ...) are not supported |

### Jumps starting with `g`

| Key | Action |
| --- | --- |
| `gg` / `ge` | Start / end of the file |
| `gh` / `gl` | Start / end of the line |
| `gs` | First non-blank character of the line |
| `gt` / `gc` / `gb` | Top / middle / bottom line of the screen |
| `<number>g` | The given line (for example `42g`) |
| `gd` / `gr` | Go to definition / list references |
| `Ctrl+O` / `Ctrl+I` | Go back / forward to where you jumped from (up to 100 entries. `gd` `gg` `ge` `<number>g` `/` `n` `N` and the pickers add to the history) |
| `ga` | Go back and forth between the last file and this one |

### Selection

| Key | Action |
| --- | --- |
| `x` (`X`) | Select a line. Pressing it again extends downward |
| `%` | Select all |
| `;` | Clear the selection |
| `Alt+;` | Flip the selection direction (swap the cursor and the anchor) |
| `v` | Toggle select mode |

### Editing

| Key | Action |
| --- | --- |
| `d` | Delete and yank the selection (or the character under the cursor if none) |
| `Alt+D` | Delete without yanking |
| `c` | Delete and enter insert mode. `Alt+c` (lowercase) does not yank |
| `y` | Yank (copy) |
| `p` / `P` | Paste after / before the cursor |
| `R` | Replace the selection with the yanked content |
| `r` + character | Replace the characters in the selection with the given character |
| `u` / `U` | Undo / redo |
| `>` / `<` | Increase / decrease indentation |
| `J` | Join lines |
| `.` | Repeat the last insert: run again the command that entered insert mode (`i` `a` `I` `A` `o` `O` `c`, ...) and the keys pressed until `Esc`. Changes that do not go through insert mode, such as `d`, are not repeated. A completion you accepted is repeated; snippets are not expanded |
| `~` | Swap upper and lower case |
| `` ` `` / `` Alt+` `` | Convert to lowercase / uppercase |
| `Ctrl+C` | Toggle line comment |

### Search

| Key | Action |
| --- | --- |
| `/` / `?` | Search forward / backward |
| `n` / `N` | Next / previous match |
| `*` | Use the selection (within one line) as the search term |

### Others

| Key | Action |
| --- | --- |
| `K` | Hover (LSP) |
| `]d` / `[d` | Next / previous diagnostic |
| `]m` / `[m` | Next / previous mark of an agent, on into the next file ([Marks](agent.en.md#marks)) |

## Multiple cursors

| Key | Action |
| --- | --- |
| `C` | Copy the cursor to the line below |
| `Alt+C` (uppercase) | Copy the cursor to the line above |
| `s` | Split the selection by a regular expression and place a cursor at each match |
| `,` | Reduce to a single cursor |

Edits such as insertion, deletion and `c` apply to all cursors.
The number of cursors is shown at the right of the status bar.

## Space menu

Press `Space`, then one of the following keys. A key runs its action at once, except a group key, which opens the next list, and you press one of its keys (for example `Space b s` saves). In the menu, a group key has its name dimmed and followed by `›`. The menu shows only the keys that work now (for example, the keys that edit text are hidden while the Markdown preview fills the editor).

| Key | Action |
| --- | --- |
| `Space f` | Open a file (Quick Open) |
| `Space b` | Group: buffers and files (below) |
| `Space /` | Search / replace in the whole project (floating window. [Files and search](files.en.md)) |
| `Space e` | Move to the file tree, on the file being edited |
| `Space t` | Toggle the terminal |
| `Space m` | Toggle the Markdown preview (side by side → full width → closed) |
| `Space a` | Send the current context to the agent |
| `Space y` / `Space p` / `Space P` | Copy to / paste from the system clipboard (after / before) |
| `Space r` | List the yank history (the newest first, up to 50) and paste the selected one. Text deleted with `d` and `c` is in it too. The whole text shows under the list (`PgUp` / `PgDn` scroll a long one). `Enter` pastes after, `Shift+Enter` pastes before, and `Ctrl+Y` copies to the system clipboard. `p` then pastes the same text again. The history is gone when the editor quits |
| `Space l` | Group: LSP (below) |
| `Space k` | Group: marks of agents (below) |
| `Space g` | Group: diff mode (below) |
| `Space v` | Group: review (when the comparison is with the base of a pull request. [Diff mode](review.en.md)) |
| `Space w` | Group: window (below) |
| `Space o` | Group: settings (below) |
| `Space q` | Group: quit (below) |
| `Space ?` | Command palette |

Hover and toggling a line comment are `K` and `Ctrl+C` in the editor.

| Group | Keys |
| --- | --- |
| `Space b` buffers and files | `b` list of open buffers (the one seen last first), `s` save, `S` save all, `a` save as, `n` new file, `d` close, `o` close the others, `D` close all, `r` reload from disk, `y` / `Y` copy the relative / absolute path of the current file |
| `Space l` LSP | `r` rename, `.` code actions (apply diagnostic hints), `s` / `S` symbol list (in the file / whole project), `d` list of diagnostics, `f` format, `p` signature help, `R` restart the language server |
| `Space k` marks | `n` / `p` next / previous mark (the same as `]m` / `[m`), `d` remove the mark of the cursor's line (done), `D` remove all the marks of the file, `l` list of marks ([Marks](agent.en.md#marks)) |
| `Space g` diff mode | `p` open / close diff mode compared with the base of the pull request, `h` open / close diff mode compared with `HEAD`, `x` switch what is compared (PR base ← working tree → PR base ← `HEAD` → `HEAD` ← working tree), `c` move to CHANGES |
| `Space w` window | `v` split the editor in two, `h` `l` `w` move the focus, `q` `o` close the split, `r` resize mode, `b` show / hide the file tree |
| `Space o` settings | `t` switch the theme, `r` reload the config files, `f` ask whether to trust the folder |
| `Space q` quit | `q` quit (refuses while files have unsaved changes), `Q` quit without saving, `w` save all and quit, `r` restart in the newest version (below) |

`Space q r` is only in a pane of kisui-terminal. When you update kisui-terminal, an editor that is open goes on running as the version it was started in. `Space q r` replaces it with the version that is installed now, in the same pane. The open files, the cursor, the selection, the scroll position, the split, the file tree and diff mode come back. It refuses while files have unsaved changes or a review has comments you have not sent. The undo history does not come back, and a Claude Code connected to the editor has to be connected again.

## Insert mode

Type text. `Esc` returns to normal mode.

| Key | Action |
| --- | --- |
| `Ctrl+X` / `Ctrl+Space` | Trigger completion manually |
| `Tab` / `Enter` | Accept the completion |
| `Ctrl+W` / `Alt+Backspace` | Delete the previous word |
| `Ctrl+U` | Delete to the start of the line |

Completion appears automatically after typing `.` and similar characters, or after typing 2 characters.

When you accept a completion with placeholders (a snippet), such as function arguments, the first placeholder is selected. Type to replace it. `Tab` moves to the next placeholder and `Shift+Tab` to the previous one. It ends when you reach the last placeholder (or `$0`) or press `Esc`. Placeholders with the same number change together. It also ends if you move the cursor out of the placeholders.

Other keys that work while typing. In an editor pane of kisui-terminal, hold `Ctrl` for a moment to see the keys that go with it at the bottom right; they go away when you let go.

| Key | Action |
| --- | --- |
| Arrow keys | Move. Add `Shift` to select |
| `Ctrl+B` / `Ctrl+F`, `Ctrl+P` / `Ctrl+N` | Move left / right, up / down. While the completion list is open, `Ctrl+P` / `Ctrl+N` choose a candidate |
| `Ctrl+A` / `Ctrl+E` | Start / end of line (the same as `Home` / `End`: the start is the first character that is not a space, and the first column when pressed again) |
| `Ctrl+←` / `Ctrl+→` (`Alt+←` / `Alt+→`, `Alt+B` / `Alt+F`) | Move by word. Add `Shift` to select |
| `Home` / `End` | Start / end of line. Add `Shift` to select |
| `Ctrl+Home` / `Ctrl+End` | Start / end of the file. Add `Shift` to select |
| `PgUp` / `PgDn` | One screen up / down. Add `Shift` to select |
| `Alt+↑` / `Alt+↓` | Move the line up / down |
| `Alt+PgUp` / `Alt+PgDn` | Scroll the view left / right by half a screen without moving the cursor. It stops at the left edge and where the end of the longest line is visible. The horizontal mouse wheel and `Shift` + wheel do the same |
| `Ctrl+Z` | Undo |
| `Ctrl+Y` / `Ctrl+Shift+Z` | Redo |
| `Alt+Delete` | Delete the next word |
| `Ctrl+C` / `Ctrl+V` | Copy / paste. With no selection, copy takes the whole line |
| `Ctrl+/` | Toggle a line comment |

On macOS, the `Cmd` keys work as in VS Code too. They work in an editor pane of kisui-terminal, and in terminals that pass `Cmd` keys to the program (those with the kitty keyboard protocol).

| Key | Action |
| --- | --- |
| `Cmd+←` / `Cmd+→` | Start / end of line. Add `Shift` to select |
| `Cmd+↑` / `Cmd+↓` | Start / end of the file. Add `Shift` to select |
| `Cmd+Backspace` / `Cmd+Delete` | Delete to the start / end of the line. At the start / end, join with the previous / next line |
| `Cmd+A` / `Cmd+L` | Select all / select the line |
| `Cmd+C` / `Cmd+X` / `Cmd+V` | Copy / cut / paste. With no selection, copy and cut take the whole line |
| `Cmd+Z` / `Cmd+Shift+Z` | Undo / redo |
| `Cmd+Enter` | Add a line below and go to it |
| `Cmd+/` | Toggle a line comment |
| `Cmd+F` | Search in the file |
| `Cmd+S` | Save (in every mode) |

## Remapping keys

You can remap keys with `[keys.normal]` `[keys.insert]` `[keys.select]` in `~/.config/shijimi-editor/config.toml`. The syntax is the same as Helix's `config.toml`.

```toml
[keys.normal]
"C-s" = ":write"           # : commands can be used too
"H" = "goto_line_start"
"A-j" = "move_visual_line_down"
"d" = "delete_selection_noyank"
"q" = "no_op"              # disable the key

[keys.select]
"j" = "extend_line_below"  # remap in select mode only

[keys.insert]
"A-j" = "normal_mode"
```

- Write keys like `C-s` (Ctrl), `A-x` (Alt), `S-tab` (Shift). They can be combined, as in `C-A-x`. Special keys use the same names as Helix (`ret` `space` `tab` `esc` `backspace` `del` `ins` `left` `right` `up` `down` `home` `end` `pageup` `pagedown` `F1` to `F12`). Write `-` as `minus`, `<` as `lt`, `>` as `gt`, and `+` as `plus`.
- A value is a command name from the tables below, or a command starting with `:` (such as `":write"`; see [:Commands](commands.en.md)).
- `[keys.select]` is layered on top of `[keys.normal]`.
- Keys without a name (sequences starting with `g`, `/` `n`, the `Space` menu keys themselves, and so on) keep working as they are. Sequences of consecutive keys such as `[keys.normal.g]` cannot be written yet.
- Keys for operations that work in every mode, such as `Ctrl+S` `Ctrl+Q` ``Ctrl+` ``, cannot be remapped.
- If you write an unknown command name or key name, the status line reports it at startup (and on `Space o r`). That key keeps its default behavior.
- For safety, `[keys.*]` is read only from `~/.config/shijimi-editor/config.toml` (and `config.local.toml`). It is ignored in a project's `.shijimi-editor/config.toml` (so that just opening a repository that binds `:sh` or similar cannot run a program).
- In `[keys.insert]` you can write the same command names or `:` commands. That key no longer types a character.

### Available command names

"Default key" is the key when not remapped.

Movement:

| Command name | Default key |
| --- | --- |
| `move_char_left` / `move_char_right` | `h` `←` / `l` `→` |
| `move_visual_line_down` / `move_visual_line_up` | `j` `↓` / `k` `↑` |
| `move_line_down` / `move_line_up` | Same movement as the two above (so you can write the same names as Helix) |
| `move_next_word_start` / `move_next_long_word_start` | `w` / `W` |
| `move_prev_word_start` / `move_prev_long_word_start` | `b` / `B` |
| `move_next_word_end` / `move_next_long_word_end` | `e` / `E` |
| `goto_line_start` / `goto_line_end` | `Home` / `End` |
| `page_up` / `page_down` | `PgUp` `Ctrl+B` / `PgDn` `Ctrl+F` |
| `jump_backward` / `jump_forward` | `Ctrl+O` / `Tab` `Ctrl+I` |
| `goto_last_line` | `G` |

`move_*` extends the selection only in select mode. `extend_*` always extends the selection (`extend_char_left` `extend_char_right` `extend_visual_line_down` `extend_visual_line_up` `extend_line_down` `extend_line_up` `extend_next_word_start` `extend_next_long_word_start` `extend_prev_word_start` `extend_prev_long_word_start` `extend_next_word_end` `extend_next_long_word_end` `extend_to_line_start` `extend_to_line_end`).

Selection:

| Command name | Default key |
| --- | --- |
| `extend_line_below` | `x` |
| `extend_to_line_bounds` | `X` |
| `select_all` | `%` |
| `collapse_selection` | `;` |
| `flip_selections` | `Alt+;` |
| `select_mode` | `v` (toggle select mode) |
| `normal_mode` | `Esc` |
| `no_op` | None (disables the key) |

Editing:

| Command name | Default key |
| --- | --- |
| `delete_selection` / `delete_selection_noyank` | `d` / `Alt+D` |
| `change_selection` / `change_selection_noyank` | `c` / `Alt+c` |
| `yank` | `y` |
| `paste_after` / `paste_before` | `p` / `P` |
| `replace_with_yanked` | `R` |
| `undo` / `redo` | `u` / `U` |
| `insert_mode` / `append_mode` | `i` / `a` |
| `insert_at_line_start` / `insert_at_line_end` | `I` / `A` |
| `open_below` / `open_above` | `o` / `O` |
| `repeat_last_insert` | `.` |
| `indent` / `unindent` | `>` / `<` |
| `join_selections` | `J` |
| `switch_case` | `~` |
| `switch_to_lowercase` / `switch_to_uppercase` | `` ` `` / `` Alt+` `` |
| `toggle_comments` | `Ctrl+C` |

Space menu operations and hover:

| Command name | Default key | Note |
| --- | --- | --- |
| `hover` | `K` | Show hover information |
| `file_picker` | `Space f` | Quick Open (in Helix, the file list) |
| `buffer_picker` | `Space b b` | |
| `global_search` | `Space /` | Search and replace in the project |
| `command_palette` | `Space ?` | |
| `yank_to_clipboard` | `Space y` | Copy to the system clipboard |
| `paste_clipboard_after` / `paste_clipboard_before` | `Space p` / `Space P` | |
| `yank_picker` | `Space r` | The yank history |
| `rename_symbol` | `Space l r` | |
| `code_action` | `Space l .` | |
| `symbol_picker` / `workspace_symbol_picker` | `Space l s` / `Space l S` | |
| `diagnostics_picker` | `Space l d` | |
| `goto_next_mark` / `goto_prev_mark` | `Space k n` / `Space k p` | Next / previous mark (also `]m` / `[m`) |
| `remove_mark` / `remove_file_marks` | `Space k d` / `Space k D` | Remove the mark of the cursor's line / all the marks of the file |
| `mark_picker` | `Space k l` | List of marks |
| `jump_view_left` / `jump_view_right` | `Space w h` / `Space w l` | Move the focus to the left / right editor |
| `rotate_view` | `Space w w` | Move the focus to the other editor |
| `wclose` | `Space w q` | Close the split |
| `resize_window` | `Space w r` | Resize mode |
| `toggle_sidebar` | `Space w b` | Show or hide the file tree |
| `save_as` | `Space b a` | Ask for a path and save the file there |
| `new_file` | `Space b n` | Ask for a name and create a file (`:new` takes the name as an argument) |
| `send_to_agent` | `Space a` | Send the current context to the agent |
| `focus_file_tree` | `Space e` | Move to the file tree |
| `toggle_diff_pr` | `Space g p` | Open diff mode against the PR base, or reload it if it is already open (`Space g q` closes it) |
| `focus_changes` | `Space g c` | Move to CHANGES |
| `review_comment` / `review_file_comment` / `review_thread` | `Space v c` / `Space v C` / `Space v t` | Comment on lines / on the file / open the thread |
| `review_toggle_viewed` | `Space v v` | |
| `review_approve` / `review_request_changes` / `review_comment_only` | `Space v A` / `Space v R` / `Space v S` | Submit the review |
| `copy_pr_url` / `open_pr_url` | `Space v y` / `Space v o` | |

These work while a text tab has focus, and only when the same operation in the Space menu works there: they do nothing in the states where the menu does not show that operation (for example `rename_symbol` while the Markdown preview fills the editor area). The names of operations that already have a `:` command are not here, because `:` commands can be bound already (`"A-s" = ":write"`, `"A-t" = ":tree"`, `"A-b" = ":bc"`). The keys of the Space menu themselves cannot be changed.

A number before the key (a repeat count) and application to multiple cursors work the same way for remapped keys.

# Preview

## Markdown

In a `.md` file, run one of the following to open a preview to the right of the buffer.

- `Space m` (Helix mode)
- `:preview`
- The command palette

Headings, lists, code and tables are formatted.
Metadata enclosed by `---` at the top of the file (front matter) is shown as a YAML code block.
Long lines in code blocks wrap at the width of the preview.
HTML is handled a little, close to how GitHub shows it; it is not drawn as HTML.

- Comments (`<!-- … -->`) are not shown, including ones over several lines.
- `<br>` breaks the line (in a table cell or a heading it is a space).
- Other tags (`<div>`, `<kbd>`, `<b>` and so on) are not shown; the text between them is. A line of tags alone is like an empty line.
- A `<details>` starts closed: only one row, `▸` and the text of its `<summary>`, is shown. Click that row to open it (`▾`), and click again to close it. Dragging over the row copies its text without opening or closing it. A `<details open>` starts open. The preview remembers what you opened until you close it.
- Code blocks and inline code are shown as written.

The preview follows your edits and scrolls to match the cursor position.
Run it again to show only the preview at full width. A third time closes it.
At full width, scroll with `j` / `k` or the mouse wheel.

The scroll bar at the right edge shows the visible part of the document in both preview layouts. Click the bar to scroll there without moving the editor cursor.

Both preview layouts leave two empty rows below the text, including at the end of the document. On very short screens, this margin shrinks to keep at least one text row visible. The scroll bar covers only the text area.

### Copying text

Drag with the left mouse button over the preview to select its text. When you release the button, the selected text goes to the clipboard and the status bar says "Copied N characters from the preview".

The text is what a browser copies from Markdown rendered on GitHub.

- List bullets, quote bars, the borders of tables and code blocks, and rules are left out.
- The cells of a table are separated by tabs.
- Lines wrapped at the width of the preview join up again. The lines of a code block are copied as they are, spaces included.
- Moving the pointer above or below the preview while dragging scrolls it.
- A click without a drag copies nothing. Pressing a key clears the selection.
- To copy the Markdown source, close the preview and copy from the editor.

## mermaid

mermaid code blocks are shown as diagrams.

- They are converted to PNG with [mermaid-cli](https://github.com/mermaid-js/mermaid-cli) (`mmdc`).
- If `mmdc` is not on the PATH, or rendering fails, the source and the error are shown instead of the diagram.
- Rendered results are stored in `~/.cache/shijimi/mermaid`.

You can replace the command with `mermaid-command` in `[editor]`. `{in}` is the input file and `{out}` is the output PNG. Setting it to empty disables it. It is read only from your own `~/.config/shijimi-editor/`, not from a project's `.shijimi-editor/`.

```toml
[editor]
mermaid-command = "mmdc -q -i {in} -o {out} -b transparent -s 2"
```

## Images

Opening an image file in one of the following formats shows it as an image.

PNG / JPEG / GIF / BMP / WebP / TIFF

In the Markdown preview, an image `![alt](path)` written alone on a line is shown as an image.

- The path is relative to the directory of the Markdown file. Absolute paths also work.
- Images in the middle of a sentence, and images that are not files (such as `https://`), are shown as the text "🖼 alt".
- If the image cannot be loaded, the error is shown instead of the image.

Images and mermaid diagrams are drawn with the Kitty graphics protocol. You need a terminal that supports it, such as Kitty, Ghostty or WezTerm.

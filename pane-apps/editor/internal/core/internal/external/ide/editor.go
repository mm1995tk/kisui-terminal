package ide

import (
	"net/url"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// The part of the Claude Code connection that is the editor's content: the
// tools offered, the answers to them and the selection reported. The changes
// waiting for the user's decision are proposal's
// (internal/core/internal/feature/proposal). The server (Server, ide.go) does not depend on it: cmd
// makes one server for the whole program and hands it to the front end, which
// delivers its calls to core as IDECall Events. See docs/editor/design/core-and-ui.md.

func obj(props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

// Tools lists the tools offered to Claude Code.
func Tools() []Tool {
	return []Tool{
		{Name: "getCurrentSelection", Description: "Get the text selection (or cursor position) in the active editor.", InputSchema: obj(map[string]any{})},
		{Name: "getLatestSelection", Description: "Get the most recent text selection, even if the editor is not focused.", InputSchema: obj(map[string]any{})},
		{Name: "getOpenEditors", Description: "List the files open in the editor.", InputSchema: obj(map[string]any{})},
		{Name: "getWorkspaceFolders", Description: "Get the workspace folders.", InputSchema: obj(map[string]any{})},
		{Name: "getDiagnostics", Description: "Get language diagnostics (LSP) for a file, or for all open files.", InputSchema: obj(map[string]any{
			"uri": str("file:// URI of the file; omit for all files with diagnostics"),
		})},
		{Name: "openFile", Description: "Open a file in the editor, optionally selecting text.", InputSchema: obj(map[string]any{
			"filePath":  str("Path of the file to open"),
			"startText": str("Select from the first line containing this text"),
			"endText":   str("Select up to the end of the first following occurrence of this text"),
		}, "filePath")},
		{Name: "openDiff", Description: "Show a proposed change as a diff and wait for the user to accept or reject it. Accepting writes the file.", InputSchema: obj(map[string]any{
			"old_file_path":     str("Path of the original file"),
			"new_file_path":     str("Path the new contents are written to"),
			"new_file_contents": str("Proposed contents of the file"),
			"tab_name":          str("Name of the diff"),
		}, "old_file_path", "new_file_path", "new_file_contents", "tab_name")},
		{Name: "closeAllDiffTabs", Description: "Reject and close all pending diffs.", InputSchema: obj(map[string]any{})},
		{Name: "close_tab", Description: "Reject and close a pending diff by name.", InputSchema: obj(map[string]any{
			"tab_name": str("Name given to openDiff"),
		}, "tab_name")},
		{Name: "checkDocumentDirty", Description: "Check whether a file has unsaved changes.", InputSchema: obj(map[string]any{
			"filePath": str("Path of the file"),
		}, "filePath")},
		{Name: "saveDocument", Description: "Save a file that has unsaved changes.", InputSchema: obj(map[string]any{
			"filePath": str("Path of the file"),
		}, "filePath")},
	}
}

// Reply is the result of an IDE tool call.
type Reply struct {
	Content []Content
	Err     error
}

// Saved answers openDiff when the change is accepted. Claude Code writes the
// file itself after it.
func Saved(newText string) Reply {
	return Reply{Content: []Content{Text("FILE_SAVED"), Text(newText)}, Err: nil}
}

// Rejected answers openDiff for the diff called name when the change is not
// accepted, or the diff was closed.
func Rejected(name string) Reply {
	return Reply{Content: []Content{Text("DIFF_REJECTED"), Text(name)}, Err: nil}
}

// Pos is a position in a file, as the IDE protocol numbers it. Pos,
// Range and Selection together are the editor state reported by
// getCurrentSelection and the selection_changed notification.
type Pos struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Range is a span of text; IsEmpty when it is only a cursor.
type Range struct {
	Start   Pos  `json:"start"`
	End     Pos  `json:"end"`
	IsEmpty bool `json:"isEmpty"`
}

// Selection is the selection of a file.
type Selection struct {
	Text      string `json:"text"`
	FilePath  string `json:"filePath"`
	FileURL   string `json:"fileUrl"`
	Selection Range  `json:"selection"`
}

// FileURL is the file:// URI of an absolute path.
func FileURL(p string) string {
	url2 := url.URL{Scheme: "file", Path: p}
	return url2.String()
}

// SelectionOf describes the selection of b (or its cursor, when nothing is
// selected); ok is false when b has no file name.
func SelectionOf(b *buffer.Buffer) (Selection, bool) {
	if b == nil || b.Path == "" {
		return Selection{
			Text:      "",
			FilePath:  "",
			FileURL:   "",
			Selection: Range{Start: Pos{Line: 0, Character: 0}, End: Pos{Line: 0, Character: 0}, IsEmpty: false},
		}, false
	}
	s, e, ok := b.Selection()
	if !ok {
		s, e = b.Cur, b.Cur
	}
	text := ""
	if ok {
		text = b.SelectedText()
	}
	return Selection{
		FilePath: b.Path,
		FileURL:  FileURL(b.Path),
		Selection: Range{
			Start:   Pos{Line: s.Row, Character: s.Col},
			End:     Pos{Line: e.Row, Character: e.Col},
			IsEmpty: !ok,
		},
		Text: text,
	}, true
}

// SelectionTracker remembers the latest selection seen (getLatestSelection
// answers with it when no editor is active) and the one last pushed to the
// client, so that an unchanged selection is not pushed twice.
type SelectionTracker struct{ last, sent *Selection }

// Last is the latest selection seen, or nil.
func (t *SelectionTracker) Last() *Selection { return t.last }

// Observe records sel as the latest selection and reports whether it differs
// from the one last pushed, in which case it counts as pushed.
func (t *SelectionTracker) Observe(sel Selection) (push bool) {
	t.last = &sel
	if t.sent != nil && t.sent.FilePath == sel.FilePath && t.sent.Selection == sel.Selection {
		return false
	}
	cp := sel
	t.sent = &cp
	return true
}

// MentionRange is the lines an at_mentioned notification names for sel: a
// selection that ends at the start of a line does not include that line.
func (s Selection) MentionRange() (start, end int) {
	end = s.Selection.End.Line
	if !s.Selection.IsEmpty && s.Selection.End.Character == 0 && end > s.Selection.Start.Line {
		end--
	}
	return s.Selection.Start.Line, end
}

// SelectText selects from the first line containing start up to the end of
// the first following occurrence of end (or just the start match).
func SelectText(b *buffer.Buffer, start, end string) {
	find := func(from buffer.Pos, s string) (buffer.Pos, bool) {
		for r := from.Row; r < len(b.Lines); r++ {
			line := b.Lines[r]
			off := 0
			if r == from.Row {
				off = min(from.Col, len(line))
			}
			if i := strings.Index(string(line[off:]), s); i >= 0 {
				return buffer.Pos{Row: r, Col: off + len([]rune(string(line[off:])[:i]))}, true
			}
		}
		return buffer.Pos{Row: 0, Col: 0}, false
	}
	s, found := find(buffer.Pos{Row: 0, Col: 0}, start)
	if !found {
		return
	}
	e := buffer.Pos{Row: s.Row, Col: s.Col + len([]rune(start))}
	if end != "" {
		if p, found := find(s, end); found {
			e = buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(end))}
		}
	}
	b.SelectRange(s, e)
}

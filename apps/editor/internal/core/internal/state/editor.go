package state

import (
	"fmt"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// GutterWidthFor is the width of the line numbers column for a file of total
// lines: a mark cell (diagnostic or diff sign), the number, and one space.
func GutterWidthFor(total int) int { return len(fmt.Sprint(total)) + 2 }

// GutterWidth is the width of the line number gutter for b.
func GutterWidth(b *buffer.Buffer) int { return GutterWidthFor(len(b.Lines)) }

// EditorOpts is what App decides about one text pane: its contents (PaneOpts,
// for BuildTextPane) and how it is drawn (the rest, for drawPane).
type EditorOpts struct {
	PaneOpts
	Focused  bool
	Cursor   style.Style // the color of the cursors, which is the mode's
	Relative bool
}

// DiagColor is the color of a diagnostic of severity sev.
func DiagColor(sev int) string {
	return theme.Color(lspdata.DiagStyle(lspdata.SeverityOf(sev)))
}

// EditorOpts are the options a text pane of t is drawn with; focused says
// whether its pane has the focus.
func (a *State) EditorOpts(t *desk.Tab, focused bool) EditorOpts {
	var point *[2]int
	if s, e, ok := a.pointLit(t); ok {
		point = &[2]int{s, e}
	}
	cursor := style.StyleCursor
	switch a.editKeys.Mode() {
	case editkeys.Insert:
		cursor = style.StyleModeInsert
	case editkeys.Select:
		cursor = style.StyleModeSelect
	case editkeys.Normal:
		// the theme's cursor color
	}
	var extras []extraCursor
	for _, r := range t.Buf.Extra() {
		var anchor *buffer.Pos
		if r.HasAnchor {
			anchor = &r.Anchor
		}
		c := a.editKeys.CursorCell(t.Buf, anchor, r.Cur)
		sel := [2]buffer.Pos{c, c}
		if r.HasAnchor && r.Anchor != r.Cur {
			sel = [2]buffer.Pos{r.Start(), r.End()}
		}
		extras = append(extras, extraCursor{cursor: c, sel: sel})
	}
	return EditorOpts{
		Focused: focused && !a.find.Open() && !a.cmd.IsOpen(),
		Cursor:  cursor,
		// Helix draws the cursor on the last selected character
		cursorAt:     a.editKeys.CursorCell(t.Buf, t.Buf.Anchor, t.Buf.Cur),
		Relative:     a.relativeLineNumbers(),
		IndentGuides: a.cfg.Editor.IndentGuides,
		title:        a.TitleOf(t),
		diags:        a.out.lsp.Diagnostics(t.Buf.Path),
		extras:       extras,
		point:        point,
		marks:        a.marksOn(t),
		bubble:       a.bubbleRoom(t),
	}
}

// editBuf edits, with f, the text that the cursor is in.
func (a *State) editBuf(f func(b *buffer.Buffer)) {
	if t := a.desk.Editable(); t != nil {
		f(t.Buf)
		a.desk.Follow()
	}
}

// typedInto is the buffer that a key types text into, or nil: the keys are not
// the editor's, or it is not in insert mode.
func (a *State) typedInto() *buffer.Buffer {
	if t := a.CurText(); t != nil && a.regions.Focus() == regions.FocusEditor && a.editKeys.Mode() == editkeys.Insert {
		return t.Buf
	}
	return nil
}

func (a *State) toggleComment(t *desk.Tab) {
	if t.IsText() {
		t.Buf.ToggleComment(syntax.CommentPrefix(a.syntaxName(t)))
		a.desk.Follow()
	}
}

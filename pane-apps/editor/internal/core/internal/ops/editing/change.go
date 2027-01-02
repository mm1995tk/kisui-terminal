package editing

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Change is the changes to a text that are made as a whole and not by the keys of the modal
// editing. The view follows the cursor after each.
type Change struct {
	desk  *desk.State
	field *field.State // the field that the text is of; nil = not a field
}

// NewChange is the changes to the texts of desk.
func NewChange(desk *desk.State, field *field.State) Change { return Change{desk: desk, field: field} }

// Edit changes, with f, the text that the cursor is in.
func (x Change) Edit(f func(b *buffer.Buffer)) {
	if t := x.desk.Editable(); t != nil {
		f(t.Buf)
		x.desk.Follow()
	}
}

// ToggleComment comments the lines of t out, or back in.
func (x Change) ToggleComment(t *desk.Tab) {
	if t.IsText() {
		t.Buf.ToggleComment(syntax.CommentPrefix(x.field.SyntaxName(t.Buf.Path)))
		x.desk.Follow()
	}
}

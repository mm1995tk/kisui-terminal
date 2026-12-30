package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// DiagColor is the color of a diagnostic of severity sev.
func DiagColor(sev int) string {
	return theme.Color(lspdata.DiagStyle(lspdata.SeverityOf(sev)))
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
	if t := a.desk.CurText(); t != nil && a.regions.Focus() == regions.FocusEditor && a.editKeys.Mode() == editkeys.Insert {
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

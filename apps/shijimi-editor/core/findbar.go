package core

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/widget"
)

// FindBar is the find bar (Ctrl+F in insert mode): whether it is open, what is
// typed, and where the cursor was when it opened.
type FindBar struct {
	Open   bool
	Input  widget.InputField
	origin buffer.Pos
}

// OpenFind opens the find bar on the text of t.
func (a *Core) OpenFind(t *Tab) []Effect {
	if !t.IsText() {
		return nil
	}
	a.Find.Open = true
	a.Focus = FocusEditor
	a.Find.origin = t.Buf.Cur
	if sel := t.Buf.SelectedText(); sel != "" && !strings.Contains(sel, "\n") {
		a.Find.Input.SetValue(sel)
	}
	a.Find.Input.CursorEnd()
	a.Find.Input.Focus()
	return nil
}

func (fb *FindBar) close() {
	fb.Open = false
	fb.Input.Blur()
}

func (a *Core) handleFindKey(t *Tab, msg keys.Key) []Effect {
	switch msg.String() {
	case "esc":
		a.Find.close()
		return nil
	case "enter", "down", "f3":
		a.findNext(t, t.Buf.Cur, false)
		return nil
	case "up", "shift+tab", "shift+f3":
		s, _, ok := t.Buf.Selection()
		if !ok {
			s = t.Buf.Cur
		}
		a.findNext(t, s, true)
		return nil
	case "ctrl+f":
		return nil
	}
	return a.findInputUpdate(t, msg)
}

// findInputUpdate passes a key or a paste to the find bar, which searches t.
func (a *Core) findInputUpdate(t *Tab, msg keys.Event) []Effect {
	before := a.Find.Input.Value()
	a.Find.Input.Update(a.pasted(msg))
	if a.Find.Input.Value() != before {
		a.findNext(t, a.Find.origin, false)
	}
	return nil
}

func (a *Core) findNext(t *Tab, from buffer.Pos, backward bool) {
	q := a.Find.Input.Value()
	if q == "" {
		return
	}
	p, ok := t.Buf.Find(q, from, backward)
	if !ok {
		a.Status.Msg, a.Status.Err = msg.T("app.notfound").Add(q), true
		return
	}
	a.Status.Msg = msg.Msg{Key: "", Args: nil}
	t.Buf.SelectRange(p, buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(q))})
	a.Follow = true
}

// FindLabel is the label of the find bar.
func FindLabel() msg.Msg { return msg.T("app.findlabel") }

// State is the find bar when it is open.
func (fb *FindBar) State() *InputLine {
	if !fb.Open {
		return nil
	}
	cmdline := InputLine{
		Prefix: FindLabel(), Text: fb.Input.Value(), Cursor: fb.Input.Position(),
		Hint: msg.T("app.findhint"),
	}
	return &cmdline
}

// Fit sizes the input of the find bar, which has w cells, while it is open.
func (fb *FindBar) Fit(w int) {
	if fb.Open {
		fb.Input.SetWidth(max(1, w-1))
	}
}

// FindCaretCols is how far into the find bar (its label, then the query) the
// cursor is, in cells.
func (a *Core) FindCaretCols() int {
	return ansi.StringWidth(a.text(FindLabel())) + a.Find.Input.Caret()
}

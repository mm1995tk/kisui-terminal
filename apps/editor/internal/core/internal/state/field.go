package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// The editor as an input field of another App (docs/design/gui-screen.md,
// 「欄」): it edits one text that is no file. The App (the host) keeps the text, runs
// it, and knows what can be typed at the cursor; the editor has the keys and the
// screen. Offsets are as the host counts (internal/core/internal/feature/field).

// FieldHost is what a field asks of the App it is in.
type FieldHost interface {
	// FieldComplete asks what can be typed at the offset at of text. The answer
	// goes to OfferField with the same n. explicit is set when the person asked.
	FieldComplete(n int, text string, at int, explicit bool)
	// FieldEscaped says that Esc was pressed with nothing left in the field that
	// it would close or leave.
	FieldEscaped()
}

// FieldItem is a candidate of the host: what is shown, and what is typed when it
// is accepted.
type FieldItem struct{ Label, Detail, Insert string }

// NewField creates the core as a field. name is a file name, such as "query.sql",
// whose ending decides the syntax; no file of that name is read or written.
func NewField(p Port, h FieldHost, name string, b Build) (*State, error) {
	b.Config.NoProject = true
	a, err := build(NewShared(b), p, string(filepath.Separator), true)
	if err != nil {
		return nil, err
	}
	f := field.New(name)
	a.embedded = &f
	a.out.app = h
	a.StartField("")
	a.finishStart()
	return a, nil
}

// isField reports whether this is a field.
func (a *State) isField() bool { return a.embedded != nil }

// StartField begins again with text, with nothing to undo: in insert mode when it
// is empty, to be typed at once, and in normal mode otherwise.
func (a *State) StartField(text string) {
	b := buffer.New()
	if text != "" {
		b.InsertBlock(field.LFOnly(text))
		b.ForgetUndo()
		b.SetCursor(0, 0, false)
	}
	a.lang.Popups().CloseCompletion()
	a.embedded.Restart()
	a.files().Did(a.desk.Restart(b, a.embedded.Name()))
	if text == "" {
		a.editKeys.StartInsert()
	}
}

// SetField replaces the text, as one step that can be undone.
func (a *State) SetField(text string) {
	b := a.desk.CurText().Buf
	text = field.LFOnly(text)
	if text == b.Text() {
		return
	}
	a.lang.Popups().CloseCompletion()
	last := len(b.Lines) - 1
	b.ClearExtra()
	b.ApplyEdits([]buffer.Edit{{Start: buffer.Pos{Row: 0, Col: 0}, End: buffer.Pos{Row: last, Col: len(b.Lines[last])}, Text: text}})
	b.MoveCursor(buffer.DocEnd, false)
	a.desk.Follow()
}

// FieldText is the text and its version, which another text does not have.
func (a *State) FieldText() (text string, tab *desk.Tab, version int) {
	t := a.desk.CurText()
	return t.Buf.Text(), t, t.Buf.Version
}

// FieldPicked is the part of the text the person picked, or the place of the
// cursor twice when they picked none. What a motion such as "w" leaves selected
// is not picked.
func (a *State) FieldPicked() (from, to int) {
	b := a.desk.CurText().Buf
	if s, e, ok := a.editKeys.Picked(b); ok {
		return field.OffsetOf(b, s), field.OffsetOf(b, e)
	}
	at := field.OffsetOf(b, a.editKeys.CursorCell(b, b.Anchor, b.Cur))
	return at, at
}

// askField asks the host what can be typed at the cursor.
func (a *State) askField(explicit bool) {
	q := a.embedded.Ask(a.desk.CurText().Buf)
	a.out.app.FieldComplete(q.N, q.Text, q.At, explicit)
}

// OfferField shows the answer to the completion n: items, in their order, for the
// text from the offset from up to the cursor. An answer that the text or the
// cursor has moved on from is dropped.
func (a *State) OfferField(n, from int, items []FieldItem) []Effect {
	b := a.desk.CurText().Buf
	if !a.embedded.Current(n, b) || a.editKeys.Mode() != editkeys.Insert || a.pal.Open() || a.FindBox().takesKeys() {
		return nil
	}
	all := make([]lspdata.CompletionItem, len(items))
	for i, it := range items {
		all[i].Label, all[i].Detail, all[i].InsertText = it.Label, it.Detail, it.Insert
	}
	a.lang.Popups().Offer(b, field.PosAt(b, from), all)
	if a.embedded.Answered(n) {
		return a.language().popupsDid(a.lang.Popups().AcceptCompletion())
	}
	return nil
}

// fieldKey is what the field does with a key before the editor has it. handled
// means that the key is done with.
func (a *State) fieldKey(k keys.Key) (handled bool) {
	outs, handled := a.embedded.Key(k.String(), a.lang.Completing(&a.desk))
	for _, o := range outs {
		switch o.(type) {
		case field.CloseList:
			a.lang.Popups().CloseCompletion()
		case field.Escaped:
			if a.fieldIdle() {
				a.out.app.FieldEscaped()
			}
		}
	}
	return handled
}

// fieldIdle reports whether Esc has nothing to close or to leave.
func (a *State) fieldIdle() bool {
	b := a.desk.CurText().Buf
	return a.editKeys.Mode() == editkeys.Normal && !a.editKeys.Begun() && !b.HasExtra() && !a.lang.Popups().Hover().Open() &&
		!a.pal.Open() && !a.cmd.IsOpen() && !a.FindBox().takesKeys() && a.ask.Current() == nil
}

// fieldTyped follows what the key or the paste in did to the text, whose version
// was ver: it asks for the completion again (field.AsksAfter).
func (a *State) fieldTyped(in any, ver int) {
	b := a.desk.CurText().Buf
	if a.editKeys.Mode() != editkeys.Insert || b.Version == ver || b.HasExtra() {
		return
	}
	if k, ok := in.(keys.Key); ok && field.AsksAfter(k, a.lang.Popups().CompletionOpen()) {
		a.askField(false)
	}
}

// syntaxName is the file name that decides the syntax of t.
func (a *State) syntaxName(t *desk.Tab) string {
	if a.embedded != nil {
		return a.embedded.Name()
	}
	return t.Buf.Path
}

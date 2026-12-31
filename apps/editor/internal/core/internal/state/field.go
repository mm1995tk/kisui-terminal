package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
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
	// goes to Field.Offer with the same n. explicit is set when the person asked.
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
	a.Field().Start("")
	a.finishStart()
	return a, nil
}

// Field is the editor as a field: its text, and the App that completes it.
type Field struct {
	Asked    *field.State // which completion it asked the App for
	Host     FieldHost
	Language Language // the text, and the list of the candidates
	Find     FindBox
	Cmd      *cmdline.State
	Ask      *ask.State[func() []Effect]
}

// Field is the editor as a field. Only a State that NewField made is one.
func (a *State) Field() Field {
	return Field{Asked: a.embedded, Host: a.out.app, Language: a.language(), Find: a.FindBox(), Cmd: &a.cmd, Ask: &a.ask}
}

// buf is the text of the field.
func (x Field) buf() *buffer.Buffer { return x.Language.Desk.CurText().Buf }

// Start begins again with text, with nothing to undo: in insert mode when it
// is empty, to be typed at once, and in normal mode otherwise.
func (x Field) Start(text string) {
	b := buffer.New()
	if text != "" {
		b.InsertBlock(field.LFOnly(text))
		b.ForgetUndo()
		b.SetCursor(0, 0, false)
	}
	x.Language.Servers.Popups().CloseCompletion()
	x.Asked.Restart()
	x.Language.Files.Did(x.Language.Desk.Restart(b, x.Asked.Name()))
	if text == "" {
		x.Language.Keys.StartInsert()
	}
}

// Set replaces the text, as one step that can be undone.
func (x Field) Set(text string) {
	b := x.buf()
	text = field.LFOnly(text)
	if text == b.Text() {
		return
	}
	x.Language.Servers.Popups().CloseCompletion()
	last := len(b.Lines) - 1
	b.ClearExtra()
	b.ApplyEdits([]buffer.Edit{{Start: buffer.Pos{Row: 0, Col: 0}, End: buffer.Pos{Row: last, Col: len(b.Lines[last])}, Text: text}})
	b.MoveCursor(buffer.DocEnd, false)
	x.Language.Desk.Follow()
}

// Text is the text and its version, which another text does not have.
func (x Field) Text() (text string, tab *desk.Tab, version int) {
	t := x.Language.Desk.CurText()
	return t.Buf.Text(), t, t.Buf.Version
}

// Picked is the part of the text the person picked, or the place of the
// cursor twice when they picked none. What a motion such as "w" leaves selected
// is not picked.
func (x Field) Picked() (from, to int) {
	b := x.buf()
	if s, e, ok := x.Language.Keys.Picked(b); ok {
		return field.OffsetOf(b, s), field.OffsetOf(b, e)
	}
	at := field.OffsetOf(b, x.Language.Keys.CursorCell(b, b.Anchor, b.Cur))
	return at, at
}

// ask asks the host what can be typed at the cursor.
func (x Field) ask(explicit bool) {
	q := x.Asked.Ask(x.buf())
	x.Host.FieldComplete(q.N, q.Text, q.At, explicit)
}

// Offer shows the answer to the completion n: items, in their order, for the
// text from the offset from up to the cursor. An answer that the text or the
// cursor has moved on from is dropped.
func (x Field) Offer(n, from int, items []FieldItem) []Effect {
	b := x.buf()
	if !x.Asked.Current(n, b) || x.Language.Keys.Mode() != editkeys.Insert || x.Language.Palette.Open() || x.Find.takesKeys() {
		return nil
	}
	all := make([]lspdata.CompletionItem, len(items))
	for i, it := range items {
		all[i].Label, all[i].Detail, all[i].InsertText = it.Label, it.Detail, it.Insert
	}
	x.Language.Servers.Popups().Offer(b, field.PosAt(b, from), all)
	if x.Asked.Answered(n) {
		return x.Language.popupsDid(x.Language.Servers.Popups().AcceptCompletion())
	}
	return nil
}

// key is what the field does with a key before the editor has it. handled
// means that the key is done with.
func (x Field) key(k keys.Key) (handled bool) {
	outs, handled := x.Asked.Key(k.String(), x.Language.Servers.Completing(x.Language.Desk))
	for _, o := range outs {
		switch o.(type) {
		case field.CloseList:
			x.Language.Servers.Popups().CloseCompletion()
		case field.Escaped:
			if x.idle() {
				x.Host.FieldEscaped()
			}
		}
	}
	return handled
}

// idle reports whether Esc has nothing to close or to leave.
func (x Field) idle() bool {
	b := x.buf()
	return x.Language.Keys.Mode() == editkeys.Normal && !x.Language.Keys.Begun() && !b.HasExtra() && !x.Language.Servers.Popups().Hover().Open() &&
		!x.Language.Palette.Open() && !x.Cmd.IsOpen() && !x.Find.takesKeys() && x.Ask.Current() == nil
}

// typed follows what the key or the paste in did to the text, whose version
// was ver: it asks for the completion again (field.AsksAfter).
func (x Field) typed(in any, ver int) {
	b := x.buf()
	if x.Language.Keys.Mode() != editkeys.Insert || b.Version == ver || b.HasExtra() {
		return
	}
	if k, ok := in.(keys.Key); ok && field.AsksAfter(k, x.Language.Servers.Popups().CompletionOpen()) {
		x.ask(false)
	}
}

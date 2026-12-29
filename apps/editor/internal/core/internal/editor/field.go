package editor

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
)

// field.go is the editor as an input field of another App (docs/design/gui-screen.md,
// 「欄」): it edits one text that is no file. The App (the host) keeps the text, runs
// it, and knows what can be typed at the cursor; the editor has the keys and the
// screen. Offsets are UTF-16 units from the start of the text, as the host counts.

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

// fieldState is what a field has besides a core of one file.
type fieldState struct {
	host FieldHost
	name string // a file name, whose ending decides the syntax
	// asked is the last completion asked for, at the text version ver with the
	// cursor at cur.
	asked int
	ver   int
	cur   buffer.Pos
	// answered is the last completion that was answered: the open list is that of the
	// text only when it is asked.
	answered int
	// accept is set when Tab was pressed on a list still to be brought up to date: the
	// answer is accepted.
	accept bool
}

// NewField creates the core as a field. name is a file name, such as "query.sql",
// whose ending decides the syntax; no file of that name is read or written.
func NewField(p Port, h FieldHost, name string, b Build) (*State, error) {
	b.Config.NoProject = true
	a, err := build(NewShared(b), p, string(filepath.Separator), true)
	if err != nil {
		return nil, err
	}
	f := fieldState{host: h, name: name, asked: 0, ver: -1, cur: buffer.Pos{Row: 0, Col: 0}, answered: 0, accept: false}
	a.embedded = &f
	a.StartField("")
	a.finishStart()
	return a, nil
}

// IsField reports whether this is a field.
func (a *State) IsField() bool { return a.embedded != nil }

// StartField begins again with text, with nothing to undo: in insert mode when it
// is empty, to be typed at once, and in normal mode otherwise.
func (a *State) StartField(text string) {
	b := buffer.New()
	if text != "" {
		b.InsertBlock(lfOnly(text))
		b.ForgetUndo()
		b.SetCursor(0, 0, false)
	}
	t := NewTab(b)
	t.Hl = syntax.NewHighlighter(a.embedded.name)
	a.CloseCompletion()
	a.embedded.asked++ // an answer still to come is for the text before
	a.embedded.accept = false
	if old := a.Cur(); old != nil {
		a.release(old)
		a.Tabs.Close(old)
	}
	a.addTab(t)
	if text == "" {
		a.EditKeys.Mode = editkeys.Insert
	}
}

// SetField replaces the text, as one step that can be undone.
func (a *State) SetField(text string) {
	b := a.CurText().Buf
	text = lfOnly(text)
	if text == b.Text() {
		return
	}
	a.CloseCompletion()
	last := len(b.Lines) - 1
	b.ClearExtra()
	b.ApplyEdits([]buffer.Edit{{Start: buffer.Pos{Row: 0, Col: 0}, End: buffer.Pos{Row: last, Col: len(b.Lines[last])}, Text: text}})
	b.MoveCursor(buffer.DocEnd, false)
	a.Follow = true
}

// lfOnly is text with the line ends the editor has.
func lfOnly(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

// FieldText is the text and its version, which another text does not have.
func (a *State) FieldText() (text string, tab *Tab, version int) {
	t := a.CurText()
	return t.Buf.Text(), t, t.Buf.Version
}

// FieldPicked is the part of the text the person picked, or the place of the
// cursor twice when they picked none. What a motion such as "w" leaves selected
// is not picked.
func (a *State) FieldPicked() (from, to int) {
	b := a.CurText().Buf
	if s, e, ok := a.EditKeys.Picked(b); ok {
		return offsetOf(b, s), offsetOf(b, e)
	}
	at := offsetOf(b, a.EditKeys.CursorCell(b, b.Anchor, b.Cur))
	return at, at
}

// offsetOf is the offset of p in the text of b.
func offsetOf(b *buffer.Buffer, p buffer.Pos) int {
	n := lspdata.PosOf(b, p).Character
	for _, l := range b.Lines[:p.Row] {
		n += lspdata.ToUTF16(l, len(l)) + 1
	}
	return n
}

// posAt is the place of the offset n in the text of b.
func posAt(b *buffer.Buffer, n int) buffer.Pos {
	for row, l := range b.Lines {
		w := lspdata.ToUTF16(l, len(l))
		if n <= w || row == len(b.Lines)-1 {
			return buffer.Pos{Row: row, Col: lspdata.FromUTF16(l, max(0, n))}
		}
		n -= w + 1
	}
	return buffer.Pos{Row: 0, Col: 0}
}

// askField asks the host what can be typed at the cursor.
func (a *State) askField(explicit bool) {
	f, b := a.embedded, a.CurText().Buf
	f.asked++
	f.ver, f.cur = b.Version, b.Cur
	f.host.FieldComplete(f.asked, b.Text(), offsetOf(b, b.Cur), explicit)
}

// OfferField shows the answer to the completion n: items, in their order, for the
// text from the offset from up to the cursor. An answer that the text or the
// cursor has moved on from is dropped.
func (a *State) OfferField(n, from int, items []FieldItem) []Effect {
	f, t := a.embedded, a.CurText()
	b := t.Buf
	if n != f.asked || b.Version != f.ver || b.Cur != f.cur || a.EditKeys.Mode != editkeys.Insert || a.Pal.Open || a.finding() {
		return nil
	}
	accept := f.accept
	f.answered, f.accept = n, false
	all := make([]lspdata.CompletionItem, len(items))
	for i, it := range items {
		all[i].Label, all[i].Detail, all[i].InsertText = it.Label, it.Detail, it.Insert
	}
	a.LspUI.Offer(b, posAt(b, from), all)
	if accept {
		return a.lspDid(a.LspUI.AcceptCompletion())
	}
	return nil
}

// fieldKey is what the field does with a key before the editor has it. handled
// means that the key is done with.
func (a *State) fieldKey(k keys.Key) (handled bool) {
	key, f := k.String(), a.embedded
	f.accept = false
	switch key {
	case "tab":
		f.accept = a.Completing() && f.answered != f.asked
		return f.accept
	case "ctrl+q", "ctrl+s": // there is nothing to quit or to save
		return true
	case "esc":
		if a.LspUI.Comp != nil && a.Completing() {
			a.CloseCompletion()
			f.asked++ // an answer still to come does not open it again
			return true
		}
		if a.fieldIdle() {
			f.host.FieldEscaped()
		}
	case "enter":
		a.CloseCompletion() // a new line, also while the list is open
	}
	return false
}

// fieldIdle reports whether Esc has nothing to close or to leave.
func (a *State) fieldIdle() bool {
	b := a.CurText().Buf
	return a.EditKeys.Mode == editkeys.Normal && !a.EditKeys.Begun() && !b.HasExtra() && !a.LspUI.Hover.Open() &&
		!a.Pal.Open && !a.Cmd.Open && !a.finding() && a.yesNo() == nil
}

// fieldTyped follows what the key or the paste in did to the text, whose version
// was ver: typing asks for the completion, and taking a character away asks again
// while the list is open.
func (a *State) fieldTyped(in any, ver int) {
	b := a.CurText().Buf
	if a.EditKeys.Mode != editkeys.Insert || b.Version == ver || b.HasExtra() {
		return
	}
	k, ok := in.(keys.Key)
	if !ok {
		return
	}
	switch key := k.String(); {
	case keys.Typed(k) != "" && key != "enter" && key != "tab":
		a.askField(false)
	case (key == "backspace" || key == "ctrl+h") && a.LspUI.Comp != nil:
		a.askField(false)
	}
}

// syntaxName is the file name that decides the syntax of t.
func (a *State) syntaxName(t *Tab) string {
	if a.embedded != nil {
		return a.embedded.name
	}
	return t.Buf.Path
}

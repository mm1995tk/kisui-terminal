package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Editing is the modal editing (internal/core/internal/feature/editkeys) in the texts: what
// it is told of them, and what follows in them, in the popups that hang from them and in the
// status line from what a key did.
type Editing struct {
	Keys     *editkeys.State
	Texts    scene.Texts // where the text is on the screen, and how far it is scrolled
	Status   *statusline.State
	Copy     Copies
	Cmd      *cmdline.State
	Language Language     // the completion and the signature help follow what is typed
	Field    *field.State // the field that the text is of; nil = not a field
	Releases bool         // the terminal reports key releases
}

// Editing is the modal editing with the texts it acts on.
func (a *State) Editing() Editing {
	return Editing{
		Keys: &a.editKeys, Texts: a.texts(), Status: &a.status, Copy: a.Copies(), Cmd: &a.cmd,
		Language: a.language(), Field: a.embedded, Releases: a.releases,
	}
}

// shown is the text of t as the keys of the editor need to know it.
func (x Editing) shown(t *desk.Tab) editkeys.Shown {
	return editkeys.Shown{
		Buf:      t.Buf,
		Rows:     x.Texts.Sizes.EditRows,
		Page:     x.Texts.Sight(t).Page(),
		LineAt:   func(row int) int { return x.Texts.Desk.LineOn(t, t.Buf, row, x.Texts.Hang(t)) },
		Releases: x.Releases,
	}
}

// did does what the outcomes of the modal editing in t ask, in order, up to the first that
// asks for a command of the rest of the editor. rest begins with that one, which acts on the
// tab on, and is empty when there is none.
func (x Editing) did(t *desk.Tab, outcomes []editkeys.Outcome) (effs []Effect, on *desk.Tab, rest []editkeys.Outcome) {
	d, popups := x.Texts.Desk, x.Language.Servers.Popups()
	for len(outcomes) > 0 {
		left := outcomes
		outcomes = outcomes[1:]
		t = d.SameSide(t, x.Texts.Hang)
		switch o := left[0].(type) {
		case editkeys.Do, editkeys.Leaf, editkeys.Ex, editkeys.SpaceKey:
			return effs, t, left
		case editkeys.Follow:
			if o.Cursor {
				d.Follow()
			} else {
				d.Stay()
			}
		case editkeys.Notice:
			x.Status.Say(o.Msg, o.Bad)
		case editkeys.Counted:
			x.Status.About(t.Buf.Doc, o.Msg)
		case editkeys.Leap:
			d.MarkJumpFrom(t, o.From)
		case editkeys.Copied:
			x.Copy.yanked(t, o.Text, o.At)
		case editkeys.Yanked:
			x.Copy.keep(t, o.Text, o.At)
		case editkeys.Prompt:
			x.Cmd.Open(cmdline.Kind(o.Kind[:1]), o.Kind[1:]) // the rest is typed in it
		case editkeys.Typed:
			asked := x.Language.did(x.Language.Servers.Typed(d, t, o.Rune))
			if !o.Many { // with several cursors no popup opens; what is open or asked for still ends
				effs = append(effs, asked...)
			}
		case editkeys.Erased:
			popups.CompletionErased()
		case editkeys.EndCompletion:
			popups.CloseCompletion()
		case editkeys.Record:
			x.Keys.Record(o)
		case editkeys.PlayOn:
			// a loop, not a call for each step: there are as many as keys typed
			var now editkeys.Shown // a step may have closed the file: with none shown, PlayOn ends the repeat
			if t.IsText() {
				now = x.shown(t)
			}
			outcomes = append(x.Keys.PlayOn(now), outcomes...)
		case editkeys.HalfPage:
			d.HalfPage(t, o, x.Texts.Sight(t))
		case editkeys.ScrollLine:
			outcomes = append(x.Keys.Scrolled(d.ScrollLine(t, o, x.Texts.Sight(t))), outcomes...)
		case editkeys.NextLine:
			effs = append(effs, StartTimer{After: o.After, Fire: HoldScrollTick{Seq: o.Seq}})
		}
	}
	return effs, t, nil
}

// change edits, with f, the text that the cursor is in.
func (x Editing) change(f func(b *buffer.Buffer)) {
	if t := x.Texts.Desk.Editable(); t != nil {
		f(t.Buf)
		x.Texts.Desk.Follow()
	}
}

// toggleComment comments the lines of t out, or back in.
func (x Editing) toggleComment(t *desk.Tab) {
	if t.IsText() {
		t.Buf.ToggleComment(syntax.CommentPrefix(x.syntaxName(t)))
		x.Texts.Desk.Follow()
	}
}

// syntaxName is the file name that decides the syntax of t.
func (x Editing) syntaxName(t *desk.Tab) string {
	if x.Field != nil {
		return x.Field.Name()
	}
	return t.Buf.Path
}

// bind builds the keymap from the configuration k and reports problems
// in the status line.
func (x Editing) bind(k settings.Keys) {
	w := x.Keys.Bind(k, spacemenu.IsCommand)
	if len(w) == 0 {
		return
	}
	m := w[0]
	if len(w) > 1 {
		m = m.Add(msg.T1(dict.Dict.ConfigMoreKeys, len(w)-1))
	}
	x.Status.Fail(msg.ErrOf(m))
}

package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/field"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Editing is the modal editing (internal/core/internal/feature/editkeys) in the texts: what
// it is told of them, and what follows in them, in the popups that hang from them and in the
// status line from what a key did.
type Editing struct {
	keys     *editkeys.State
	desk     *desk.State
	texts    scene.Texts // where the text is on the screen, and how far it is scrolled
	status   *statusline.State
	copy     ops.Copies
	cmd      *cmdline.State
	lang     *language.State // the completion and the signature help follow what is typed
	field    *field.State    // the field that the text is of; nil = not a field
	releases bool            // the terminal reports key releases
}

// Editing is the modal editing with the texts it acts on.
func (a *State) Editing() Editing {
	return Editing{
		keys: &a.editKeys, desk: &a.desk, texts: a.texts(), status: &a.status, copy: a.Copies(), cmd: &a.cmd,
		lang: &a.lang, field: a.embedded, releases: a.releases,
	}
}

// shown is the text of t as the keys of the editor need to know it.
func (x Editing) shown(t *desk.Tab) editkeys.Shown {
	sight := x.texts.Sight(t)
	return editkeys.Shown{
		Buf:      t.Buf,
		Rows:     sight.Sizes.EditRows,
		Page:     sight.Page(),
		LineAt:   func(row int) int { return x.desk.LineOn(t, t.Buf, row, x.texts.Hang(t)) },
		Releases: x.releases,
	}
}

// did does what the outcomes of the modal editing in t ask, in order, up to the first that
// asks for a command of the rest of the editor. rest begins with that one, which acts on the
// tab on, and is empty when there is none.
func (x Editing) did(t *desk.Tab, outcomes []editkeys.Outcome) (effs []event.Effect, on *desk.Tab, rest []editkeys.Outcome) {
	d, popups := x.desk, x.lang.Popups()
	for len(outcomes) > 0 {
		left := outcomes
		outcomes = outcomes[1:]
		t = d.SameSide(t, x.texts.Hang)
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
			x.status.Say(o.Msg, o.Bad)
		case editkeys.Counted:
			x.status.About(t.Buf.Doc, o.Msg)
		case editkeys.Leap:
			d.MarkJumpFrom(t, o.From)
		case editkeys.Copied:
			x.copy.Yanked(t, o.Text, o.At)
		case editkeys.Yanked:
			x.copy.Keep(t, o.Text, o.At)
		case editkeys.Prompt:
			x.cmd.Open(cmdline.Kind(o.Kind[:1]), o.Kind[1:]) // the rest is typed in it
		case editkeys.Typed:
			asked := event.AskServers(x.lang.Typed(d, t, o.Rune))
			if !o.Many { // with several cursors no popup opens; what is open or asked for still ends
				effs = append(effs, asked...)
			}
		case editkeys.Erased:
			popups.CompletionErased()
		case editkeys.EndCompletion:
			popups.CloseCompletion()
		case editkeys.Record:
			x.keys.Record(o)
		case editkeys.PlayOn:
			// a loop, not a call for each step: there are as many as keys typed
			var now editkeys.Shown // a step may have closed the file: with none shown, PlayOn ends the repeat
			if t.IsText() {
				now = x.shown(t)
			}
			outcomes = append(x.keys.PlayOn(now), outcomes...)
		case editkeys.HalfPage:
			d.HalfPage(t, o, x.texts.Sight(t))
		case editkeys.ScrollLine:
			outcomes = append(x.keys.Scrolled(d.ScrollLine(t, o, x.texts.Sight(t))), outcomes...)
		case editkeys.NextLine:
			effs = append(effs, event.StartTimer{After: o.After, Fire: event.HoldScrollTick{Seq: o.Seq}})
		}
	}
	return effs, t, nil
}

// change edits, with f, the text that the cursor is in.
func (x Editing) change(f func(b *buffer.Buffer)) {
	if t := x.desk.Editable(); t != nil {
		f(t.Buf)
		x.desk.Follow()
	}
}

// toggleComment comments the lines of t out, or back in.
func (x Editing) toggleComment(t *desk.Tab) {
	if t.IsText() {
		t.Buf.ToggleComment(syntax.CommentPrefix(x.field.SyntaxName(t.Buf.Path)))
		x.desk.Follow()
	}
}

// bindKeys builds the keymap of keys from the configuration k and reports problems in the
// status line.
func bindKeys(keys *editkeys.State, status *statusline.State, k settings.Keys) {
	w := keys.Bind(k, spacemenu.IsCommand)
	if len(w) == 0 {
		return
	}
	m := w[0]
	if len(w) > 1 {
		m = m.Add(msg.T1(dict.Dict.ConfigMoreKeys, len(w)-1))
	}
	status.Fail(msg.ErrOf(m))
}

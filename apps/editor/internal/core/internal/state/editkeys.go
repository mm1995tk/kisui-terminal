package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/clipboard"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The modal editing (internal/core/internal/feature/editkeys) in the editor: what it is
// told, and what the editor does about what a key asked for.

// HandleEditKey implements Helix-style modal editing for text tabs. The key acts
// on t.
func (a *State) HandleEditKey(t *desk.Tab, in keys.Key) []Effect {
	if t == nil || t.Kind() != desk.TabText {
		return nil
	}
	if a.desk.FullPreview(t) {
		a.editKeys.BackToNormal() // e.g. after switching back to this tab from insert mode
		if !a.fullPreviewKey(in.String()) {
			a.editKeys.Forget()
			a.status.Info(msg.T(dict.Dict.FullPreview))
			return nil
		}
	}
	return a.edited(t, a.editKeys.Key(in, a.shownText(t)))
}

// fullPreviewKey reports whether a key may run while the Markdown preview
// fills the editor area.
func (a *State) fullPreviewKey(key string) bool {
	if a.editKeys.InSpaceTree() {
		return a.spaceKeyAllowed(key) // the tree hides the rows that would edit the hidden buffer
	}
	return a.editKeys.WithoutText(key)
}

// shownText is the text of t as the keys of the editor need to know it.
func (a *State) shownText(t *desk.Tab) editkeys.Shown {
	return editkeys.Shown{
		Buf:      t.Buf,
		Rows:     a.regions.Sizes().EditRows,
		Page:     a.texts().Sight(t).Page(),
		LineAt:   func(row int) int { return a.desk.LineOn(t, t.Buf, row, a.texts().Hang(t)) },
		Releases: a.releases,
	}
}

// edited does what the outcomes of the modal editing in t ask of the editor.
func (a *State) edited(t *desk.Tab, outcomes []editkeys.Outcome) []Effect {
	var effs []Effect
	for len(outcomes) > 0 {
		o := outcomes[0]
		outcomes = outcomes[1:]
		t = a.desk.SameSide(t, a.texts().Hang)
		switch o := o.(type) {
		case editkeys.Follow:
			if o.Cursor {
				a.desk.Follow()
			} else {
				a.desk.Stay()
			}
		case editkeys.Notice:
			a.status.Say(o.Msg, o.Bad)
		case editkeys.Counted:
			a.status.About(t.Buf.Doc, o.Msg)
		case editkeys.Leap:
			a.desk.MarkJumpFrom(t, o.From)
		case editkeys.Copied:
			a.keepYank(t, o.Text, o.At)
			a.copyOnly(o.Text)
		case editkeys.Yanked:
			a.keepYank(t, o.Text, o.At)
		case editkeys.Do:
			effs = append(effs, a.editCommand(t, o.What)...)
		case editkeys.Leaf:
			effs = append(effs, a.boundLeaf(o.Name)...)
			t = a.desk.Cur()
		case editkeys.Ex:
			effs = append(effs, a.ExecCommand(o.Line)...)
		case editkeys.SpaceKey:
			effs = append(effs, a.spaceKey(o.Key)...)
			t = a.desk.Cur()
		case editkeys.Prompt:
			a.cmd.Open(cmdline.Kind(o.Kind[:1]), o.Kind[1:]) // the rest is typed in it
		case editkeys.Typed:
			asked := a.language().did(a.lang.Typed(&a.desk, t, o.Rune))
			if !o.Many { // with several cursors no popup opens; what is open or asked for still ends
				effs = append(effs, asked...)
			}
		case editkeys.Erased:
			a.lang.Popups().CompletionErased()
		case editkeys.EndCompletion:
			a.lang.Popups().CloseCompletion()
		case editkeys.Record:
			a.editKeys.Record(o)
		case editkeys.PlayOn:
			// a loop, not a call for each step: there are as many as keys typed
			var on editkeys.Shown // a step may have closed the file: with none shown, PlayOn ends the repeat
			if t.IsText() {
				on = a.shownText(t)
			}
			outcomes = append(a.editKeys.PlayOn(on), outcomes...)
		case editkeys.HalfPage:
			a.desk.HalfPage(t, o, a.texts().Sight(t))
		case editkeys.ScrollLine:
			effs = append(effs, a.edited(t, a.editKeys.Scrolled(a.desk.ScrollLine(t, o, a.texts().Sight(t))))...)
		case editkeys.NextLine:
			effs = append(effs, StartTimer{After: o.After, Fire: HoldScrollTick{Seq: o.Seq}})
		}
	}
	return effs
}

// editCommand runs a command that a key of the modal editing in t asked for.
func (a *State) editCommand(t *desk.Tab, c editkeys.Command) []Effect {
	switch c {
	case editkeys.Hover:
		return a.language().did(a.lang.Hover(&a.desk, t))
	case editkeys.Definition:
		return a.language().did(a.lang.Definition(&a.desk, t))
	case editkeys.References:
		return a.language().did(a.lang.References(&a.desk, t))
	case editkeys.Complete:
		return a.completion(t)
	case editkeys.Rename:
		return a.language().rename(t)
	case editkeys.NextDiagnostic:
		return a.language().did(a.lang.StepDiagnostic(t, 1))
	case editkeys.PrevDiagnostic:
		return a.language().did(a.lang.StepDiagnostic(t, -1))
	case editkeys.NextMark:
		return a.stepMark(t, 1)
	case editkeys.PrevMark:
		return a.stepMark(t, -1)
	case editkeys.JumpBackward:
		a.files().Jump(t, -1, a.texts().Hang)
	case editkeys.JumpForward:
		a.files().Jump(t, 1, a.texts().Hang)
	case editkeys.LastFile:
		a.files().Did(a.desk.ShowLast(t))
	case editkeys.ToggleComment:
		a.toggleComment(t)
	case editkeys.ScrollLeft:
		a.desk.ScrollHalfScreen(t, -1, a.texts().Sight(t))
	case editkeys.ScrollRight:
		a.desk.ScrollHalfScreen(t, 1, a.texts().Sight(t))
	case editkeys.FlipLineNumbers:
		a.flipLineNumbers()
	case editkeys.Find:
		a.FindBox().Open(t, false)
	case editkeys.FindBackward:
		a.FindBox().Open(t, true)
	case editkeys.PasteClipboard:
		if s := a.pasteText(); s != "" {
			t.Buf.InsertBlock(s)
		}
	}
	return nil
}

// loadKeymap builds the keymap from the configuration and reports problems
// in the status line.
func (a *State) loadKeymap() {
	w := a.editKeys.Bind(a.cfg.Keys, spacemenu.IsCommand)
	if len(w) == 0 {
		return
	}
	m := w[0]
	if len(w) > 1 {
		m = m.Add(msg.T1(dict.Dict.ConfigMoreKeys, len(w)-1))
	}
	a.status.Fail(msg.ErrOf(m))
}

// aboutTab is what the row of t in the buffer picker is about.
func (a *State) aboutTab(t *desk.Tab) *view.About {
	if t.Path() == "" {
		return nil
	}
	rel := cells.Visible(a.Rel(t.Path()))
	dir := filepath.Dir(rel)
	if dir == "." {
		dir = ""
	}
	return view.AboutFile(rel, dir)
}

// BufferPicker lists open tabs (Helix "Space b"), the one seen last first and the
// current one at the end, so that Enter goes back to the file before.
func (a *State) BufferPicker() []Effect {
	tabs := a.desk.Recent()
	items := make([]palette.Item, len(tabs))
	for i, t := range tabs {
		label := t.Title()
		if t.Dirty() {
			label += " ●"
		}
		items[i] = palette.Item{
			Label:  msg.S(label),
			Detail: msg.S(cells.Visible(a.Rel(t.Path()))),
			About:  a.aboutTab(t),
		}
	}
	return a.pal.Pick(msg.T(dict.Dict.EditingBuffers), items, func(i int) []Effect {
		a.files().GoToTab(tabs[i])
		return nil
	})
}

// wantsReleases reports whether Ctrl+D / Ctrl+U would scroll now: the Helix
// normal or select mode in the editor, with nothing open that takes the keys. Text is not typed there, so losing IME input to
// key-release reporting does no harm.
func (a *State) wantsReleases() bool {
	return a.editKeys.Mode() != editkeys.Insert && a.regions.Focus() == regions.FocusEditor && a.desk.CurText() != nil && a.taker() == takerNone
}

// editOperations is the operations on the text.
var editOperations = operations{
	"undo":                   quiet(func(a *State) { a.editBuf(func(b *buffer.Buffer) { b.Undo() }) }),
	"redo":                   quiet(func(a *State) { a.editBuf(func(b *buffer.Buffer) { b.Redo() }) }),
	"toggle_comments":        quiet(func(a *State) { a.toggleComment(a.desk.Editable()) }),
	"yank_to_clipboard":      (*State).copySystem,
	"paste_clipboard_after":  func(a *State) []Effect { return a.pasteSystem(true) },
	"paste_clipboard_before": func(a *State) []Effect { return a.pasteSystem(false) },
	"yank_picker":            (*State).yankPicker,
	"search":                 quiet(func(a *State) { a.FindBox().Open(a.desk.Side(), false) }),
	"goto_line_prompt":       quiet(func(a *State) { a.cmd.Open(cmdline.GoTo, "") }),
	"global_search":          func(a *State) []Effect { return a.SearchWindow().Open(search.FQuery) },
}

// copySystem is Space y: copy the selection (or the character under the
// cursor) to the system clipboard.
func (a *State) copySystem() []Effect {
	if t := a.desk.Side(); t != nil && t.Kind() == desk.TabText {
		s, e := t.Buf.SelectionOrChar()
		text := t.Buf.TextRange(s, e)
		a.keepYank(t, text, s)
		a.copyOnly(text)
		a.status.Info(msg.T(dict.Dict.EditingCopied))
	}
	return nil
}

// pasteSystem is Space p / Space P: paste the system clipboard after or
// before the selection.
func (a *State) pasteSystem(after bool) []Effect {
	t := a.desk.Editable()
	if t == nil {
		return nil
	}
	if s, ok := clipboard.Read(); ok {
		return a.edited(t, editkeys.Put(t.Buf, s, after))
	}
	return nil
}

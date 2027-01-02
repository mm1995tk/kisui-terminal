package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/pasting"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The modal editing (internal/core/internal/feature/editkeys) in the editor: what it is
// told, and what the editor does about what a key asked for.

// HandleEditKey implements Helix-style modal editing for text tabs. The key acts
// on t.
func (a *State) HandleEditKey(t *desk.Tab, in keys.Key) []event.Effect {
	if t == nil || t.Kind() != desk.TabText {
		return nil
	}
	if a.desk.FullPreview(t) {
		a.editKeys.BackToNormal() // e.g. after switching back to this tab from insert mode
		allowed := a.editKeys.WithoutText(in.String())
		if a.editKeys.InSpaceTree() {
			allowed = a.SpaceMenu().allows(in.String()) // the tree hides the rows that would edit the hidden buffer
		}
		if !allowed {
			a.editKeys.Forget()
			a.status.Info(msg.T(dict.Dict.FullPreview))
			return nil
		}
	}
	return a.edited(t, a.editKeys.Key(in, a.Editing().Shown(t)))
}

// edited does what the outcomes of the modal editing in t ask of the editor: Editing does
// what stays in the text, and the commands that reach the rest of the editor are run here.
func (a *State) edited(t *desk.Tab, outcomes []editkeys.Outcome) []event.Effect {
	var effs []event.Effect
	for len(outcomes) > 0 {
		done, on, rest := a.Editing().Did(t, outcomes)
		effs, t = append(effs, done...), on
		if len(rest) == 0 {
			break
		}
		outcomes = rest[1:]
		reads := a.clip.Reads()
		switch o := rest[0].(type) {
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
		case editkeys.Follow, editkeys.Notice, editkeys.Counted, editkeys.Leap, editkeys.Copied, editkeys.Yanked, editkeys.Prompt,
			editkeys.Typed, editkeys.Erased, editkeys.EndCompletion, editkeys.Record, editkeys.PlayOn, editkeys.HalfPage,
			editkeys.ScrollLine, editkeys.NextLine:
			// Editing has done it
		}
		if a.clip.Reads() != reads { // the rest is for after the paste
			a.clip.Then(outcomes)
			break
		}
	}
	return effs
}

// editCommand runs a command that a key of the modal editing in t asked for.
func (a *State) editCommand(t *desk.Tab, c editkeys.Command) []event.Effect {
	switch c {
	case editkeys.Hover:
		return a.language().Did(a.lang.Hover(&a.desk, t))
	case editkeys.Definition:
		return a.language().Did(a.lang.Definition(&a.desk, t))
	case editkeys.References:
		return a.language().Did(a.lang.References(&a.desk, t))
	case editkeys.Complete:
		return a.completion(t)
	case editkeys.Rename:
		return a.language().Rename(t)
	case editkeys.NextDiagnostic:
		return a.language().Did(a.lang.StepDiagnostic(t, 1))
	case editkeys.PrevDiagnostic:
		return a.language().Did(a.lang.StepDiagnostic(t, -1))
	case editkeys.NextMark:
		return a.Agents().StepMark(t, 1)
	case editkeys.PrevMark:
		return a.Agents().StepMark(t, -1)
	case editkeys.JumpBackward:
		a.files().Jump(t, -1, a.texts().Hang)
	case editkeys.JumpForward:
		a.files().Jump(t, 1, a.texts().Hang)
	case editkeys.LastFile:
		a.files().Did(a.desk.ShowLast(t))
	case editkeys.ToggleComment:
		a.change().ToggleComment(t)
	case editkeys.ScrollLeft:
		a.desk.ScrollHalfScreen(t, -1, a.texts().Sight(t))
	case editkeys.ScrollRight:
		a.desk.ScrollHalfScreen(t, 1, a.texts().Sight(t))
	case editkeys.FlipLineNumbers:
		a.lineFlip.press(a.releases)
	case editkeys.Find:
		a.FindBox().Open(t, false)
	case editkeys.FindBackward:
		a.FindBox().Open(t, true)
	case editkeys.PasteClipboard:
		return a.Pasting().AtCursor(t)
	}
	return nil
}

// editOperations is the operations on the text.
var editOperations = operations{
	"undo":                   quiet(func(a *State) { a.change().Edit(func(b *buffer.Buffer) { b.Undo() }) }),
	"redo":                   quiet(func(a *State) { a.change().Edit(func(b *buffer.Buffer) { b.Redo() }) }),
	"toggle_comments":        quiet(func(a *State) { a.change().ToggleComment(a.desk.Editable()) }),
	"yank_to_clipboard":      quiet(func(a *State) { a.Copies().Selection(a.desk.Side()) }),
	"paste_clipboard_after":  func(a *State) []event.Effect { return a.Pasting().Beside(pasting.After) },
	"paste_clipboard_before": func(a *State) []event.Effect { return a.Pasting().Beside(pasting.Before) },
	"yank_picker":            func(a *State) []event.Effect { return a.YankPicker().Pick() },
	"search":                 quiet(func(a *State) { a.FindBox().Open(a.desk.Side(), false) }),
	"goto_line_prompt":       quiet(func(a *State) { a.cmd.Open(cmdline.GoTo, "") }),
	"global_search":          func(a *State) []event.Effect { return a.SearchWindow().Open(search.FQuery) },
}

package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// Press does the operation action of a button (view.Button).
func (a *State) Press(action string) []event.Effect {
	switch action {
	case shape.PressCopyPath:
		return a.CurPath().CopyRel()
	case shape.PressCopyOther:
		a.TwoPanes().FocusOther()
		return a.CurPath().CopyRel()
	case shape.PressSplit:
		a.Diffs().ToggleSplit()
		return nil
	}
	return a.HoverPointer().Press(action)
}

// PressItem is a press on an item of a list of the popup called name: list is
// the place of the list among those of the popup, row that of the item in all
// of the list. It does what choosing the item with the keys does. A line of the
// search is only selected, so that the file beside it shows it; pressing the
// selected one opens it.
func (a *State) PressItem(name view.PopupName, list, row int) []event.Effect {
	switch name {
	case view.PopupCompletion:
		if in, ok := a.lang.PickCompletion(&a.desk, row); ok {
			a.completions().Insert(in)
		}
	case view.PopupPalette:
		if a.pal.Open() {
			return a.paletteDid(a.pal.Choose(row))
		}
	case view.PopupSearch:
		return a.SearchWindow().Press(list, row)
	case view.PopupFind:
		a.FindBox().Press(list, row)
	case view.PopupConfirm:
		if keys := ask.Keys(); a.ask.Current() != nil && row >= 0 && row < len(keys) {
			return ops.AnswerKey(&a.ask, keys[row])
		}
	case view.PopupPoint, view.PopupHover, view.PopupSignature, view.PopupCard, view.PopupComposer, view.PopupMenu, view.PopupContext, view.PopupProposal, view.PopupKeys, view.PopupTrust, view.PopupCmdline:
		// chosen with the keys
	}
	return nil
}

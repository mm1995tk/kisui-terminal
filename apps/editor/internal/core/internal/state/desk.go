package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The desk (internal/core/internal/desk) in the editor: what follows from its files
// being opened, closed and shown, and what it is told of the marks and the pointing.

// ---- opening and closing ----

// CloseTab closes the current tab, asking first when it has unsaved changes;
// force closes it without asking.
func (a *State) CloseTab(force bool) []Effect {
	t := a.desk.CurTab()
	if t == nil {
		return nil
	}
	if force || !t.Dirty() {
		return a.closeTab(t)
	}
	a.ask.Open(Question{
		Prompt: msg.T1(dict.Dict.CloseUnsaved, a.Rel(t.Path())),
		Yes:    msg.T(dict.Dict.ConfirmClose),
		No:     msg.T(dict.Dict.ConfirmEdit),
		OnYes:  func() []Effect { return a.closeTab(t) },
		OnNo:   nothing,

		Discards: true,
	})
	return nil
}

// closeTab closes t, whatever is not saved. t may be gone, or not be shown, by
// the time the question of CloseTab is answered.
func (a *State) closeTab(t *desk.Tab) []Effect {
	if !a.desk.Has(t) {
		return nil
	}
	a.files().Close(t)
	if a.single {
		return a.Quit()
	}
	return nil
}

// CloseTabs closes every tab but keep (nil keeps none). When any tab to close
// has unsaved changes and force is off, nothing is closed.
func (a *State) CloseTabs(keep *desk.Tab, force bool) []Effect {
	if a.single {
		return nil
	}
	if n := a.desk.Unsaved(keep); !force && n > 0 {
		a.refuse(msg.T1(dict.Dict.CloseUnsavedMany, n))
		return nil
	}
	a.files().CloseAllBut(keep)
	return nil
}

// ---- the two panes ----

// SplitOpen splits the editor area. The file stays in the left pane, and the
// right pane, which gets the focus, shows the last file (ga) or, with none,
// asks for a file.
func (a *State) SplitOpen() []Effect {
	outs, ok := a.desk.Split(a.regions.Sizes().EditorCols)
	a.files().Did(outs)
	switch {
	case !ok:
		return nil
	case a.desk.CurTab() == nil:
		return a.pal.Show(a.root, "")
	}
	return a.SetFocus(regions.FocusEditor)
}

// FocusPane moves the focus to the pane on side (0 = left, 1 = right). Diff mode has
// the two sides of the diff in place of the panes.
func (a *State) FocusPane(side int) []Effect {
	if a.desk.Diff().On() && !a.single {
		return a.FocusDiffSide(side == 0)
	}
	a.files().ToPane(side)
	return nil
}

// focusOtherPane moves the focus to the other pane.
func (a *State) focusOtherPane() []Effect {
	if a.desk.Diff().On() && !a.single {
		return a.FocusDiffSide(!a.desk.Diff().Left())
	}
	return a.FocusPane(a.desk.OtherSide())
}

// ---- the diff of a tab ----

// DiffFor is the up-to-date diff view of t, or nil outside diff mode
// (desk.State.DiffFor).
func (a *State) DiffFor(t *desk.Tab) *desk.DiffView {
	if a.desk.DiffFileOf(t) == nil {
		return nil // what hangs under its lines need not be made out
	}
	return a.desk.DiffFor(t, a.texts().Hang(t))
}

// SetDiffSide moves the cursor to the left side (left) or the right side of
// the diff of the current file, and reports whether it can: there is a left
// side only in the side by side diff of a file that is in the base.
func (a *State) SetDiffSide(left bool) bool {
	t := a.desk.CurText()
	f := a.desk.DiffFileOf(t)
	if f == nil {
		return false
	}
	outs, ok := a.desk.Diff().Cross(f, left)
	a.comparing().diffDid(outs)
	if ok {
		a.DiffFor(t)
	}
	return ok
}

// FocusDiffSide is SetDiffSide for the keys: it puts the focus on the editor
// too.
func (a *State) FocusDiffSide(left bool) []Effect {
	if !a.SetDiffSide(left) {
		return nil
	}
	return a.SetFocus(regions.FocusEditor)
}

// onSide handles a key or a paste with handle, which is given the tab it acts
// on (nil: no tab is open): the side of the diff that the cursor is on.
func (a *State) onSide(handle func(t *desk.Tab) []Effect) []Effect {
	var effs []Effect
	a.desk.OnSide(max(0, a.regions.Sizes().EditRows), func(t *desk.Tab) { effs = handle(t) })
	return effs
}

// ---- the operations ----

// deskOperations is the operations on the files that are open and the panes that show them.
var deskOperations = operations{
	"file_picker":             func(a *State) []Effect { return a.pal.Show(a.root, "") },
	"command_palette":         func(a *State) []Effect { return a.pal.Show(a.root, ">") },
	"buffer_picker":           (*State).BufferPicker,
	"new_file":                (*State).newFile,
	"save_as":                 (*State).saveAs,
	"quit_editor":             (*State).Quit,
	"restart_editor":          (*State).Restart,
	"jump_backward":           quiet(func(a *State) { a.files().Jump(a.desk.Cur(), -1, a.texts().Hang) }),
	"jump_forward":            quiet(func(a *State) { a.files().Jump(a.desk.Cur(), 1, a.texts().Hang) }),
	"goto_last_accessed_file": quiet(func(a *State) { a.files().Did(a.desk.ShowLast(a.desk.Cur())) }),
	"jump_view_left":          func(a *State) []Effect { return a.FocusPane(0) },
	"jump_view_right":         func(a *State) []Effect { return a.FocusPane(1) },
	"rotate_view":             (*State).focusOtherPane,
	"wclose":                  quiet(func(a *State) { a.files().Did(a.desk.Unsplit(false)) }),
}

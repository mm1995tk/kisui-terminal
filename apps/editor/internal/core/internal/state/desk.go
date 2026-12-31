package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The desk (internal/core/internal/desk) in the editor: what follows from its files
// being opened, closed and shown, and what it is told of the marks and the pointing.

// deskDid does what the outcomes of the desk ask of the editor.
func (a *State) deskDid(outcomes []desk.Outcome) {
	for _, o := range outcomes {
		switch o := o.(type) {
		case desk.Opened:
			a.editKeys.BackToNormal()
			a.attachLSP(o.Tab)
		case desk.Closed:
			a.lang.Detach(o.Tab)
			if o.Tab.Image() != nil {
				a.out.ui.ImageClosed(o.Tab.Image().Id)
			}
		case desk.Turned:
			a.editKeys.BackToNormal()
			a.CloseCompletion()
		case desk.Reveal:
			a.reveal(o.Path)
		case desk.Notice:
			a.status.Say(o.Msg, o.Bad)
		case desk.Failed:
			a.status.Fail(o.Err)
		}
	}
}

// reveal selects path in the file tree, which single-file mode does not have.
func (a *State) reveal(path string) {
	if !a.single {
		a.explorer.Reveal(path)
	}
}

// ---- opening and closing ----

// OpenFile shows the file at path, opening a tab for it unless one is open. It
// reports whether the file is shown.
func (a *State) OpenFile(path string) bool {
	outs, ok := a.desk.Open(path)
	a.deskDid(outs)
	return ok
}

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
	a.tabsClosed(a.desk.Close(t))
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
	a.tabsClosed(a.desk.CloseAllBut(keep))
	return nil
}

// tabsClosed follows the tabs of outs being closed: another file is shown, or none,
// and then the file tree has the keys.
func (a *State) tabsClosed(outs []desk.Outcome) {
	a.deskDid(outs)
	a.CloseCompletion()
	a.editKeys.BackToNormal()
	if !a.single && len(a.desk.All()) == 0 && a.regions.Focus() == regions.FocusEditor {
		a.SetFocus(regions.FocusExplorer)
	}
}

// jump goes back (dir -1) or forward (dir +1) in the positions jumped from. The cursor
// is in t.
func (a *State) jump(t *desk.Tab, dir int) []Effect {
	outs, ok := a.desk.Jump(t, dir, a.hang)
	a.deskDid(outs)
	if !ok {
		return nil
	}
	return a.SetFocus(regions.FocusEditor)
}

// leaveReadOnly ends insert mode when the text the cursor is in takes no edits:
// it may have become so while it was typed in (diff mode switched to HEAD, a tour
// began).
func (a *State) leaveReadOnly() {
	if t := a.desk.Side(); a.editKeys.Mode() != editkeys.Insert || !t.ReadOnlyShown() && (!t.IsText() || !t.Buf.Locked) {
		return
	}
	a.editKeys.BackToNormal()
	a.CloseCompletion()
}

// ---- the two panes ----

// SplitOpen splits the editor area. The file stays in the left pane, and the
// right pane, which gets the focus, shows the last file (ga) or, with none,
// asks for a file.
func (a *State) SplitOpen() []Effect {
	outs, ok := a.desk.Split(a.regions.Sizes().EditorCols)
	a.deskDid(outs)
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
	outs, ok := a.desk.FocusSide(side)
	a.deskDid(outs)
	if !ok {
		return nil
	}
	return a.SetFocus(regions.FocusEditor)
}

// focusOtherPane moves the focus to the other pane.
func (a *State) focusOtherPane() []Effect {
	if a.desk.Diff().On() && !a.single {
		return a.FocusDiffSide(!a.desk.Diff().Left())
	}
	return a.FocusPane(a.desk.OtherSide())
}

// ---- the diff of a tab ----

// hang is what hangs under the lines of t: the notes of its marks, and the room of the
// bubble of the pointing.
func (a *State) hang(t *desk.Tab) desk.Hang {
	return a.link.Hang(&a.desk, a.regions.Sizes(), t)
}

// sight is what decides which part of t is in view.
func (a *State) sight(t *desk.Tab) desk.Sight {
	return desk.Sight{Sizes: a.regions.Sizes(), Hang: a.hang(t)}
}

// DiffFor is the up-to-date diff view of t, or nil outside diff mode
// (desk.State.DiffFor).
func (a *State) DiffFor(t *desk.Tab) *desk.DiffView {
	if a.desk.DiffFileOf(t) == nil {
		return nil // what hangs under its lines need not be made out
	}
	return a.desk.DiffFor(t, a.hang(t))
}

// DiffOf is DiffFor that changes nothing, for drawing (desk.State.DiffOf).
func (a *State) DiffOf(t *desk.Tab) *desk.DiffView {
	if a.desk.DiffFileOf(t) == nil {
		return nil
	}
	return a.desk.DiffOf(t, a.hang(t))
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
	a.diffDid(outs)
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
	"jump_backward":           func(a *State) []Effect { return a.jump(a.desk.Cur(), -1) },
	"jump_forward":            func(a *State) []Effect { return a.jump(a.desk.Cur(), 1) },
	"goto_last_accessed_file": quiet(func(a *State) { a.deskDid(a.desk.ShowLast(a.desk.Cur())) }),
	"jump_view_left":          func(a *State) []Effect { return a.FocusPane(0) },
	"jump_view_right":         func(a *State) []Effect { return a.FocusPane(1) },
	"rotate_view":             (*State).focusOtherPane,
	"wclose":                  quiet(func(a *State) { a.deskDid(a.desk.Unsplit(false)) }),
}

// goToLine puts the cursor on line n.
func (a *State) goToLine(n int) []Effect {
	a.desk.MarkJump(a.desk.Cur())
	if t := a.desk.CurText(); t != nil {
		t.Buf.GotoLine(n)
		a.desk.Follow()
	}
	return a.SetFocus(regions.FocusEditor)
}

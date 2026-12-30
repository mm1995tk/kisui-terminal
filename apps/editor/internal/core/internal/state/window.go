package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// MinSplitW is the narrowest editor area that is split: two panes of at
// least 20 columns and the line between them.
const MinSplitW = 41

// SplitWanted reports whether the editor area is split now. Diff mode and
// single-file mode use the whole area for one file, and the split comes back
// when they end.
func (a *State) SplitWanted() bool { return a.tabs.IsSplit() && !a.single && !a.gd.On }

// SplitOpen splits the editor area. The file stays in the left pane, and the
// right pane, which gets the focus, shows the last file (ga) or, with none,
// asks for a file.
func (a *State) SplitOpen() []Effect {
	switch {
	case a.single:
		return nil
	case a.tabs.IsSplit():
		a.status.Info(msg.T(dict.Dict.WindowAlready))
		return nil
	case a.gd.On:
		a.status.Info(msg.T(dict.Dict.WindowNoDiff))
		return nil
	case a.regions.Sizes().EditorCols < MinSplitW:
		a.status.Info(msg.T(dict.Dict.WindowNarrow))
		return nil
	}
	cur := a.curTab()
	if cur == nil {
		a.status.Info(msg.T(dict.Dict.WindowNoFile))
		return nil
	}
	cur.Transient = false
	a.tabs.Split()
	a.paneChanged()
	if a.curTab() == nil {
		return a.pal.Show(a.root, "")
	}
	return a.SetFocus(regions.FocusEditor)
}

// FocusPane moves the focus to the pane on side (0 = left, 1 = right).
func (a *State) FocusPane(side int) []Effect {
	if a.gd.On && !a.single { // diff mode has the two sides in place of the panes
		return a.FocusDiffSide(side == 0)
	}
	if !a.SplitWanted() {
		if a.tabs.IsSplit() {
			a.status.Info(msg.T(dict.Dict.WindowNoDiff))
		} else {
			a.status.Info(msg.T(dict.Dict.WindowNoSplit))
		}
		return nil
	}
	if a.tabs.FocusSide(side) {
		a.paneChanged()
	}
	return a.SetFocus(regions.FocusEditor)
}

// focusOtherPane moves the focus to the other pane.
func (a *State) focusOtherPane() []Effect {
	if a.gd.On && !a.single {
		return a.FocusDiffSide(!a.gd.Left)
	}
	return a.FocusPane(a.tabs.OtherSide())
}

// paneChanged follows when the focused pane shows another file.
func (a *State) paneChanged() {
	a.follow = true
	a.editKeys.BackToNormal()
	a.CloseCompletion()
}

// closeSplit goes back to one pane. keepFocused picks which file stays in it;
// the other file stays open, only not shown.
func (a *State) closeSplit(keepFocused bool) {
	if !a.tabs.IsSplit() {
		a.status.Info(msg.T(dict.Dict.WindowNoSplit))
		return
	}
	if a.tabs.Unsplit(keepFocused) {
		a.paneChanged()
	}
	a.follow = true
}

// showInPane shows the open tab t in the focused pane. A tab that the other pane
// shows is swapped over instead, so that the focus stays where it is.
func (a *State) showInPane(t *Tab) {
	a.tabs.ShowHere(t)
	a.paneChanged()
}

// settlePanes follows the files opened, closed and shown by an event
// (panes.State.Settle). The file of the other pane stays open when another is
// looked at.
func (a *State) settlePanes() {
	a.tabs.Settle()
	if t := a.tabs.Other(); t != nil {
		t.Transient = false
	}
}

// openFileHere is OpenFile for commands that act on the focused pane (Ctrl+O,
// Ctrl+I): a file the other pane shows is swapped into this one.
func (a *State) openFileHere(path string) bool {
	abs, _ := filepath.Abs(path)
	if t := a.tabs.Other(); t != nil && t.Path() == abs {
		a.showInPane(t)
		return true
	}
	return a.OpenFile(path)
}

// OtherTab is the file of the pane that is not focused while the editor is
// split (nil = empty or not split).
func (a *State) OtherTab() *Tab { return a.shownTab(a.tabs.Other()) }

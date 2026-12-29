package editor

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
)

// MinSplitW is the narrowest editor area that is split: two panes of at
// least 20 columns and the line between them.
const MinSplitW = 41

// SplitWanted reports whether the editor area is split now. Diff mode and
// single-file mode use the whole area for one file, and the split comes back
// when they end.
func (a *State) SplitWanted() bool { return a.Tabs.IsSplit() && !a.single && !a.Gd.On }

// SplitOpen splits the editor area. The file stays in the left pane, and the
// right pane, which gets the focus, shows the last file (ga) or, with none,
// asks for a file.
func (a *State) SplitOpen() []Effect {
	switch {
	case a.single:
		return nil
	case a.Tabs.IsSplit():
		a.Status.InfoText(msg.T("win.already"))
		return nil
	case a.Gd.On:
		a.Status.InfoText(msg.T("win.nodiff"))
		return nil
	case a.EditorCols() < MinSplitW:
		a.Status.InfoText(msg.T("win.narrow"))
		return nil
	}
	cur := a.curTab()
	if cur == nil {
		a.Status.InfoText(msg.T("win.nofile"))
		return nil
	}
	cur.Transient = false
	a.Tabs.Split()
	a.paneChanged()
	if a.curTab() == nil {
		return a.Pal.Show(a.Root, "")
	}
	return a.SetFocus(FocusEditor)
}

// FocusPane moves the focus to the pane on side (0 = left, 1 = right).
func (a *State) FocusPane(side int) []Effect {
	if a.Gd.On && !a.single { // diff mode has the two sides in place of the panes
		return a.FocusDiffSide(side == 0)
	}
	if !a.SplitWanted() {
		if a.Tabs.IsSplit() {
			a.Status.InfoText(msg.T("win.nodiff"))
		} else {
			a.Status.InfoText(msg.T("win.nosplit"))
		}
		return nil
	}
	if a.Tabs.FocusSide(side) {
		a.paneChanged()
	}
	return a.SetFocus(FocusEditor)
}

// focusOtherPane moves the focus to the other pane.
func (a *State) focusOtherPane() []Effect {
	if a.Gd.On && !a.single {
		return a.FocusDiffSide(!a.Gd.Left)
	}
	return a.FocusPane(a.Tabs.OtherSide())
}

// paneChanged follows when the focused pane shows another file.
func (a *State) paneChanged() {
	a.Follow = true
	a.EditKeys.Mode = editkeys.Normal
	a.LspUI.Comp = nil
}

// closeSplit goes back to one pane. keepFocused picks which file stays in it;
// the other file stays open, only not shown.
func (a *State) closeSplit(keepFocused bool) {
	if !a.Tabs.IsSplit() {
		a.Status.InfoText(msg.T("win.nosplit"))
		return
	}
	if a.Tabs.Unsplit(keepFocused) {
		a.paneChanged()
	}
	a.Follow = true
}

// showInPane shows the open tab t in the focused pane. A tab that the other pane
// shows is swapped over instead, so that the focus stays where it is.
func (a *State) showInPane(t *Tab) {
	a.Tabs.ShowHere(t)
	a.paneChanged()
}

// settlePanes follows the files opened, closed and shown by an event
// (panes.State.Settle). The file of the other pane stays open when another is
// looked at.
func (a *State) settlePanes() {
	a.Tabs.Settle()
	if t := a.Tabs.Other(); t != nil {
		t.Transient = false
	}
}

// openFileHere is OpenFile for commands that act on the focused pane (Ctrl+O,
// Ctrl+I): a file the other pane shows is swapped into this one.
func (a *State) openFileHere(path string) bool {
	abs, _ := filepath.Abs(path)
	if t := a.Tabs.Other(); t != nil && t.Path() == abs {
		a.showInPane(t)
		return true
	}
	return a.OpenFile(path)
}

// OtherTab is the file of the pane that is not focused while the editor is
// split (nil = empty or not split).
func (a *State) OtherTab() *Tab { return a.shownTab(a.Tabs.Other()) }

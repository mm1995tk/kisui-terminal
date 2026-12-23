package core

import (
	"path/filepath"
	"slices"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// The editor area can be split into two panes side by side (never more, and
// never one above the other). The focused pane shows a.cur(), which is what
// every command acts on; the other pane shows a.other (nil = empty). Both
// panes draw their own title row. The same file is never in both panes: opening
// the file of the other pane moves the focus there instead.

// PaneSplit is the split of the editor area: whether it is split, the side
// (0 = left) the focused pane is on, the file of the other pane, and the file
// each pane showed before its current one (ga).
type PaneSplit struct {
	Split     bool
	Pane      int
	Other     *Tab
	Prev      *Tab // the file the focused pane showed before the current one
	otherPrev *Tab // Prev of the other pane
}

// MinSplitW is the narrowest editor area that is split: two panes of at
// least 20 columns and the line between them.
const MinSplitW = 41

// SplitWanted reports whether the editor area is split now. Diff mode and
// single-file mode use the whole area for one file, and the split comes back
// when they end.
func (a *Core) SplitWanted() bool { return a.Panes.Split && !a.single && !a.Gd.On }

// tabIndex is the index of t in a.tabs, or -1.
func (a *Core) tabIndex(t *Tab) int {
	if t == nil {
		return -1
	}
	return slices.Index(a.Tabs, t)
}

// SplitOpen splits the editor area. The file stays in the left pane, and the
// right pane, which gets the focus, shows the last file (ga) or, with none,
// asks for a file.
func (a *Core) SplitOpen() []Effect {
	switch {
	case a.single:
		return nil
	case a.Panes.Split:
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
	prev := a.Panes.Prev
	if a.tabIndex(prev) < 0 || prev == cur {
		prev = nil
	}
	a.Panes.Split, a.Panes.Pane = true, 1
	a.Panes.Other, a.Panes.otherPrev = cur, nil
	a.Panes.Prev = nil
	a.Active = a.tabIndex(prev)
	a.seenTab = a.curTab()
	a.Follow = true
	a.Helix.Mode = ModeNormal
	a.LspUI.Comp = nil
	if prev == nil {
		return a.Pal.Show(a.Root, "")
	}
	return a.SetFocus(FocusEditor)
}

// FocusPane moves the focus to the pane on side (0 = left, 1 = right).
func (a *Core) FocusPane(side int) []Effect {
	if a.Gd.On && !a.single { // diff mode has the two sides in place of the panes
		return a.FocusDiffSide(side == 0)
	}
	if !a.SplitWanted() {
		if a.Panes.Split {
			a.Status.InfoText(msg.T("win.nodiff"))
		} else {
			a.Status.InfoText(msg.T("win.nosplit"))
		}
		return nil
	}
	if side != a.Panes.Pane {
		a.swapPanes()
		a.Panes.Pane = side
	}
	return a.SetFocus(FocusEditor)
}

// focusOtherPane moves the focus to the other pane.
func (a *Core) focusOtherPane() []Effect {
	if a.Gd.On && !a.single {
		return a.FocusDiffSide(!a.Gd.Left)
	}
	return a.FocusPane(1 - a.Panes.Pane)
}

// swapPanes makes the other pane's file the focused one's, and the reverse.
// The pane keeps its own "last file".
func (a *Core) swapPanes() {
	cur := a.curTab()
	a.Active = a.tabIndex(a.Panes.Other)
	a.Panes.Other = cur
	a.Panes.Prev, a.Panes.otherPrev = a.Panes.otherPrev, a.Panes.Prev
	a.seenTab = a.curTab()
	a.Follow = true
	a.Helix.Mode = ModeNormal
	a.LspUI.Comp = nil
}

// closeSplit goes back to one pane. keepFocused picks which file stays in it;
// the other file stays open, only not shown.
func (a *Core) closeSplit(keepFocused bool) {
	if !a.Panes.Split {
		a.Status.InfoText(msg.T("win.nosplit"))
		return
	}
	if !keepFocused && a.Panes.Other != nil {
		a.swapPanes()
	}
	a.Panes.Split, a.Panes.Pane, a.Panes.Other, a.Panes.otherPrev = false, 0, nil, nil
	a.Follow = true
}

// showInPane shows tab i in the focused pane. A tab that the other pane shows
// is swapped over instead, so that the focus stays where it is.
func (a *Core) showInPane(i int) {
	if i < 0 || i >= len(a.Tabs) {
		return
	}
	if a.Panes.Split && a.Tabs[i] == a.Panes.Other {
		a.Panes.Other = a.curTab()
		a.Panes.otherPrev, a.Panes.Prev = a.Panes.Prev, a.Panes.otherPrev
	}
	a.Active = i
	a.Follow = true
	a.Helix.Mode = ModeNormal
	a.LspUI.Comp = nil
}

// NormalizeSplit keeps the panes consistent after an event: a closed file
// leaves its pane empty, an empty split is dropped, and a file chosen that the
// other pane shows takes the focus to that pane.
func (a *Core) NormalizeSplit() {
	if !a.Panes.Split {
		a.Panes.Other, a.Panes.otherPrev = nil, nil
		return
	}
	if a.tabIndex(a.Panes.Other) < 0 {
		a.Panes.Other = nil
	}
	if cur := a.curTab(); cur != nil && cur == a.Panes.Other {
		a.Panes.Other = a.seenTab
		if a.tabIndex(a.Panes.Other) < 0 || a.Panes.Other == cur {
			a.Panes.Other = nil
		}
		a.Panes.Pane = 1 - a.Panes.Pane
		a.Panes.Prev, a.Panes.otherPrev = a.Panes.otherPrev, a.Panes.Prev
		a.seenTab = cur
	}
	if a.curTab() == nil && a.Panes.Other == nil {
		a.Panes.Split, a.Panes.Pane = false, 0
	}
	if a.Panes.Other != nil {
		a.Panes.Other.Transient = false
	}
}

// openFileHere is OpenFile for commands that act on the focused pane (Ctrl+O,
// Ctrl+I): a file the other pane shows is swapped into this one.
func (a *Core) openFileHere(path string) bool {
	abs, _ := filepath.Abs(path)
	if a.Panes.Split && a.Panes.Other != nil && a.Panes.Other.Path() == abs {
		a.showInPane(a.tabIndex(a.Panes.Other))
		return true
	}
	return a.OpenFile(path)
}

// OtherTab is the file of the pane that is not focused while the editor is
// split (nil = empty or not split).
func (a *Core) OtherTab() *Tab { return a.shownTab(a.Panes.Other) }

// FocusedFirst reports whether the focused pane is the first (left) one.
func (ps *PaneSplit) FocusedFirst() bool { return ps.Pane == 0 }

// OtherPane is the side (0 = left) the pane that is not focused is on.
func (ps *PaneSplit) OtherPane() int { return 1 - ps.Pane }

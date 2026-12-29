package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/diff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// diffhead.go is the right side of diff mode when it is HEAD (RightHead): a
// changed file is shown as HEAD has it, read-only, in place of the file.
//
// Each open tab of a changed file gets a HEAD view (Tab.head): a tab of its
// own, not in State.tabs, whose buffer holds the file at the commit HEAD and
// refuses every edit. Cur (and so CurText, the keys and the drawing) gives
// the HEAD view in place of the tab, so the diff, the cursor, the search and
// the review work on it as they do on the file; what manages the tabs (closing,
// the last file, the split) and what follows the files (saving, the language
// servers, watching the disk) keeps to the tabs themselves, which stay as they
// are. syncHeads makes and drops the views after every message.

// curTab is the tab of the focused pane, or nil when there is none: Cur
// without the HEAD view that diff mode may show in its place.
func (a *State) curTab() *Tab {
	return a.tabs.Cur()
}

// shownTab is what is shown for t: its HEAD view while diff mode shows HEAD on
// the right and t's file is one of the changes, t itself otherwise.
func (a *State) shownTab(t *Tab) *Tab {
	if t.IsText() && t.head.tab != nil && a.gd.HeadShown() && t.head.rev == a.gd.Head {
		return t.head.tab
	}
	return t
}

// ReadOnlyShown reports whether t is shown read-only: the HEAD view of a file,
// or the left side of a diff.
func (t *Tab) ReadOnlyShown() bool { return t != nil && t.Kind() == TabText && t.Buf.ReadOnly }

// syncHeads gives every open tab of a changed file its HEAD view while diff
// mode shows HEAD on the right (made again when HEAD moved), and drops them
// otherwise. A new view starts where the tab is.
func (a *State) syncHeads() {
	on := a.gd.HeadShown()
	for _, t := range a.tabs.All() {
		if t.Kind() != TabText {
			continue
		}
		f := a.gd.ByAbs[t.Buf.Path]
		if !on || t.Buf.Path == "" || !hasHeadView(f) {
			t.head.tab, t.head.rev = nil, ""
			continue
		}
		if t.head.tab != nil && t.head.rev == a.gd.Head {
			continue
		}
		h := NewTab(buffer.NewReadOnly(t.Buf.Path, a.headText(f)))
		h.Buf.UseTabs = t.Buf.UseTabs
		h.Buf.Cur = h.Buf.ClampPos(buffer.Pos{Row: t.Buf.Cur.Row, Col: 0})
		h.Buf.ScrollRow = min(t.Buf.ScrollRow, max(0, len(h.Buf.Lines)-1))
		t.head.tab, t.head.rev = h, a.gd.Head
		a.follow = true
	}
}

// hasHeadView reports whether the changed file f is shown as HEAD has it
// while diff mode shows HEAD on the right: a text file that HEAD has.
func hasHeadView(f *diff.File) bool {
	return f != nil && f.Status != "binary" && f.Status != "deleted"
}

// headText is the file of f at the commit HEAD ("" when git cannot show it).
func (a *State) headText(f *diff.File) string {
	if out, err := extcmd.Run(a.GitTopDir(), nil, "git", "show", a.gd.Head+":"+f.Path()); err == nil {
		return string(out)
	}
	return ""
}

// heads is the HEAD views of the open tabs.
func (a *State) heads() []*Tab {
	var out []*Tab
	for _, t := range a.tabs.All() {
		if t.IsText() && t.head.tab != nil {
			out = append(out, t.head.tab)
		}
	}
	return out
}

// leaveReadOnly ends insert mode when the text the cursor is in takes no edits:
// it may have become so while it was typed in (diff mode switched to HEAD, a tour
// began).
func (a *State) leaveReadOnly() {
	if t := a.sideTab(); a.editKeys.Mode != editkeys.Insert || !t.ReadOnlyShown() && (!t.IsText() || !t.Buf.Locked) {
		return
	}
	a.editKeys.Mode = editkeys.Normal
	a.lspUI.Comp = nil
}

// tellRefused says so when a text refused an edit (it is read-only, or a tour is on).
func (a *State) tellRefused() {
	if t := a.CurText(); t != nil && t.Dv != nil && t.Dv.Left != nil && t.Dv.Left.Buf.Refused {
		t.Dv.Left.Buf.Refused = false
		a.status.Fail(msg.Err(dict.Dict.DiffReadOnlyLeft))
	}
	for _, h := range a.heads() {
		if h.Buf.Refused {
			h.Buf.Refused = false
			a.status.Fail(msg.Err(dict.Dict.DiffReadOnly))
		}
	}
	for _, t := range a.tabs.All() {
		if t.IsText() && t.Buf.Refused {
			t.Buf.Refused = false
			a.status.Fail(msg.Err(dict.Dict.ReadOnlyInTour))
		}
	}
}

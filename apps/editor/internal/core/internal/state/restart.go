package state

import (
	"encoding/json"
	"os"
	"slices"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The editor starts again in the version that is installed now (Space q r): the
// program ends, and the one that takes its place goes on from what this one left
// (session). It is for a UI whose process outlives an update of the editor: a
// pane of kisui-terminal.

// RestartReported says whether the UI can start the editor again. As
// ReleasesReported, it is the front end telling about itself.
type RestartReported struct{ On bool }

// session is what goes from an editor to the one that takes its place, as JSON.
// The two may be of different versions: what the new one does not know, or does
// not find, it leaves as it is after a start. It has nothing that is not in a
// file: an editor with something to lose does not start again.
type session struct {
	Tabs   []openTab `json:"tabs"`   // in the order they are listed
	Recent []int     `json:"recent"` // lastShown
	// Beside is the index of the tab of the pane without the focus. Split is
	// whether there is one, and Side the side of the pane with the focus.
	Beside int  `json:"beside"`
	Split  bool `json:"split"`
	Side   int  `json:"side"`

	Focus    string   `json:"focus"` // files, changes; anything else is the text
	SideBar  bool     `json:"sideBar"`
	Folders  []string `json:"folders"`  // those open in the file tree
	Selected string   `json:"selected"` // the entry the cursor of the file tree is on
	Diff     *diffing `json:"diff,omitempty"`
}

// openTab is an open file.
type openTab struct {
	Path      string               `json:"path"`
	Transient bool                 `json:"transient,omitempty"`
	Cur       buffer.Pos           `json:"cur"`
	Anchor    *buffer.Pos          `json:"anchor,omitempty"` // where the selection starts
	Top       int                  `json:"top"`              // the scroll
	Left      int                  `json:"left"`
	Preview   markdown.PreviewMode `json:"preview,omitempty"`
}

// diffing is diff mode: the sides it compares, and the pull request, or 0.
type diffing struct {
	Base  string `json:"base"`
	Right string `json:"right"`
	PR    int    `json:"pr,omitempty"`
}

const (
	focusFiles   = "files"
	focusChanges = "changes"
	focusText    = "text"
)

// Restart ends the program for the UI to start it again. It refuses while
// something is in no file: changes that are not saved, and review comments that
// are not sent.
func (a *State) Restart() []Effect {
	if n := a.dirtyCount(); n > 0 {
		a.status.Fail(msg.Err1(dict.Dict.RestartUnsaved, n))
		return nil
	}
	if n, writing := a.review().Discards(0); n > 0 || writing {
		a.status.Fail(msg.Err(dict.Dict.RestartUnsent))
		return nil
	}
	left, err := json.Marshal(a.session())
	if err != nil {
		a.status.Fail(err)
		return nil
	}
	a.out.ui.Restart(left)
	return a.leave()
}

// session is what the editor is at.
func (a *State) session() session {
	all := a.desk.All()
	tabs := make([]openTab, len(all))
	for i, t := range all {
		tabs[i] = whereIs(t)
	}
	selected := ""
	if n := a.explorer.Selected(); n != nil {
		selected = n.Path
	}
	return session{
		Tabs: tabs, Recent: a.lastShown(), Beside: slices.Index(all, a.desk.OtherTab()), Split: a.desk.IsSplit(), Side: a.desk.PaneSide(),
		Focus: a.focusName(), SideBar: a.regions.Layout().SideShown, Folders: a.explorer.Expanded(), Selected: selected, Diff: a.compared(),
	}
}

// lastShown is the tabs as indices, the one shown now first and those shown
// before it after.
func (a *State) lastShown() []int {
	recent := a.desk.Recent()
	if n := len(recent) - 1; n > 0 && a.desk.CurTab() != nil {
		recent = append([]*desk.Tab{recent[n]}, recent[:n]...)
	}
	out := make([]int, len(recent))
	for i, t := range recent {
		out[i] = slices.Index(a.desk.All(), t)
	}
	return out
}

func (a *State) focusName() string {
	switch a.regions.Focus() {
	case regions.FocusExplorer:
		return focusFiles
	case regions.FocusChanges:
		return focusChanges
	case regions.FocusEditor, regions.FocusTerminal: // the text
	}
	return focusText
}

func (a *State) compared() *diffing {
	if !a.desk.Diff().On() {
		return nil
	}
	pr := 0
	if p := a.desk.Diff().ShownPR(); p != nil {
		pr = p.Number
	}
	sides := a.desk.Diff().Sides()
	d := diffing{Base: sides.Left, Right: sides.Right, PR: pr}
	return &d
}

// whereIs is t with where it is.
func whereIs(t *desk.Tab) openTab {
	if t.Kind() != desk.TabText {
		return openTab{Path: t.Path(), Transient: t.Transient(), Cur: buffer.Pos{Row: 0, Col: 0}, Anchor: nil, Top: 0, Left: 0, Preview: markdown.PreviewOff}
	}
	b := t.Buf
	return openTab{Path: t.Path(), Transient: t.Transient(), Cur: b.Cur, Anchor: b.Anchor, Top: b.ScrollRow, Left: b.ScrollCol, Preview: t.Preview().Mode()}
}

// Resume goes on from what the editor whose place this one takes left (Restart).
// It is for right after the start.
func (a *State) Resume(left []byte) []Effect {
	var s session
	if json.Unmarshal(left, &s) != nil {
		return nil // of a version that this one does not know
	}
	tabs := make([]*desk.Tab, len(s.Tabs)) // nil: gone since
	for i, o := range s.Tabs {
		tabs[i] = a.reopen(o)
	}
	at := func(i int) *desk.Tab {
		if i < 0 || i >= len(tabs) {
			return nil
		}
		return tabs[i]
	}
	recent := make([]*desk.Tab, len(s.Recent))
	for i, n := range s.Recent {
		recent[i] = at(n)
	}
	a.desk.Arrange(recent, s.Split, at(s.Beside), s.Side)
	if a.single {
		a.desk.Stay()
		return nil
	}
	a.explorer.Restore(s.Folders, s.Selected)
	var effs []Effect
	if s.Diff != nil {
		effs = a.compareAgain(*s.Diff)
	}
	if s.SideBar != a.regions.Layout().SideShown {
		a.SetSide(s.SideBar)
	}
	focus := regions.FocusEditor
	switch {
	case s.Focus == focusChanges && a.desk.Diff().On():
		focus = regions.FocusChanges
	case s.Focus != focusText || a.desk.CurTab() == nil && !a.desk.IsSplit():
		focus = regions.FocusExplorer
	}
	effs = Batch(effs, a.SetFocus(focus))
	a.desk.Stay() // each text is scrolled to where it was, with the cursor in view or not
	return effs
}

// reopen opens o as it was, or gives nil when it cannot be.
func (a *State) reopen(o openTab) *desk.Tab {
	if _, err := os.Stat(o.Path); err != nil || !a.OpenFile(o.Path) {
		return nil
	}
	t := a.desk.CurTab()
	if o.Transient {
		t.Lend()
	}
	if t.Kind() != desk.TabText {
		return t
	}
	t.Buf.Place(o.Cur, o.Anchor, o.Top, o.Left)
	if markdown.IsMarkdown(o.Path) && o.Preview > markdown.PreviewOff && o.Preview <= markdown.PreviewFull {
		t.Preview().Restore(o.Preview)
	}
	return t
}

// compareAgain opens diff mode as d has it.
func (a *State) compareAgain(d diffing) []Effect {
	if d.PR != 0 {
		return a.diffDid(a.desk.Diff().Compare(d.PR, d.Right))
	}
	return a.diffDid(a.desk.Diff().Show(gitdiff.BaseHead, gitdiff.RightWork, nil))
}

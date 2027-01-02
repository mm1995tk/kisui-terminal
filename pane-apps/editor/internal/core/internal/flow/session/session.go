// Package session is what an editor that ends leaves to the one that takes its place: the
// open files and where each is, what the panes show, the file tree and diff mode.
package session

import (
	"encoding/json"
	"os"
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Session goes from one editor to the next as JSON. The two may be of different
// versions: what the new one does not know, or does not find, it leaves as it is after a
// start. It has nothing that is not in a file: an editor with something to lose does not
// start again.
type Session struct {
	Tabs   []Tab `json:"tabs"`   // in the order they are listed
	Recent []int `json:"recent"` // the tabs by index, the one shown now first and those shown before it after
	// Beside is the index of the tab of the pane without the focus. Split is
	// whether there is one, and Side the side of the pane with the focus.
	Beside int  `json:"beside"`
	Split  bool `json:"split"`
	Side   int  `json:"side"`

	Focus    string   `json:"focus"` // files, changes; anything else is the text
	SideBar  bool     `json:"sideBar"`
	Folders  []string `json:"folders"`  // those open in the file tree
	Selected string   `json:"selected"` // the entry the cursor of the file tree is on
	Diff     *Diff    `json:"diff,omitempty"`
}

// Tab is an open file.
type Tab struct {
	Path      string               `json:"path"`
	Transient bool                 `json:"transient,omitempty"`
	Cur       buffer.Pos           `json:"cur"`
	Anchor    *buffer.Pos          `json:"anchor,omitempty"` // where the selection starts
	Top       int                  `json:"top"`              // the scroll
	Left      int                  `json:"left"`
	Preview   markdown.PreviewMode `json:"preview,omitempty"`
}

// Diff is diff mode: the sides it compares, and the pull request, or 0.
type Diff struct {
	Base  string `json:"base"`
	Right string `json:"right"`
	PR    int    `json:"pr,omitempty"`
}

const (
	focusFiles   = "files"
	focusChanges = "changes"
	focusText    = "text"
)

// Of is what the editor with d, tree and r is at.
func Of(d *desk.State, tree *explorer.Tree, r *regions.State) Session {
	all := d.All()
	tabs := make([]Tab, len(all))
	for i, t := range all {
		tabs[i] = whereIs(t)
	}
	selected := ""
	if n := tree.Selected(); n != nil {
		selected = n.Path
	}
	return Session{
		Tabs: tabs, Recent: lastShown(d), Beside: slices.Index(all, d.OtherTab()), Split: d.IsSplit(), Side: d.PaneSide(),
		Focus: focusName(r.Focus()), SideBar: r.Layout().SideShown, Folders: tree.Expanded(), Selected: selected, Diff: compared(d.Diff()),
	}
}

func lastShown(d *desk.State) []int {
	recent := d.Recent()
	if n := len(recent) - 1; n > 0 && d.CurTab() != nil {
		recent = append([]*desk.Tab{recent[n]}, recent[:n]...)
	}
	out := make([]int, len(recent))
	for i, t := range recent {
		out[i] = slices.Index(d.All(), t)
	}
	return out
}

func focusName(f regions.Focus) string {
	switch f {
	case regions.FocusExplorer:
		return focusFiles
	case regions.FocusChanges:
		return focusChanges
	case regions.FocusEditor, regions.FocusTerminal: // the text
	}
	return focusText
}

func compared(d *gitdiff.State) *Diff {
	if !d.On() {
		return nil
	}
	pr := 0
	if p := d.ShownPR(); p != nil {
		pr = p.Number
	}
	sides := d.Sides()
	out := Diff{Base: sides.Left, Right: sides.Right, PR: pr}
	return &out
}

// whereIs is t with where it is.
func whereIs(t *desk.Tab) Tab {
	if t.Kind() != desk.TabText {
		return Tab{Path: t.Path(), Transient: t.Transient(), Cur: buffer.Pos{Row: 0, Col: 0}, Anchor: nil, Top: 0, Left: 0, Preview: markdown.PreviewOff}
	}
	b := t.Buf
	return Tab{Path: t.Path(), Transient: t.Transient(), Cur: b.Cur, Anchor: b.Anchor, Top: b.ScrollRow, Left: b.ScrollCol, Preview: t.Preview().Mode()}
}

// Encode is s as it is handed over.
func (s Session) Encode() ([]byte, error) { return json.Marshal(s) }

// Decode is the session that was handed over as left. ok is false when this version does
// not know it.
func Decode(left []byte) (s Session, ok bool) {
	return s, json.Unmarshal(left, &s) == nil
}

// OpenFiles opens the files in d as they were, each with open, which reports whether it
// could, and has the panes show what they showed. A file that is gone is left out.
func (s Session) OpenFiles(d *desk.State, open func(path string) bool) {
	tabs := make([]*desk.Tab, len(s.Tabs)) // nil: gone since
	for i, t := range s.Tabs {
		if _, err := os.Stat(t.Path); err == nil && open(t.Path) {
			tabs[i] = d.CurTab()
			t.place(tabs[i])
		}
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
	d.Arrange(recent, s.Split, at(s.Beside), s.Side)
}

// place puts the cursor, the scroll and the preview of tab where they were.
func (t Tab) place(tab *desk.Tab) {
	if t.Transient {
		tab.Lend()
	}
	if tab.Kind() != desk.TabText {
		return
	}
	tab.Buf.Place(t.Cur, t.Anchor, t.Top, t.Left)
	if markdown.IsMarkdown(t.Path) && t.Preview > markdown.PreviewOff && t.Preview <= markdown.PreviewFull {
		tab.Preview().Restore(t.Preview)
	}
}

// Compare opens diff mode as it was, if it was on.
func (s Session) Compare(d *gitdiff.State) []gitdiff.Outcome {
	switch {
	case s.Diff == nil:
		return nil
	case s.Diff.PR != 0:
		return d.Compare(s.Diff.PR, s.Diff.Right)
	}
	return d.Show(gitdiff.BaseHead, gitdiff.RightWork, nil)
}

// Focused is the region that has the focus in d, whose files are open again: the one that
// had it, or the file tree when that has nothing to show.
func (s Session) Focused(d *desk.State) regions.Focus {
	switch {
	case s.Focus == focusChanges && d.Diff().On():
		return regions.FocusChanges
	case s.Focus != focusText || d.CurTab() == nil && !d.IsSplit():
		return regions.FocusExplorer
	}
	return regions.FocusEditor
}

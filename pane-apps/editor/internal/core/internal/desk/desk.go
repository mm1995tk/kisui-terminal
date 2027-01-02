// Package desk is what is open in the editor: the files (Tab), what the one or two
// panes show of them and from which row on, and diff mode, which shows a file beside its
// base or as HEAD has it. It opens, closes, splits and follows the disk; what else has to happen for it (a
// language server told, a message shown, the keys back in normal mode) it says in an
// Outcome.
package desk

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/jumplist"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/panes"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Place is where the editor is open.
type Place struct {
	Root   string // the folder
	Top    string // the top of the git repository it is in, "" outside one
	Single bool   // it edits one file only (NewSingle), with no diff mode and no second pane
}

// State is the desk.
type State struct {
	at    Place
	files *buffer.Pool // the texts open in the process, nil: each is opened for this desk alone

	tabs     panes.State[*Tab] // the open files, and what the one or two panes show
	jumps    jumplist.List     // positions to return to (Ctrl+O / Ctrl+I)
	diff     gitdiff.State     // diff mode
	written  []*Tab            // the tabs saved since TakeWritten
	unsaving bool              // no text is written (WithoutSaving)
	previews markdown.State    // what the Markdown previews share: their diagrams and images, and the text picked in one
	follow   bool              // scroll to the cursor on next render
	fitted   fitted            // the cursor as the last frame showed it, to keep it in view when note rows come or go (Fit)
}

// New is a desk with nothing open.
func New(at Place, files *buffer.Pool) State {
	return State{
		at: at, files: files,
		tabs: panes.State[*Tab]{}, jumps: jumplist.List{}, diff: gitdiff.NewState(), written: nil, unsaving: false, previews: markdown.NewState(), follow: false, fitted: fitted{tab: nil, marks: 0, shown: false, diff: false, rows: 0},
	}
}

// Outcome is something that follows from what was done with the files and that the
// rest of the editor acts on.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Opened is a tab that was just opened, and is shown.
type Opened struct{ Tab *Tab }

// Closed is a tab that was just closed.
type Closed struct{ Tab *Tab }

// Turned is the focused pane showing another file: what belongs to the cursor of the
// one before it ends.
type Turned struct{}

// Reveal is the file, or the folder, at Path being what the person looks at.
type Reveal struct{ Path string }

// Notice is a line for the person; Bad: something went wrong.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

// Failed is an error for the person.
type Failed struct{ Err error }

func (Opened) isOutcome() {}
func (Closed) isOutcome() {}
func (Turned) isOutcome() {}
func (Reveal) isOutcome() {}
func (Notice) isOutcome() {}
func (Failed) isOutcome() {}

// info is the notice m alone.
func info(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

// Diff is diff mode.
func (s *State) Diff() *gitdiff.State { return &s.diff }

// Previews is what the Markdown previews share.
func (s *State) Previews() *markdown.State { return &s.previews }

// Top is the top of the git repository, or the folder of the editor outside one.
func (s *State) Top() string {
	if s.at.Top == "" {
		return s.at.Root
	}
	return s.at.Top
}

// rel is p relative to the folder of the editor.
func (s *State) rel(p string) string { return paths.RelTo(s.at.Root, p) }

// ---- what is open and shown ----

// All is the open tabs, in the order they are listed.
func (s *State) All() []*Tab { return s.tabs.All() }

// Has reports whether t is open.
func (s *State) Has(t *Tab) bool { return s.tabs.Has(t) }

// Recent is the open tabs, the one that had the focus last first and the current one
// at the end.
func (s *State) Recent() []*Tab { return s.tabs.Recent() }

// CurTab is the tab of the focused pane, or nil when there is none: Cur
// without the HEAD view that diff mode may show in its place.
func (s *State) CurTab() *Tab { return s.tabs.Cur() }

// Cur is the tab shown in the focused pane, or nil when there is none: the
// tab, or its HEAD view while diff mode shows HEAD on the right (CurTab is
// the tab itself). In a diff it is the file whichever side the cursor is on;
// Side is the side the cursor is on.
func (s *State) Cur() *Tab { return s.Shown(s.tabs.Cur()) }

// CurText is the current tab when it holds text, or nil.
func (s *State) CurText() *Tab {
	if t := s.Cur(); t.IsText() {
		return t
	}
	return nil
}

// OtherTab is the tab of the pane that is not focused (nil: empty, or not split).
func (s *State) OtherTab() *Tab { return s.tabs.Other() }

// Other is what the pane that is not focused shows: OtherTab, or its HEAD view.
func (s *State) Other() *Tab { return s.Shown(s.tabs.Other()) }

// IsSplit reports whether the area has two panes, shown or not (SplitWanted).
func (s *State) IsSplit() bool { return s.tabs.IsSplit() }

// PaneSide is the side (0 = left) the focused pane is on.
func (s *State) PaneSide() int { return s.tabs.Side() }

// OtherSide is the side the pane that is not focused is on.
func (s *State) OtherSide() int { return s.tabs.OtherSide() }

// SplitWanted reports whether the editor area is split now. Diff mode and
// single-file mode use the whole area for one file, and the split comes back
// when they end.
func (s *State) SplitWanted() bool { return s.tabs.IsSplit() && !s.at.Single && !s.diff.On() }

// ---- the scroll that follows the cursor ----

// Follow makes the next frame scroll to the cursor.
func (s *State) Follow() { s.follow = true }

// Stay leaves the view where it is, though the cursor has moved.
func (s *State) Stay() { s.follow = false }

// Follows reports whether the next frame scrolls to the cursor.
func (s *State) Follows() bool { return s.follow }

package gitdiff

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
)

// Outcome is something that follows from what happened in diff mode and that
// the rest of the editor acts on. The state here asks no host, runs nothing off
// the main loop, opens no file, moves no focus and writes no status line: its
// methods change it and give back what is left to do, in order. Nil means
// nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Opened says that diff mode opened, or went to other sides: State has them.
type Opened struct{}

// Closed says that diff mode closed.
type Closed struct{}

// Crossed says that the cursor goes to the other side of the diff (State.Left).
type Crossed struct{}

// Follow says that the view is laid out another way and is to follow the
// cursor.
type Follow struct{}

// Read is a read of the list of changes: run Load off the main loop with these
// and give what it returns to State.Apply.
type Read struct {
	Gen         int
	Base, Right string
	PR          *prdata.Info
}

// ReadReview says that the review of the pull request compared with is to be
// read.
type ReadReview struct{}

// FindBranchPR is a lookup of the open pull requests of the branch checked out:
// give what the host answers to State.TakeBranchPRs, with this Seq, Right and
// Quiet.
type FindBranchPR struct {
	Seq   int
	Right string // the right side to open the pull request with
	Quiet bool   // the branch having none is only told
}

// FindPR is a lookup of pull request Num: give what the host answers (Found) to
// State.TakePR.
type FindPR struct {
	Seq     int
	Num     int
	Refresh bool // it is the one shown, looked up again
	Right   string
}

// ListPRs is a lookup of the open pull requests of the repository: give what
// the host answers to State.TakePRs, with this Right.
type ListPRs struct{ Right string }

// PickPR is the pull requests for the person to pick one from, in place of the
// line that says they are looked up: give the row picked to State.Picked.
type PickPR struct{ Rows []PRRow }

// PRRow is a pull request in the list of PickPR.
type PRRow struct {
	Label  msg.Msg
	Detail msg.Msg
	num    int
	right  string
}

// Found is the pull request that was looked up, in place of the line that says
// so: ask what has to be asked before it is opened, and go on with
// State.OpenFound.
type Found struct {
	PR      *prdata.Info
	Refresh bool
	Right   string
}

// Switch is a pull request whose branch is not the one checked out: it opens
// once State.Checkout has switched to it.
type Switch struct {
	PR    *prdata.Info
	Right string
}

// Checkout is a switch to the branch of PR, with the changes that are not
// committed stashed first when Stash is set: give how it went to
// State.TakeCheckout.
type Checkout struct {
	Seq   int
	PR    *prdata.Info
	Stash bool
	Right string
}

// Pull is a `git pull` of the branch: give how it went to State.TakePull.
type Pull struct{ Seq int }

// Chosen is the changed file to open: Path is from the top of the repository.
type Chosen struct{ Path string }

// Again says that the person asks for the list of changes again. What is read again with it
// is not known here: a pull request compared with may have moved on.
type Again struct{}

// ToTree says that the keys go to the file tree.
type ToTree struct{}

// Leave says that the keys go to the editor, or to the file tree when nothing is open.
type Leave struct{}

// Notice is a line for the person. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

func (Opened) isOutcome()       {}
func (Closed) isOutcome()       {}
func (Crossed) isOutcome()      {}
func (Follow) isOutcome()       {}
func (Read) isOutcome()         {}
func (ReadReview) isOutcome()   {}
func (FindBranchPR) isOutcome() {}
func (FindPR) isOutcome()       {}
func (ListPRs) isOutcome()      {}
func (PickPR) isOutcome()       {}
func (Found) isOutcome()        {}
func (Switch) isOutcome()       {}
func (Checkout) isOutcome()     {}
func (Pull) isOutcome()         {}
func (Chosen) isOutcome()       {}
func (Again) isOutcome()        {}
func (ToTree) isOutcome()       {}
func (Leave) isOutcome()        {}
func (Notice) isOutcome()       {}

// said is the Notice of m, which is not an error.
func said(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

// refused is the Notice of something that was not done.
func refused(why msg.Msg) []Outcome { return []Outcome{Notice{Msg: why, Bad: true}} }

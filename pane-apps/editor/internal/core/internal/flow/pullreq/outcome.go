package pullreq

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
)

// Outcome is something that follows from what happened with a pull request, its review or
// diff mode, and that the rest of the editor acts on. Nil means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Run is work to do off the main loop, for the host or git: what Do gives goes to
// State.Take.
type Run struct{ Do func() Reply }

// Ask is a question to the person, answered with yes or no; what follows from the answer
// is given back.
type Ask struct {
	Prompt      msg.Msg
	Yes, No     msg.Msg
	OnYes, OnNo func() []Outcome
}

// Pick is the pull requests for the person to pick one from, in place of the line shown;
// what follows from row i being picked is given back.
type Pick struct {
	Rows   []gitdiff.PRRow
	OnPick func(i int) []Outcome
}

// Trust says that a pull request waits to be opened, which fetches it: git runs as the
// settings of the folder say, so whether the folder is trusted is asked first where that
// is not known. State.OpenWaiting goes on, whatever the answer.
type Trust struct{}

// Rewritten says that the checkout may have rewritten the files of the folder.
type Rewritten struct{}

// InDiff is what follows from diff mode in the rest of the editor.
type InDiff struct{ Out gitdiff.Outcome }

// InReview is what follows from the review in the rest of the editor.
type InReview struct{ Out review.Outcome }

// Notice is a line for the person, in place of the one shown. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

func (Run) isOutcome()       {}
func (Ask) isOutcome()       {}
func (Pick) isOutcome()      {}
func (Trust) isOutcome()     {}
func (Rewritten) isOutcome() {}
func (InDiff) isOutcome()    {}
func (InReview) isOutcome()  {}
func (Notice) isOutcome()    {}

func run(do func() Reply) []Outcome { return []Outcome{Run{Do: do}} }

func said(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

func failed(err error) []Outcome { return []Outcome{Notice{Msg: msg.Of(err), Bad: true}} }

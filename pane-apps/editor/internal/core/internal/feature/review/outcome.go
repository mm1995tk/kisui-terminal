package review

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
)

// Outcome is something that follows from what happened in the review and that
// the rest of the editor acts on. The state here talks to no host, opens no
// file, moves no focus and writes no status line: its methods change it and
// give back what is left to do, in order. Nil means nothing is.
//
// Load, SetViewed, Send, Reply and Resolve are for the host of the pull request
// PR, and run off the main loop. PR is the one that the review belongs to, also
// when diff mode has gone back to comparing with HEAD since.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Load is a read of the review: give what the host has, and how HEAD stands
// against the head commit, to State.Take as a Loaded with this Seq.
type Load struct {
	Seq int
	PR  *prdata.Info
}

// Reread says that the list of changes is to be read again: the head commit
// may have just arrived.
type Reread struct{}

// Composing says that the comment editor opened: what pops up over the text
// closes.
type Composing struct{}

// Pick is the threads for the person to pick one from: give the row picked to
// State.Picked.
type Pick struct {
	Title msg.Msg
	Rows  []Row
}

// Row is a thread in the list of Pick.
type Row struct {
	Label  msg.Msg
	Detail msg.Msg
	thread *prdata.Thread
}

// Goto is the place of a thread to open: the file Path, from the top of the
// repository, with the cursor on Line (1-based), or where it was when Line is 0
// (the thread is on no line that the file has).
type Goto struct {
	Path string
	Line int
}

// EditAsked says that the person asks to edit the comment of the card: give the lines that
// a suggestion in it starts from to State.EditCard.
type EditAsked struct{}

// ApplyAsked says that the person asks to put the suggestion of the card in the file: say
// whether the file still has those lines to State.ApplySuggestion.
type ApplyAsked struct{}

// SetViewed is a file to mark as viewed, or not viewed: give how it went to
// State.TakeViewed as a ViewedSet.
type SetViewed struct {
	PR     *prdata.Info
	Path   string
	Viewed bool
}

// Send is a review to send: give how it went (Sent, SentAs) to State.TakeSent.
type Send struct {
	PR      *prdata.Info
	Verdict Verdict
	Body    string
	Threads []*prdata.Thread // the comments written here that go with it
}

// Reply is a reply to send to the thread ID: give how it went to
// State.TakeSent.
type Reply struct {
	PR   *prdata.Info
	ID   string
	Body string
}

// Resolve is the thread ID to resolve, or to reopen when Resolve is false:
// give how it went to State.TakeSent.
type Resolve struct {
	PR      *prdata.Info
	ID      string
	Resolve bool
}

// Notice is a line for the person. Bad marks it as an error.
type Notice struct {
	Msg msg.Msg
	Bad bool
}

func (Load) isOutcome()       {}
func (Reread) isOutcome()     {}
func (Composing) isOutcome()  {}
func (Pick) isOutcome()       {}
func (Goto) isOutcome()       {}
func (Apply) isOutcome()      {}
func (EditAsked) isOutcome()  {}
func (ApplyAsked) isOutcome() {}
func (SetViewed) isOutcome()  {}
func (Send) isOutcome()       {}
func (Reply) isOutcome()      {}
func (Resolve) isOutcome()    {}
func (Notice) isOutcome()     {}

// said is the Notice of m, which is not an error.
func said(m msg.Msg) []Outcome { return []Outcome{Notice{Msg: m, Bad: false}} }

// refused is the Notice of something that was not done.
func refused(why msg.Msg) []Outcome { return []Outcome{Notice{Msg: why, Bad: true}} }

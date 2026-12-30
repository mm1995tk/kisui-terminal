package state

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
)

// Event is something that happened outside the input: a timer firing, later a
// language server's reply or a file changing. The core takes an Event and
// answers with Effects. Nothing here depends on bubbletea, so a front end that
// is not a terminal can feed the same Events.
//
//sumtype:decl
type Event interface{ isEvent() }

// WatchTick fires every watchInterval: open files are compared with the disk,
// the tree and the CHANGES list are refreshed.
type WatchTick struct{}

// AutoSaveDue fires when a tab has been idle for the auto-save delay. It is
// ignored if the buffer changed again before it fires.
type AutoSaveDue struct{ desk.SaveDue }

// HoldScrollTick is one frame of a held Ctrl+D / Ctrl+U scroll. seq tells the
// current chain of ticks from a stale one.
type HoldScrollTick struct{ Seq int }

// HoverDwell fires a moment after the pointer entered a cell. Seq tells it
// from a stale one.
type HoverDwell struct{ Seq int }

// CtlCall is a request that came in on the control socket. The caller waits
// for the answer, which the core hands back as a ReplyCtl Effect.
type CtlCall struct {
	Req   ctl.Request
	Reply chan<- CtlAnswer
}

func (CtlCall) isEvent() {}

// KeyReleased and ReleasesReported are the front end telling the App
// about itself. They are not Events: App.update takes them before HandleEvent
// would.

// KeyReleased is a key let go. Only a terminal that reports releases sends it.
type KeyReleased struct{ Key keys.Key }

// ReleasesReported says whether the terminal reports key releases.
type ReleasesReported struct{ On bool }

func (WatchTick) isEvent()      {}
func (AutoSaveDue) isEvent()    {}
func (HoldScrollTick) isEvent() {}
func (HoverDwell) isEvent()     {}

// The language servers' side. A reply carries what the request was made for
// (the file, a sequence number) so that a stale one can be dropped when it
// arrives, which lspui.State does.

// LspEventMsg is something a server sent on its own: a diagnostic, a message,
// an edit it wants applied, a document it wants shown.
type LspEventMsg lsp.Event

func (LspEventMsg) isEvent() {}

// lspReply is an Event that a language server's reply becomes (handleLSPReply).
//
//sumtype:decl
type lspReply interface {
	Event
	isLSPReply()
}

func (HoverMsg) isEvent()              {}
func (locationsMsg) isEvent()          {}
func (CompletionMsg) isEvent()         {}
func (signatureMsg) isEvent()          {}
func (workspaceEditMsg) isEvent()      {}
func (symbolsMsg) isEvent()            {}
func (symbolQueryMsg) isEvent()        {}
func (workspaceSymbolsMsg) isEvent()   {}
func (codeActionsMsg) isEvent()        {}
func (codeActionResolvedMsg) isEvent() {}
func (formatMsg) isEvent()             {}
func (lspErrMsg) isEvent()             {}
func (SemanticMsg) isEvent()           {}

func (HoverMsg) isLSPReply()              {}
func (locationsMsg) isLSPReply()          {}
func (CompletionMsg) isLSPReply()         {}
func (signatureMsg) isLSPReply()          {}
func (workspaceEditMsg) isLSPReply()      {}
func (symbolsMsg) isLSPReply()            {}
func (symbolQueryMsg) isLSPReply()        {}
func (workspaceSymbolsMsg) isLSPReply()   {}
func (codeActionsMsg) isLSPReply()        {}
func (codeActionResolvedMsg) isLSPReply() {}
func (formatMsg) isLSPReply()             {}
func (lspErrMsg) isLSPReply()             {}
func (SemanticMsg) isLSPReply()           {}

// Effect is what the core asks its front end to do.
//
//sumtype:decl
type Effect interface{ isEffect() }

// StartTimer asks for Fire to be delivered as an Event after After. Timers are
// never cancelled: the Event carries a sequence number or a buffer version,
// and a stale one is dropped when it arrives.
type StartTimer struct {
	After time.Duration
	Fire  Event
}

// RunLSP asks for Run to be called off the main loop with a context that ends
// after LspTimeout, and its Event (nil for none) to be delivered.
type RunLSP struct {
	Run func(ctx context.Context) Event
}

// WaitLSP asks for the next event a language server sends on its own to be
// delivered as an Event. It is asked again after each one.
type WaitLSP struct{ From <-chan lsp.Event }

// ReplyCtl hands the answer to a CtlCall back to the control socket. The
// channel is buffered, so carrying it out never blocks.
type ReplyCtl struct {
	To   chan<- CtlAnswer
	Resp CtlAnswer
}

// IDECall is a tool call from Claude Code over the IDE connection. The caller
// waits for the answer, which the core hands back as a ReplyIDE Effect. Most
// calls are answered at once; OpenDiff is answered when the user decides.
type IDECall struct {
	Tool  string
	Args  json.RawMessage
	Reply chan<- ide.Reply
}

// IDECancel withdraws a pending IDECall whose client went away.
type IDECancel struct{ Reply chan<- ide.Reply }

func (IDECall) isEvent()   {}
func (IDECancel) isEvent() {}

// ReplyIDE hands the answer to an IDECall back to the IDE connection. The
// channel is buffered, so carrying it out never blocks.
type ReplyIDE struct {
	To    chan<- ide.Reply
	Reply ide.Reply
}

// SearchTick fires a moment after a key typed into the search window. It is
// ignored if more was typed since.
type SearchTick struct{ typed search.Typed }

// SearchDone carries the result of one project search. It is ignored if a
// newer search was started since.
type SearchDone struct{ found search.Found }

func (SearchTick) isEvent() {}
func (SearchDone) isEvent() {}

// RunSearch asks for Run to be called off the main loop and its Event to be
// delivered. The search stops by itself once a newer one supersedes it.
type RunSearch struct{ Run func() Event }

func (StartTimer) isEffect() {}
func (ReplyCtl) isEffect()   {}
func (ReplyIDE) isEffect()   {}
func (RunLSP) isEffect()     {}
func (WaitLSP) isEffect()    {}
func (RunSearch) isEffect()  {}

// Run asks for Run to be called off the main loop and its Event (nil for none)
// to be delivered. It is the general form of RunSearch, for the work
// behind the diff and review screens, the formatters and the preview.
type Run struct{ Run func() Event }

func (Run) isEffect() {}

// async is a Run of fn.
func async(fn func() Event) []Effect { return []Effect{Run{Run: fn}} }

// Batch joins Effect lists into one. It is the counterpart of tea.Batch for
// code that returns Effects.
func Batch(lists ...[]Effect) []Effect { return slices.Concat(lists...) }

// The work that used to travel as a tea.Msg: what the diff and review screens,
// the formatters, the highlighter and the preview send back from their Run.
func (ChangesLoadedMsg) isEvent() {}
func (PrFoundMsg) isEvent()       {}
func (branchPRsMsg) isEvent()     {}
func (PrCheckedOutMsg) isEvent()  {}
func (prPulledMsg) isEvent()      {}
func (prListMsg) isEvent()        {}
func (prReviewMsg) isEvent()      {}
func (viewedMsg) isEvent()        {}
func (reviewSentMsg) isEvent()    {}
func (FormatterDoneMsg) isEvent() {}
func (HighlightMsg) isEvent()     {}
func (MermaidStartMsg) isEvent()  {}
func (MermaidDoneMsg) isEvent()   {}
func (MdImageDoneMsg) isEvent()   {}
func (OpenURLResult) isEvent()    {}

// HandleEvent is the core's entry for Events: it takes one and answers with the
// Effects to carry out. The front end calls it from its update loop.
func (a *State) HandleEvent(ev Event) []Effect {
	switch ev := ev.(type) {
	case AutoSaveDue:
		return a.handleAutoSave(ev)
	case WatchTick:
		return a.handleWatch()
	case HoldScrollTick:
		return a.edited(a.Cur(), a.editKeys.Tick(ev.Seq))
	case HoverDwell:
		return a.HoverDwell(ev)
	case SearchTick:
		return a.searched(a.search.Settled(ev.typed))
	case PointFade:
		a.agent.Point().Faded(ev.seq)
		return nil
	case TitleCopiedFade:
		a.copied.faded(ev)
		return nil
	case HoverCopiedFade:
		a.lspUI.Hover().CopiedFaded(ev.copied)
		return nil
	case MarksSaved:
		return a.agentDid(a.marks().Saved(ev.MarksWrite))
	case SearchDone:
		a.search.Take(ev.found)
		return nil
	case CtlCall:
		return a.handleCtl(ev)
	case IDECall:
		return a.handleIDE(ev)
	case IDECancel:
		a.cancelProposal(ev.Reply)
		return nil
	case ChangesLoadedMsg:
		a.ApplyChanges(ev)
		return nil
	case HighlightMsg:
		ev.H.Apply(syntax.Lexed(ev))
		return nil
	case MermaidStartMsg:
		return a.HandleMermaidStart(ev)
	case MermaidDoneMsg:
		a.HandleMermaidDone(ev)
		return nil
	case MdImageDoneMsg:
		return a.HandleMDImageDone(ev)
	case FormatterDoneMsg:
		return a.handleFormatterDone(ev)
	case OpenURLResult:
		return a.handleOpenURLResult(ev)
	case PrFoundMsg:
		return a.HandlePRFound(ev)
	case branchPRsMsg:
		return a.diffDid(a.desk.Diff().TakeBranchPRs(gitdiff.BranchPRs(ev)))
	case PrCheckedOutMsg:
		return a.HandlePRCheckedOut(ev)
	case prPulledMsg:
		return a.handlePRPulled(ev)
	case prReviewMsg:
		return a.reviewed(a.review.Take(review.Loaded(ev), a.desk.Diff().ShownPR()))
	case viewedMsg:
		return a.reviewed(a.review.TakeViewed(review.ViewedSet(ev), a.desk.Diff().ShownPR()))
	case reviewSentMsg:
		return a.reviewed(a.review.TakeSent(review.Sent(ev), a.desk.Diff().ShownPR()))
	case prListMsg:
		return a.diffDid(a.desk.Diff().TakePRs(gitdiff.PRList(ev)))
	case LspEventMsg:
		// Ask for the next one first, so none waits while this is handled.
		return append([]Effect{WaitLSP{From: a.LspEvents()}}, a.handleLSPEvent(lsp.Event(ev))...)
	case HoverMsg, locationsMsg, CompletionMsg, signatureMsg, workspaceEditMsg,
		symbolsMsg, symbolQueryMsg, workspaceSymbolsMsg, codeActionsMsg,
		codeActionResolvedMsg, formatMsg, lspErrMsg, SemanticMsg:
		return a.handleLSPReply(ev.(lspReply))
	}
	return nil
}

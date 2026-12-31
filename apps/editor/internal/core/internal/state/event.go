package state

import (
	"context"
	"slices"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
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
	Reply chan<- agentlink.Answer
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

// LspEventMsg is something a language server sent on its own: a diagnostic, a message,
// an edit it wants applied, a document it wants shown.
type LspEventMsg lsp.Event

// LSPReply is what a language server answered to a RunLSP.
type LSPReply struct{ Reply language.Reply }

// symbolsSettled fires a moment after an edit of the input of the project's
// symbols.
type symbolsSettled struct{ typed lspui.SymbolsTyped }

// PullReply is what came of a Run of comparing with a pull request.
type PullReply struct{ Reply pullreq.Reply }

// AgentReply is what came of something to do for an agent off the main loop, or later.
type AgentReply struct{ Reply agentlink.Reply }

func (AgentReply) isEvent()     {}
func (PullReply) isEvent()      {}
func (LspEventMsg) isEvent()    {}
func (LSPReply) isEvent()       {}
func (symbolsSettled) isEvent() {}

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
	To   chan<- agentlink.Answer
	Resp agentlink.Answer
}

// IDECall is a tool call from Claude Code over the IDE connection. The caller
// waits for the answer, which the core hands back as a ReplyIDE Effect. Most
// calls are answered at once; OpenDiff is answered when the user decides.
type IDECall agentlink.Call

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
func (HighlightMsg) isEvent()    {}
func (MermaidStartMsg) isEvent() {}
func (MermaidDoneMsg) isEvent()  {}
func (MdImageDoneMsg) isEvent()  {}
func (OpenURLResult) isEvent()   {}
func (ClipboardRead) isEvent()   {}

// HandleEvent is the core's entry for Events: it takes one and answers with the
// Effects to carry out. The front end calls it from its update loop.
func (a *State) HandleEvent(ev Event) []Effect {
	switch ev := ev.(type) {
	case AutoSaveDue:
		return a.saves().Due(ev)
	case WatchTick:
		return a.handleWatch()
	case HoldScrollTick:
		return a.edited(a.desk.Cur(), a.editKeys.Tick(ev.Seq))
	case HoverDwell:
		return a.TextPointer().Dwell(ev)
	case SearchTick:
		return a.SearchWindow().did(a.search.Settled(ev.typed))
	case TitleCopiedFade:
		a.copied.faded(ev)
		return nil
	case HoverCopiedFade:
		a.lang.Popups().Hover().CopiedFaded(ev.copied)
		return nil
	case AgentReply:
		return a.Agents().did(a.link.Take(ev.Reply))
	case SearchDone:
		a.search.Take(ev.found)
		return nil
	case CtlCall:
		return a.handleCtl(ev)
	case IDECall:
		return a.Agents().did(a.link.TakeCall(&a.desk, &a.lang, agentlink.Call(ev)))
	case IDECancel:
		a.link.Withdraw(ev.Reply)
		return nil
	case HighlightMsg:
		ev.H.Apply(syntax.Lexed(ev))
		return nil
	case MermaidStartMsg:
		return a.Preview().StartDiagram(ev)
	case MermaidDoneMsg:
		a.Preview().DiagramDone(ev)
		return nil
	case MdImageDoneMsg:
		return a.Preview().ImageDone(ev)
	case OpenURLResult:
		a.webPages().tried(ev)
		return nil
	case ClipboardRead:
		return a.clipboardRead(ev)
	case PullReply:
		return a.comparing().pullDid(a.pulls.Take(&a.desk, ev.Reply))
	case LspEventMsg:
		// Ask for the next one first, so none waits while this is handled.
		return append([]Effect{WaitLSP{From: a.lang.Events()}}, a.language().did(a.lang.TakeEvent(lsp.Event(ev), a.desk.All()))...)
	case LSPReply:
		return a.language().did(a.lang.Take(ev.Reply, &a.desk, a.editKeys.Mode() == editkeys.Insert))
	case symbolsSettled:
		if a.pal.Live() {
			return a.language().popupsDid(a.lang.Popups().Symbols().Settled(ev.typed))
		}
	}
	return nil
}

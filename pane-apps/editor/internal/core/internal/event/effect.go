package event

import (
	"context"
	"slices"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
)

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

// ReplyIDE hands the answer to an IDECall back to the IDE connection. The
// channel is buffered, so carrying it out never blocks.
type ReplyIDE struct {
	To    chan<- ide.Reply
	Reply ide.Reply
}

// RunSearch asks for Run to be called off the main loop and its Event to be
// delivered. The search stops by itself once a newer one supersedes it.
type RunSearch struct{ Run func() Event }

// Run asks for Run to be called off the main loop and its Event (nil for none)
// to be delivered. It is the general form of RunSearch, for the work
// behind the diff and review screens, the formatters and the preview.
type Run struct{ Run func() Event }

func (StartTimer) isEffect() {}
func (ReplyCtl) isEffect()   {}
func (ReplyIDE) isEffect()   {}
func (RunLSP) isEffect()     {}
func (WaitLSP) isEffect()    {}
func (RunSearch) isEffect()  {}
func (Run) isEffect()        {}

// Async is a Run of fn.
func Async(fn func() Event) []Effect { return []Effect{Run{Run: fn}} }

// Batch joins Effect lists into one. It is the counterpart of tea.Batch for
// code that returns Effects.
func Batch(lists ...[]Effect) []Effect { return slices.Concat(lists...) }

// LspTimeout is how long a RunLSP may take.
const LspTimeout = 10 * time.Second

// AskServers has the language servers asked what is in asks.
func AskServers(asks []language.Ask) []Effect {
	var effs []Effect
	for _, o := range asks {
		effs = append(effs, RunLSP{Run: func(ctx context.Context) Event {
			if r := o.Run(ctx); r != nil {
				return LSPReply{Reply: r}
			}
			return nil
		}})
	}
	return effs
}

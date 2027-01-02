package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
)

// HandleEvent is the core's entry for Events: it takes one and answers with the
// Effects to carry out. The front end calls it from its update loop.
func (a *State) HandleEvent(ev event.Event) []event.Effect {
	switch ev := ev.(type) {
	case event.AutoSaveDue:
		return a.saves().Due(ev)
	case event.WatchTick:
		return a.handleWatch()
	case event.HoldScrollTick:
		return a.edited(a.desk.Cur(), a.editKeys.Tick(ev.Seq))
	case event.HoverDwell:
		return a.TextPointer().Dwell(ev)
	case event.SearchTick:
		return a.SearchWindow().Did(a.search.Settled(ev.Typed))
	case event.TitleCopiedFade:
		a.copied.Faded(ev)
		return nil
	case event.HoverCopiedFade:
		a.lang.Popups().Hover().CopiedFaded(ev.Copied)
		return nil
	case event.AgentReply:
		return a.Agents().Did(a.link.Take(ev.Reply))
	case event.SearchDone:
		a.search.Take(ev.Found)
		return nil
	case event.CtlCall:
		return a.handleCtl(ev)
	case event.IDECall:
		return a.Agents().Did(a.link.TakeCall(&a.desk, &a.lang, agentlink.Call(ev)))
	case event.IDECancel:
		a.link.Withdraw(ev.Reply)
		return nil
	case event.HighlightMsg:
		ev.H.Apply(syntax.Lexed(ev))
		return nil
	case event.MermaidStartMsg:
		return a.PreviewMedia().StartDiagram(ev)
	case event.MermaidDoneMsg:
		a.PreviewMedia().DiagramDone(ev)
		return nil
	case event.MdImageDoneMsg:
		return a.PreviewMedia().ImageDone(ev)
	case event.OpenURLResult:
		a.webPages().Tried(ev)
		return nil
	case event.ClipboardRead:
		return a.clipboardRead(ev)
	case event.PullReply:
		return a.comparing().PullDid(a.pulls.Take(&a.desk, ev.Reply))
	case event.LspEventMsg:
		// Ask for the next one first, so none waits while this is handled.
		return append([]event.Effect{event.WaitLSP{From: a.lang.Events()}}, a.language().Did(a.lang.TakeEvent(lsp.Event(ev), a.desk.All()))...)
	case event.LSPReply:
		return a.language().Did(a.lang.Take(ev.Reply, &a.desk, a.editKeys.Mode() == editkeys.Insert))
	case event.SymbolsSettled:
		if a.pal.Live() {
			return a.language().PopupsDid(a.lang.Popups().Symbols().Settled(ev.Typed))
		}
	}
	return nil
}

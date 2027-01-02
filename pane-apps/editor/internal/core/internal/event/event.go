package event

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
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

// HoldScrollTick is one frame of a held Ctrl+D / Ctrl+U scroll. Seq tells the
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

// LspEventMsg is something a language server sent on its own: a diagnostic, a message,
// an edit it wants applied, a document it wants shown.
type LspEventMsg lsp.Event

// LSPReply is what a language server answered to a RunLSP.
type LSPReply struct{ Reply language.Reply }

// SymbolsSettled fires a moment after an edit of the input of the project's
// symbols.
type SymbolsSettled struct{ Typed lspui.SymbolsTyped }

// PullReply is what came of a Run of comparing with a pull request.
type PullReply struct{ Reply pullreq.Reply }

// AgentReply is what came of something to do for an agent off the main loop, or later.
type AgentReply struct{ Reply agentlink.Reply }

// IDECall is a tool call from Claude Code over the IDE connection. The caller
// waits for the answer, which the core hands back as a ReplyIDE Effect. Most
// calls are answered at once; OpenDiff is answered when the user decides.
type IDECall agentlink.Call

// IDECancel withdraws a pending IDECall whose client went away.
type IDECancel struct{ Reply chan<- ide.Reply }

// SearchTick fires a moment after a key typed into the search window. It is
// ignored if more was typed since.
type SearchTick struct{ Typed search.Typed }

// SearchDone carries the result of one project search. It is ignored if a
// newer search was started since.
type SearchDone struct{ Found search.Found }

// HighlightMsg is a finished lexing of a tab's text.
type HighlightMsg syntax.Lexed

// TitleCopiedFade puts the copy icon of copy seq back when it is still the
// one shown.
type TitleCopiedFade struct{ Seq int }

// HoverCopiedFade puts the copy icon of a copy back when it is still the one
// shown.
type HoverCopiedFade struct{ Copied lspui.Copied }

// URLToOpen is a URL the core asks the UI to open (the Port's OpenURL).
// CopyIfNot says that it is copied when it does not open.
type URLToOpen struct {
	URL       string
	CopyIfNot bool
}

// OpenURLResult is what a UI that tried to open a URL (the Port's OpenURL)
// tells the core afterwards: the URL as it was asked, and how it went. Err is
// nil when it opened.
type OpenURLResult struct {
	Asked URLToOpen
	Err   error
}

// RemoteSessionError is the Err of an OpenURLResult when the UI did not try: the
// editor runs over SSH, where a browser opened here would not appear on the
// user's screen.
type RemoteSessionError struct{}

var _ error = *new(RemoteSessionError)

func (RemoteSessionError) Error() string { return "remote session" }

// ClipboardRead is what a UI answers a ReadClipboard with: the N it was asked with, and
// the text on the clipboard, or why it cannot be read.
type ClipboardRead struct {
	N    int
	Text string
	Err  error
}

// NoClipboardError is the Err of a ClipboardRead when there is nothing to read the
// clipboard with, or no answer came.
type NoClipboardError struct{}

var _ error = *new(NoClipboardError)

func (NoClipboardError) Error() string { return "no clipboard" }

// MermaidStartMsg fires when a mermaid diagram has been in a document for a
// moment: it is time to draw it.
type MermaidStartMsg markdown.Diagram

// MermaidDoneMsg is a drawn mermaid diagram, or Err.
type MermaidDoneMsg markdown.DiagramDone

// MdImageDoneMsg is an image of the Markdown preview, loaded from Path.
type MdImageDoneMsg markdown.ImageDone

func (TitleCopiedFade) isEvent() {}
func (CtlCall) isEvent()         {}
func (WatchTick) isEvent()       {}
func (AutoSaveDue) isEvent()     {}
func (HoldScrollTick) isEvent()  {}
func (HoverDwell) isEvent()      {}
func (AgentReply) isEvent()      {}
func (PullReply) isEvent()       {}
func (LspEventMsg) isEvent()     {}
func (LSPReply) isEvent()        {}
func (SymbolsSettled) isEvent()  {}
func (IDECall) isEvent()         {}
func (IDECancel) isEvent()       {}
func (SearchTick) isEvent()      {}
func (SearchDone) isEvent()      {}
func (HighlightMsg) isEvent()    {}
func (MermaidStartMsg) isEvent() {}
func (MermaidDoneMsg) isEvent()  {}
func (MdImageDoneMsg) isEvent()  {}
func (OpenURLResult) isEvent()   {}
func (ClipboardRead) isEvent()   {}
func (HoverCopiedFade) isEvent() {}

// ---- what a UI tells about itself ----

// KeyReleased, ReleasesReported and RestartReported are the UI telling the core about itself.
// They are not Events: State.Update takes them.

// KeyReleased is a key let go. Only a terminal that reports releases sends it.
type KeyReleased struct{ Key keys.Key }

// ReleasesReported says whether the terminal reports key releases.
type ReleasesReported struct{ On bool }

// RestartReported says whether the UI can start the editor again. As
// ReleasesReported, it is the front end telling about itself.
type RestartReported struct{ On bool }

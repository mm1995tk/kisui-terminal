// Package coretest hands the tests of the packages above core (tui) what
// they need of internal/core/internal, which Go does not let them import, and core has
// no public name for. Only test files may import it (a test in core checks it).
package coretest

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
)

// SyncWith is how the local HEAD of root stands against commit oid
// (prdata.SyncWith).
func SyncWith(root, oid string) prdata.Sync { return prdata.SyncWith(root, oid) }

// RenderMarkdown lays src out for a pane w columns wide, with code colored as
// the editor colors it (markdown.Render).
func RenderMarkdown(src string, w int, o core.MdOpts) core.MdDoc {
	return markdown.Render(src, w, o)
}

// PlainLine is row no of a text that is only read: spans and nothing beside them
// (textline.Plain).
func PlainLine(no int, spans []core.Span) core.PaneLine { return textline.Plain(no, spans) }

// Parts is what Inside gives.
type Parts = state.Parts

// Question is a question answered with y or n on the status line.
type Question = ops.Question

// Inside is the parts of c, which the UIs do not see: a test puts the editor into a
// state with them, and looks at what an operation of the UI did.
func Inside(c *core.State) Parts { return state.PartsOf(c) }

// SetConfig puts cfg in the place of the configuration c has read.
func SetConfig(c *core.State, cfg *core.Config) { state.SetParts(c, cfg, nil) }

// SetTree puts t in the place of the file tree of c.
func SetTree(c *core.State, t *explorer.Tree) { state.SetParts(c, nil, t) }

// KeptDiff is the diff view that t keeps, which drawing uses, or nil.
func KeptDiff(t *core.Tab) *core.DiffView { return desk.KeptDiff(t) }

// ForgetDiff drops it, so that it is made again.
func ForgetDiff(t *core.Tab) { desk.ForgetDiff(t) }

// DiffParts is the parts of the diff mode g of an editor.
func DiffParts(g *gitdiff.State) gitdiff.Parts { return gitdiff.PartsForTest(g) }

// PreviewParts is the parts of what the previews s of an editor share.
func PreviewParts(s *markdown.State) markdown.Parts { return markdown.PartsForTest(s) }

// HoverParts is the parts of the hover popup of s.
func HoverParts(s *lspui.State) lspui.HoverParts { return lspui.HoverPartsForTest(s) }

// Hovered is the answer text to a hover asked for at the cursor of b.
func Hovered(text string, b *core.Buffer) core.Event {
	return event.LSPReply{Reply: language.Hover{Text: text, Mouse: nil, Cursor: lspui.AtCursor(b)}}
}

// HoveredAt is the answer text to a hover the pointer asked for in b with its dwell seq.
func HoveredAt(text string, b *core.Buffer, seq int) core.Event {
	mouse := lspui.MouseHover{Buf: b, Seq: seq}
	return event.LSPReply{Reply: language.Hover{Text: text, Mouse: &mouse, Cursor: lspui.AtCursor(nil)}}
}

// Completed is the answer items to a completion of the word that begins at start of b.
func Completed(b *core.Buffer, start core.Pos, items []core.CompletionItem) core.Event {
	return event.LSPReply{Reply: language.Completion{Buf: b, Start: start, Items: items}}
}

// LexTabs starts lexing the texts of c whose colors are behind, as it does itself after
// every event.
func LexTabs(c *core.State) []core.Effect { return state.LexTabs(Inside(c).Desk) }

// PullParts is the parts of what an editor knows of pull requests.
func PullParts(s *pullreq.State) pullreq.Parts { return pullreq.PartsForTest(s) }

// ReviewParts is the parts of the review s of a pull request.
func ReviewParts(s *review.State) review.Parts { return review.PartsForTest(s) }

// PRFound is a pull request that was looked up at the host.
type PRFound = pullreq.Found

// PullReplied is what came of something asked about a pull request, r.
func PullReplied(r pullreq.Reply) core.Event { return event.PullReply{Reply: r} }

// ReadChanges reads the changes of base (or of the pull request pr) against right into the
// diff mode of c, as it does itself off the main loop.
func ReadChanges(c *core.State, base, right string, pr *prdata.Info) {
	in := Inside(c)
	c.HandleEvent(PullReplied(pullreq.Changes(gitdiff.Load(in.Desk.Diff().Gen(), *in.Root, base, right, pr))))
}

// SpaceMode runs Space and then keys in c: SpaceMode(c, "g", "p") is Space g p.
func SpaceMode(c *core.State, keys ...string) []core.Effect { return state.SpaceMode(c, keys...) }

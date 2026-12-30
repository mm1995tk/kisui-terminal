// Package coretest hands the tests of the packages above core (ui/tui) what
// they need of internal/core/internal, which Go does not let them import, and core has
// no public name for. Only test files may import it (a test in core checks it).
package coretest

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/state"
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
type Question = state.Question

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

// Package coretest hands the tests of the packages above core (ui/tui) what
// they need of internal/core/internal, which Go does not let them import, and core has
// no public name for. Only test files may import it (a test in core checks it).
package coretest

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/editor"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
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
type Parts = editor.Parts

// Inside is the parts of c, which the UIs do not see: a test puts the editor into a
// state with them, and looks at what an operation of the UI did.
func Inside(c *core.State) Parts { return editor.PartsOf(c) }

// SetConfig puts cfg in the place of the configuration c has read.
func SetConfig(c *core.State, cfg *core.Config) { editor.SetParts(c, cfg, nil) }

// SetTree puts t in the place of the file tree of c.
func SetTree(c *core.State, t *explorer.Tree) { editor.SetParts(c, nil, t) }

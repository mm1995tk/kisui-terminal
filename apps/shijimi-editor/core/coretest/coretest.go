// Package coretest hands the tests of the packages above core (ui/tui) what
// they need of core/internal, which Go does not let them import, and core has
// no public name for. Only test files may import it (a test in core checks it).
package coretest

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/markdown"
)

// SyncWith is how the local HEAD of root stands against commit oid
// (prdata.SyncWith).
func SyncWith(root, oid string) prdata.Sync { return prdata.SyncWith(root, oid) }

// RenderMarkdown lays src out for a pane w columns wide, with code colored as
// the editor colors it (markdown.Render).
func RenderMarkdown(src string, w int, o core.MdOpts) core.MdDoc {
	return markdown.Render(src, w, o)
}

package arranging

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// BufferPicker lists the open tabs, and shows the one that is picked.
type BufferPicker struct {
	desk  *desk.State
	files stage.Files
	pal   *ops.Palette
	root  string // the folder that a path is told from
}

// NewBufferPicker is the list of the tabs of d, whose paths are told from root.
func NewBufferPicker(d *desk.State, files stage.Files, pal *ops.Palette, root string) BufferPicker {
	return BufferPicker{desk: d, files: files, pal: pal, root: root}
}

// Pick lists open tabs (Helix "Space b"), the one seen last first and the
// current one at the end, so that Enter goes back to the file before.
func (x BufferPicker) Pick() []event.Effect {
	tabs := x.desk.Recent()
	items := make([]palette.Item, len(tabs))
	for i, t := range tabs {
		label := t.Title()
		if t.Dirty() {
			label += " ●"
		}
		items[i] = palette.Item{
			Label:  msg.S(label),
			Detail: msg.S(x.rel(t)),
			About:  x.about(t),
		}
	}
	return x.pal.Pick(msg.T(dict.Dict.EditingBuffers), items, func(i int) []event.Effect {
		x.files.GoToTab(tabs[i])
		return nil
	})
}

// rel is the path of t from the root, as it is shown.
func (x BufferPicker) rel(t *desk.Tab) string {
	return cells.Visible(paths.RelTo(x.root, t.Path()))
}

// about is what the row of t is about.
func (x BufferPicker) about(t *desk.Tab) *view.About {
	if t.Path() == "" {
		return nil
	}
	rel := x.rel(t)
	dir := filepath.Dir(rel)
	if dir == "." {
		dir = ""
	}
	return view.AboutFile(rel, dir)
}

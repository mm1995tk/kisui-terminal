package searching

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// SearchView is how the window of the project search (search.Panel) is drawn: where its parts
// are, the text around the line that is picked, and its keys.
type SearchView struct {
	panel *search.Panel
	desk  *desk.State // a text that is open is shown as it is now, not as it is on disk
	sizes frame.Sizes
	root  string // the folder that is searched
}

// NewSearchView is how panel is drawn on a screen of sizes.
func NewSearchView(panel *search.Panel, desk *desk.State, sizes frame.Sizes, root string) SearchView {
	return SearchView{panel: panel, desk: desk, sizes: sizes, root: root}
}

// Geom is where the parts of the search window are on screen.
func (v SearchView) Geom() search.Geom {
	return search.GeomOn(v.sizes.ScreenW, v.sizes.ScreenH)
}

// Fit brings the window, while it is open, up to date for the frame about
// to be drawn, and reads the file its preview is missing: from the open buffer
// if there is one.
func (v SearchView) Fit() {
	if !v.panel.Open() {
		return
	}
	v.panel.Fit(v.Geom())
	path, ok := v.panel.Unread()
	if !ok {
		return
	}
	if t := v.desk.TextAt(path); t != nil {
		v.panel.SetView(path, t.Buf.Lines, t.Syntax().Colors(t.Buf))
		return
	}
	b, err := buffer.Open(path)
	if err != nil {
		v.panel.SetView(path, nil, nil)
		return
	}
	v.panel.SetView(path, b.Lines, syntax.Now(path, b))
}

// Foot is the keys of the window usable now, in the order of its foot, without those of
// the conditions (shape.ToggleKeys).
func (v SearchView) Foot() []shape.KeyItem {
	var out []shape.KeyItem
	for _, it := range shape.KeyItems(search.Keys.Items(v.panel)) {
		if !shape.SwitchesSearch(it.Key) {
			out = append(out, it)
		}
	}
	return out
}

// Shown is what the search window is drawn from.
func (v SearchView) Shown() shape.SearchIn {
	s := v.panel
	return shape.SearchIn{
		Panel: s, Root: v.root, Rows: v.Geom().BodyH, Keys: v.Foot(),
		Toggles: shape.ToggleKeys(search.Keys.All(), s.CaseSens(), s.Word(), s.Regex(), s.KeepCase()),
	}
}

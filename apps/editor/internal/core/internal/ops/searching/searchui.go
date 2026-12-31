package searching

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/match"
)

// SearchWindow searches the project with its window, and shows and replaces what is found.
type SearchWindow struct {
	panel    *search.Panel
	desk     *desk.State // the open texts are searched as they are now, not as they are on disk
	files    stage.Files
	keys     *editkeys.State // n and N go on with what was looked for
	edits    stage.Edits
	status   *statusline.State
	sizes    frame.Sizes
	root     string          // the folder that is searched
	single   bool            // single-file mode, which has no project
	defaults settings.Search // the globs that a search begins with
}

// NewSearchWindow is the project search with the files it is about.
func NewSearchWindow(
	panel *search.Panel, desk *desk.State, files stage.Files, keys *editkeys.State, edits stage.Edits,
	status *statusline.State, sizes frame.Sizes, root string, single bool, defaults settings.Search,
) SearchWindow {
	return SearchWindow{
		panel: panel, desk: desk, files: files, keys: keys, edits: edits, status: status, sizes: sizes,
		root: root, single: single, defaults: defaults,
	}
}

// Did does what the outcomes of the search window ask of the editor.
func (x SearchWindow) Did(outcomes []search.Outcome) []event.Effect {
	var effs []event.Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case search.Typed:
			effs = append(effs, event.StartTimer{After: o.After, Fire: event.SearchTick{Typed: o}})
		case search.Wanted:
			root, open := x.root, x.desk.Texts()
			effs = append(effs, event.RunSearch{Run: func() event.Event { return event.SearchDone{Found: o.Run(root, open)} }})
		case search.Chosen:
			x.showChosen(o)
		case search.Replace:
			if x.edits.RefusedByTour() {
				continue
			}
			effs = append(effs, x.Did(x.panel.Replaced(o, x.edits.Replace(o.Files)))...)
		case search.Notice:
			x.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// showChosen shows a line that was found in the editor.
func (x SearchWindow) showChosen(c search.Chosen) {
	x.files.GoTo(c.Path, func(t *desk.Tab) {
		t.Buf.GotoLine(c.Hit.Row + 1)
		h := c.Hit // the file may have changed since it was found
		h.Row, h.End = t.Buf.Cur.Row, min(h.End, len(t.Buf.Lines[t.Buf.Cur.Row]))
		h.Start = min(h.Start, h.End)
		x.keys.Reach(t.Buf, h)
		x.keys.SearchFor(match.New(c.Cond), false)
		x.status.About(t.Buf.Doc, x.keys.Found(t.Buf).Msg)
		x.desk.Follow()
	})
}

// Open shows the window with the conditions of the last use.
func (x SearchWindow) Open(field int) []event.Effect {
	if x.single {
		return nil
	}
	return x.Did(x.panel.Show(field))
}

// OpenArgs opens the window for the arguments of `:grep` or (replace)
// `:replace`.
func (x SearchWindow) OpenArgs(arg string, replace bool) []event.Effect {
	if x.single {
		return nil
	}
	return x.Did(x.panel.ShowArgs(arg, replace, x.defaults))
}

// Take takes a key or a paste while the window is open: a key of its table (search.Keys),
// or what is typed into the focused field.
func (x SearchWindow) Take(in keys.Event) []event.Effect {
	if k, ok := in.(keys.Key); ok {
		if outs, handled := search.Keys.Run(x.panel, k.String()); handled {
			return x.Did(outs)
		}
	}
	return x.Did(x.panel.Input(in))
}

// Geom is where the parts of the search window are on screen.
func (x SearchWindow) Geom() search.Geom {
	return search.GeomOn(x.sizes.ScreenW, x.sizes.ScreenH)
}

// Fit brings the window, while it is open, up to date for the frame about
// to be drawn, and reads the file its preview is missing: from the open buffer
// if there is one.
func (x SearchWindow) Fit() {
	if !x.panel.Open() {
		return
	}
	x.panel.Fit(x.Geom())
	path, ok := x.panel.Unread()
	if !ok {
		return
	}
	if t := x.desk.TextAt(path); t != nil {
		x.panel.SetView(path, t.Buf.Lines, t.Syntax().Colors(t.Buf))
		return
	}
	b, err := buffer.Open(path)
	if err != nil {
		x.panel.SetView(path, nil, nil)
		return
	}
	x.panel.SetView(path, b.Lines, syntax.Now(path, b))
}

// The places of the lists of the search window among the lists of its body.
const (
	searchTogglesAt = 0
	searchHitsAt    = 1
)

// Press is a press on the item row of the list at list of the window.
func (x SearchWindow) Press(list, row int) []event.Effect {
	s := x.panel
	if !s.Open() {
		return nil
	}
	switch list {
	case searchTogglesAt: // in the order of toggleRows
		toggles := []func() []search.Outcome{s.ToggleCase, s.ToggleWord, s.ToggleRegex, s.ToggleKeepCase}
		if row >= 0 && row < len(toggles) {
			return x.Did(toggles[row]())
		}
	case searchHitsAt:
		return x.Did(s.Press(row))
	}
	return nil
}

// Foot is the keys of the window usable now, in the order of its foot, without those of
// the conditions (shape.ToggleKeys).
func (x SearchWindow) Foot() []shape.KeyItem {
	var out []shape.KeyItem
	for _, it := range shape.KeyItems(search.Keys.Items(x.panel)) {
		if !shape.SwitchesSearch(it.Key) {
			out = append(out, it)
		}
	}
	return out
}

// Shown is what the search window is drawn from.
func (x SearchWindow) Shown() shape.SearchIn {
	s := x.panel
	return shape.SearchIn{
		Panel: s, Root: x.root, Rows: x.Geom().BodyH, Keys: x.Foot(),
		Toggles: shape.ToggleKeys(search.Keys.All(), s.CaseSens(), s.Word(), s.Regex(), s.KeepCase()),
	}
}

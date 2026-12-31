package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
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

// The project search window (internal/core/internal/feature/search) in the editor: what
// it is told, and what the editor does about what happened in it.

// SearchWindow searches the project with its window, and shows and replaces what is found.
type SearchWindow struct {
	Panel    *search.Panel
	Desk     *desk.State // the open texts are searched as they are now, not as they are on disk
	Files    stage.Files
	Keys     *editkeys.State // n and N go on with what was looked for
	Edits    Edits
	Status   *statusline.State
	Sizes    frame.Sizes
	Root     string          // the folder that is searched
	Single   bool            // single-file mode, which has no project
	Defaults settings.Search // the globs that a search begins with
}

// SearchWindow is the project search with the files it is about.
func (a *State) SearchWindow() SearchWindow {
	return SearchWindow{
		Panel:    a.search,
		Desk:     &a.desk,
		Files:    a.files(),
		Keys:     &a.editKeys,
		Edits:    a.edits(),
		Status:   &a.status,
		Sizes:    a.regions.Sizes(),
		Root:     a.root,
		Single:   a.single,
		Defaults: a.settings.cfg.Search,
	}
}

// did does what the outcomes of the search window ask of the editor.
func (x SearchWindow) did(outcomes []search.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case search.Typed:
			effs = append(effs, StartTimer{After: o.After, Fire: SearchTick{typed: o}})
		case search.Wanted:
			root, open := x.Root, x.Desk.Texts()
			effs = append(effs, RunSearch{Run: func() Event { return SearchDone{found: o.Run(root, open)} }})
		case search.Chosen:
			x.showChosen(o)
		case search.Replace:
			if x.Edits.refusedByTour() {
				continue
			}
			effs = append(effs, x.did(x.Panel.Replaced(o, x.Edits.replace(o.Files)))...)
		case search.Notice:
			x.Status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// showChosen shows a line that was found in the editor.
func (x SearchWindow) showChosen(c search.Chosen) {
	x.Files.GoTo(c.Path, func(t *desk.Tab) {
		t.Buf.GotoLine(c.Hit.Row + 1)
		h := c.Hit // the file may have changed since it was found
		h.Row, h.End = t.Buf.Cur.Row, min(h.End, len(t.Buf.Lines[t.Buf.Cur.Row]))
		h.Start = min(h.Start, h.End)
		x.Keys.Reach(t.Buf, h)
		x.Keys.SearchFor(match.New(c.Cond), false)
		x.Status.About(t.Buf.Doc, x.Keys.Found(t.Buf).Msg)
		x.Desk.Follow()
	})
}

// Open shows the window with the conditions of the last use.
func (x SearchWindow) Open(field int) []Effect {
	if x.Single {
		return nil
	}
	return x.did(x.Panel.Show(field))
}

// OpenArgs opens the window for the arguments of `:grep` or (replace)
// `:replace`.
func (x SearchWindow) OpenArgs(arg string, replace bool) []Effect {
	if x.Single {
		return nil
	}
	return x.did(x.Panel.ShowArgs(arg, replace, x.Defaults))
}

// Take takes a key or a paste while the window is open: a key of its table (search.Keys),
// or what is typed into the focused field. in is as a one-line field takes it (Pasting.field).
func (x SearchWindow) Take(in keys.Event) []Effect {
	if k, ok := in.(keys.Key); ok {
		if outs, handled := search.Keys.Run(x.Panel, k.String()); handled {
			return x.did(outs)
		}
	}
	return x.did(x.Panel.Input(in))
}

// geom is where the parts of the search window are on screen.
func (x SearchWindow) geom() search.Geom {
	return search.GeomOn(x.Sizes.ScreenW, x.Sizes.ScreenH)
}

// fit brings the window, while it is open, up to date for the frame about
// to be drawn, and reads the file its preview is missing: from the open buffer
// if there is one.
func (x SearchWindow) fit() {
	if !x.Panel.Open() {
		return
	}
	x.Panel.Fit(x.geom())
	path, ok := x.Panel.Unread()
	if !ok {
		return
	}
	if t := x.Desk.TextAt(path); t != nil {
		x.Panel.SetView(path, t.Buf.Lines, t.Syntax().Colors(t.Buf))
		return
	}
	b, err := buffer.Open(path)
	if err != nil {
		x.Panel.SetView(path, nil, nil)
		return
	}
	x.Panel.SetView(path, b.Lines, syntax.Now(path, b))
}

// The places of the lists of the search window among the lists of its body.
const (
	searchTogglesAt = 0
	searchHitsAt    = 1
)

// press is a press on the item row of the list at list of the window.
func (x SearchWindow) press(list, row int) []Effect {
	s := x.Panel
	if !s.Open() {
		return nil
	}
	switch list {
	case searchTogglesAt: // in the order of toggleRows
		toggles := []func() []search.Outcome{s.ToggleCase, s.ToggleWord, s.ToggleRegex, s.ToggleKeepCase}
		if row >= 0 && row < len(toggles) {
			return x.did(toggles[row]())
		}
	case searchHitsAt:
		return x.did(s.Press(row))
	}
	return nil
}

// Foot is the keys of the window usable now, in the order of its foot, without those of
// the conditions (toggleKeys).
func (x SearchWindow) Foot() []shape.KeyItem {
	var out []shape.KeyItem
	for _, it := range keyItems(search.Keys.Items(x.Panel)) {
		if _, toggle := searchSigns[it.Key]; !toggle {
			out = append(out, it)
		}
	}
	return out
}

// shown is what the search window is drawn from.
func (x SearchWindow) shown() shape.SearchIn {
	s := x.Panel
	return shape.SearchIn{
		Panel: s, Root: x.Root, Rows: x.geom().BodyH, Keys: x.Foot(),
		Toggles: toggleKeys(search.Keys.All(), s.CaseSens(), s.Word(), s.Regex(), s.KeepCase()),
	}
}

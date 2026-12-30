package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/match"
)

// The project search window (internal/core/internal/feature/search) in the editor: what
// it is told, and what the editor does about what happened in it.

// searched does what the outcomes of the search window ask of the editor.
func (a *State) searched(outcomes []search.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case search.Typed:
			effs = append(effs, StartTimer{After: o.After, Fire: SearchTick{typed: o}})
		case search.Wanted:
			root, open := a.root, a.openBufferLines()
			effs = append(effs, RunSearch{Run: func() Event { return SearchDone{found: o.Run(root, open)} }})
		case search.Chosen:
			effs = append(effs, a.showChosen(o)...)
		case search.Replace:
			if a.refusedByTour() {
				continue
			}
			effs = append(effs, a.searched(a.search.Replaced(o, a.replaceIn(o.Files)))...)
		case search.Notice:
			a.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// showChosen shows a line that was found in the editor.
func (a *State) showChosen(c search.Chosen) []Effect {
	a.desk.MarkJump(a.Cur())
	if !a.OpenFile(c.Path) {
		return nil
	}
	if t := a.CurText(); t != nil {
		t.Buf.GotoLine(c.Hit.Row + 1)
		h := c.Hit // the file may have changed since it was found
		h.Row, h.End = t.Buf.Cur.Row, min(h.End, len(t.Buf.Lines[t.Buf.Cur.Row]))
		h.Start = min(h.Start, h.End)
		a.editKeys.Reach(t.Buf, h)
		a.editKeys.SearchFor(match.New(c.Cond), false)
		a.edited(t, a.editKeys.Found(t.Buf))
	}
	a.desk.Follow()
	return a.SetFocus(regions.FocusEditor)
}

// replaceIn replaces the lines found in files. Each file is opened as a buffer
// and edited in memory as one undo step; nothing is written to disk until the
// user saves, so Ctrl+Z / u reverts it.
func (a *State) replaceIn(files []search.FileHits) search.Edited {
	var done search.Edited
	for _, f := range files {
		if !a.OpenFile(f.Path) {
			done.NotOpened(a.Rel(f.Path))
			continue
		}
		t := a.desk.CurTab() // the file, not the HEAD view diff mode may show in its place
		if t == nil || t.Kind() != desk.TabText {
			continue
		}
		if edits := done.Plan(f, t.Buf.Lines); len(edits) > 0 {
			t.Buf.ApplyEdits(edits)
		}
	}
	return done
}

// openBufferLines returns the lines of the open text buffers; they may differ
// from the files on disk.
func (a *State) openBufferLines() map[string][]string {
	open := map[string][]string{}
	for _, t := range a.desk.All() {
		if t.Kind() == desk.TabText && t.Buf.Path != "" {
			lines := make([]string, len(t.Buf.Lines))
			for i, l := range t.Buf.Lines {
				lines[i] = string(l)
			}
			open[t.Buf.Path] = lines
		}
	}
	return open
}

// OpenSearch shows the window with the conditions of the last use.
func (a *State) OpenSearch(field int) []Effect {
	if a.single {
		return nil
	}
	return a.searched(a.search.Show(field))
}

// OpenSearchArgs opens the window for the arguments of `:grep` or (replace)
// `:replace`.
func (a *State) OpenSearchArgs(arg string, replace bool) []Effect {
	if a.single {
		return nil
	}
	return a.searched(a.search.ShowArgs(arg, replace, a.cfg.Search))
}

// HandleSearchKey handles a key press in the search window: a key of its
// table (AreaSearch), or one typed into the focused field.
func (a *State) HandleSearchKey(k keys.Key) []Effect {
	if effs, handled := a.areaKey(regions.AreaSearch, k.String()); handled {
		return effs
	}
	return a.searchInput(k)
}

// searchInput passes a key or a paste to the focused search field.
func (a *State) searchInput(in keys.Event) []Effect {
	return a.searched(a.search.Input(a.pasted(in)))
}

// SearchCaret is the screen cell where text typed into the focused field goes.
func (a *State) SearchCaret() (x, y int, ok bool) { return a.search.Caret() }

// SearchGeom is where the parts of the search window are on screen.
func (a *State) SearchGeom() search.Geom {
	return search.GeomOn(a.regions.Sizes().ScreenW, a.regions.Sizes().ScreenH)
}

// fitSearch brings the window, while it is open, up to date for the frame about
// to be drawn, and reads the file its preview is missing: from the open buffer
// if there is one.
func (a *State) fitSearch() {
	if !a.search.Open() {
		return
	}
	a.search.Fit(a.SearchGeom())
	path, ok := a.search.Unread()
	if !ok {
		return
	}
	for _, t := range a.desk.All() {
		if t.Kind() == desk.TabText && t.Buf.Path == path {
			a.search.SetView(path, t.Buf.Lines, t.Syntax().Colors(t.Buf))
			return
		}
	}
	b, err := buffer.Open(path)
	if err != nil {
		a.search.SetView(path, nil, nil)
		return
	}
	a.search.SetView(path, b.Lines, syntax.Now(path, b))
}

// The places of the lists of the search window among the lists of its body.
const (
	searchTogglesAt = 0
	searchHitsAt    = 1
)

// pressSearch is a press on the item row of the list at list of the window.
func (a *State) pressSearch(list, row int) []Effect {
	s := a.search
	if !s.Open() {
		return nil
	}
	switch list {
	case searchTogglesAt: // in the order of toggleRows
		toggles := []func() []search.Outcome{s.ToggleCase, s.ToggleWord, s.ToggleRegex, s.ToggleKeepCase}
		if row >= 0 && row < len(toggles) {
			return a.searched(toggles[row]())
		}
	case searchHitsAt:
		return a.searched(s.Press(row))
	}
	return nil
}

// searchIn is what the search window is drawn from.
func (a *State) searchIn() shape.SearchIn {
	s := a.search
	return shape.SearchIn{
		Panel: s, Root: a.root, Rows: a.SearchGeom().BodyH, Keys: a.SearchKeys(),
		Toggles: toggleKeys(regions.AreaSearch, s.CaseSens(), s.Word(), s.Regex(), s.KeepCase()),
	}
}

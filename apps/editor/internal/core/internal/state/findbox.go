package state

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/match"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The find box (internal/core/internal/feature/find) in the editor: the keys it takes, what
// the editor does about what happened in it, and the matches in the text.

// OpenFind opens the find box on the text of t, to search towards its end, or with
// backward towards its start. In insert mode the selected text is in it.
func (a *State) OpenFind(t *Tab, backward bool) []Effect {
	if !t.IsText() {
		return nil
	}
	a.focus = FocusEditor
	text := ""
	if s, e, ok := t.Buf.Selection(); ok && s.Row == e.Row && a.editKeys.Mode == editkeys.Insert {
		text = t.Buf.SelectedText()
	}
	a.find.Show(t.Buf, text, backward, a.editKeys.Search)
	return nil
}

// finding reports whether the find box has the keys.
func (a *State) finding() bool { return a.find.Open && a.focus == FocusEditor }

// findTab is the tab whose text the open find box searches: the one that the cursor is
// in, which may be another than the box was opened on, since a file is opened and closed
// without a key or a press too (by another process, by an agent). It is nil when the box
// is closed, and closes it when there is no text for it (an image, no tab). What reads
// the box together with a text gets the text here.
func (a *State) findTab() *Tab {
	if !a.find.Open {
		return nil
	}
	t := a.sideTab()
	if !t.IsText() {
		a.find.Close()
		return nil
	}
	a.find.On(t.Buf)
	return t
}

// handleFindKey handles a key while the find box has the keys: a key of its table
// (AreaFind), or one typed into it.
func (a *State) handleFindKey(in keys.Key) []Effect {
	if a.findTab() == nil {
		return nil
	}
	if effs, handled := a.areaKey(AreaFind, in.String()); handled {
		return effs
	}
	return a.findInput(in)
}

// findInput passes a key or a paste to the find box.
func (a *State) findInput(in keys.Event) []Effect {
	t := a.findTab()
	if t == nil {
		return nil
	}
	return a.found(t, a.find.Type(a.pasted(in)))
}

// inFind is what a key of the find box runs.
func inFind(do func(x *find.Box) []find.Outcome) func(a *State) []Effect {
	return func(a *State) []Effect {
		t := a.findTab()
		if t == nil {
			return nil
		}
		return a.found(t, do(&a.find))
	}
}

// found does what the outcomes of the find box, which searches t, ask of the editor.
func (a *State) found(t *Tab, outcomes []find.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case find.Reached:
			a.editKeys.Reach(t.Buf, o.Hit)
			a.showHit(t, o.Hit.Row)
		case find.Decided:
			a.pushJumpFrom(t, o.From)
			a.editKeys.SearchFor(o.Search, o.Backward)
			effs = append(effs, a.edited(t, a.editKeys.Found(t.Buf))...)
		}
	}
	return effs
}

// underBox is the rows at the top of the text that a UI may have the find box over, in
// a narrow pane too.
const underBox = 9

// showHit brings the line row of t, which a match is on, into view: to the middle when
// it is out of it, or under the find box.
func (a *State) showHit(t *Tab, row int) {
	a.follow = true
	file, rows := t, a.EditRows()
	if t.leftOf != nil {
		file = t.leftOf
	}
	b := file.Buf
	away := func(at int) bool { return at < min(underBox, rows/2) || at >= rows }
	dv := a.DiffFor(file)
	if dv == nil {
		if away(a.TextRowOf(t, row)) {
			b.ScrollRow = max(0, row-rows/2)
		}
		return
	}
	// the view of a diff has rows of its own
	at := dv.NewIdx
	if t.leftOf != nil {
		at = dv.OldIdx
	}
	if row < len(at) && away(at[row]-dv.Start(b.ScrollRow)) {
		dv.SetTop(b, max(0, at[row]-rows/2), diffRows(rows))
	}
}

// LeaveFind closes the find box because the person goes on elsewhere: a press outside
// it does what Enter does.
func (a *State) LeaveFind() []Effect {
	t := a.findTab()
	if t == nil {
		return nil
	}
	return a.found(t, a.find.Leave())
}

// ---- the matches in the text ----

// foundIn is the matches on lines, which are of the text of t: those of the find box
// while it is open, and of the last search while they are shown. Only the text that
// the cursor is in has any.
func (a *State) foundIn(t *Tab, lines []textline.Line) []view.Found {
	if t != a.sideTab() {
		return nil
	}
	var s *match.Search
	at := -1
	if a.find.Open {
		s, at = a.find.Search, a.find.At
	} else if s = a.editKeys.Lit(t.Buf); s != nil {
		at = s.Selected(t.Buf)
	}
	from, to := len(t.Buf.Lines), 0
	for _, l := range lines {
		if l.No >= 0 {
			from, to = min(from, l.No), max(to, l.No+1)
		}
	}
	if s == nil || from >= to {
		return nil
	}
	hits := s.On(t.Buf, from, to)
	now := match.Hit{Row: -1, Start: 0, End: 0}
	if all := s.Hits(t.Buf); at >= 0 && at < len(all) {
		now = all[at]
	}
	out := make([]view.Found, len(hits))
	for i, h := range hits {
		out[i] = view.Found{Row: h.Row, Cols: textline.Cols{Start: h.Start, End: h.End}, Now: h == now}
	}
	return out
}

// withoutFound is sel, the selections of a text, without the first one when it is the
// match in found that the text is at: that has a color of its own.
func withoutFound(sel []view.Range, found []view.Found) []view.Range {
	for _, f := range found {
		h := match.Hit{Row: f.Row, Start: f.Cols.Start, End: f.Cols.End}
		if f.Now && len(sel) > 0 && sel[0].Start == h.From() && sel[0].End == h.To() {
			sel[0] = view.Range{Start: h.To(), End: h.To()}
		}
	}
	return sel
}

// ---- the box ----

// The places of the lists of the find box among the lists of its body.
const (
	findTogglesAt = iota
	findEndsAt
	findMovesAt
)

// findLists is the keys of the find box, from its table, as it shows them: the
// conditions, those that close it, and those that go from match to match.
func (a *State) findLists() [3][]KeyItem {
	var out [3][]KeyItem
	for _, it := range a.areaItems(AreaFind) {
		switch it.Key {
		case "up", "down":
			out[findMovesAt] = append(out[findMovesAt], it)
		case "enter", "esc":
			out[findEndsAt] = append(out[findEndsAt], it)
		default:
			out[findTogglesAt] = append(out[findTogglesAt], it)
		}
	}
	return out
}

// findPopup is the find box: what is typed, which match the text is at, and the keys.
func (a *State) findPopup() (p view.Popup, ok bool) {
	if !a.find.Open || !a.sideTab().IsText() {
		return p, false
	}
	lists := a.findLists()
	moves, ends := a.keyList(lists[findMovesAt], view.FlowLine), a.keyList(lists[findEndsAt], view.FlowLine)
	for i := range moves.Items {
		moves.Items[i].Label = nil // the arrows say it
	}
	on := []bool{a.find.Case, a.find.Word, a.find.Regex}
	return view.Popup{
		Name: view.PopupFind, At: view.AtPlace{Place: view.PlaceHead}, Title: "", More: "",
		Fields: []view.Field{a.field(&a.find.Input, a.say(findLabel()))},
		Body: []view.View{
			readText("", []textline.Line{textline.Plain(0, []style.Span{a.findStatus()})}, 0, 1, 0, 1),
			a.toggleList(AreaFind, on, false),
			ends,
			moves,
		},
		Hint: "", Keys: nil, From: noHint, Sections: nil,
	}, true
}

func findLabel() msg.Msg { return msg.T(dict.Dict.FindLabel) }

// findStatus is what the find box says about its search: "3 / 12".
func (a *State) findStatus() style.Span {
	s := a.find.Search
	switch {
	case s.Err != nil:
		return view.Say(cells.Visible(FirstLine(s.Err.Error())), style.StyleError)
	case s.Cond.Text == "":
		return view.Say("", "")
	}
	n := len(s.Hits(a.sideTab().Buf))
	if n == 0 {
		return view.Say(a.say(msg.T(dict.Dict.FindNone)), style.StyleError)
	}
	return view.Say(a.say(msg.T2(dict.Dict.FindCount, a.find.At+1, n)), "")
}

// pressFind is a press on the item row of the list at list of the find box.
func (a *State) pressFind(list, row int) []Effect {
	lists := a.findLists()
	if !a.find.Open || list < 0 || list >= len(lists) || row < 0 || row >= len(lists[list]) {
		return nil
	}
	a.focus = FocusEditor
	key := lists[list][row].Key
	return a.onSide(func(*Tab) []Effect {
		if a.findTab() == nil {
			return nil
		}
		effs, _ := a.areaKey(AreaFind, key)
		return effs
	})
}

// The least cells of the input of the find box when it is on a row of its own, and the
// cells beside it for what the box says and its keys.
const (
	findInputMin = 20
	findRoom     = 78
)

// fitFind sizes the input of the find box, which has w cells, while it is open.
func (a *State) fitFind(w int) {
	if a.find.Open {
		w -= ansi.StringWidth(a.say(findLabel())) + 1
		a.find.Input.SetWidth(max(1, min(w, max(findInputMin, w-findRoom))))
	}
}

// FindCaretCols is how far into the find box (its label, then what is typed) the
// cursor is, in cells.
func (a *State) FindCaretCols() int {
	return ansi.StringWidth(findLabel().String()) + a.find.Input.Caret()
}

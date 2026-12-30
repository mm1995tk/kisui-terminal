package state

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// searchPopup is the search window. Its body is, from the top, the conditions that
// are switched, a line about the search, the lines found beside the file of the
// selected one, and the keys.
func (a *State) searchPopup() (p view.Popup, ok bool) {
	s := a.search
	if !s.Open() {
		return p, false
	}
	labels, hints := search.Labels(), search.Placeholders()
	fields := make([]view.Field, search.NumFields)
	for i := range search.NumFields {
		fields[i] = a.field(s.In(i), a.say(labels[i]))
		fields[i].Placeholder = a.say(hints[i])
	}
	return view.Popup{
		Name: view.PopupSearch, At: view.AtPlace{Place: view.PlaceFull}, Title: a.say(msg.T(dict.Dict.SearchTitle)), More: "", Fields: fields,
		Body: []view.View{
			a.toggleList(regions.AreaSearch, []bool{s.CaseSens(), s.Word(), s.Regex(), s.KeepCase()}, true),
			readText("", []textline.Line{textline.Plain(0, []style.Span{a.searchStatus()})}, 0, 1, 0, 1),
			view.Split{Head: view.NoBar(), Border: view.BorderSearch, First: a.searchHits(), Second: a.searchFile(), Active: 0},
			a.keyList(a.SearchKeys(), view.FlowLine),
		},
		Hint: "", Keys: nil, From: noHint, Sections: nil,
	}, true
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

// toggleList is the conditions of the search in the place ar (AreaSearch, AreaFind)
// that are switched, each with the key that switches it: its sign ("[Aa]"), with named
// its name too. on says which of them are on, in the order of toggleRows.
func (a *State) toggleList(ar regions.Area, on []bool, named bool) view.List {
	items := make([]view.Item, len(on))
	for i, n := range toggleRows(ar) {
		state := view.ToggleOff
		if on[i] {
			state = view.ToggleOn
		}
		label := a.say(msg.T(searchSigns[n.key]))
		if named {
			label += " " + a.say(msg.T(n.label))
		}
		items[i] = view.Item{
			Key: KeyName(n.key), Mark: "", Label: []style.Span{view.Say(label, "")}, Detail: nil, Kind: "", Group: false, Toggle: state, About: nil,
		}
	}
	return view.List{Items: items, Active: -1, Top: 0, Total: len(items), Flow: view.FlowLine, Empty: ""}
}

// searchStatus is what the search window says about its search.
func (a *State) searchStatus() style.Span {
	s := a.search
	switch {
	case s.Res().Err != nil:
		return view.Say(" "+cells.Visible(FirstLine(s.Res().Err.Error())), style.StyleError)
	case s.In(search.FQuery).Value() == "":
		return view.Say(a.say(msg.T(dict.Dict.SearchNeedQuery)), style.StyleLineNo)
	case s.Busy():
		return view.Say(a.say(msg.T(dict.Dict.SearchSearching)), style.StyleLineNo)
	}
	more := msg.S("")
	if s.Res().Truncated {
		more = msg.T(dict.Dict.SearchMore)
	}
	said := a.say(msg.T3[int, int, fmt.Stringer](dict.Dict.SearchSummary, s.Res().Files, len(s.Res().Hits), more))
	if target, skipped := s.Counts(); s.In(search.FRepl).Value() != "" || skipped > 0 {
		said += a.say(msg.T2(dict.Dict.SearchReplaceTargets, target, skipped))
	}
	return view.Say(said, "")
}

// hitRoom is how much of a line found is in the list on either side of its first match,
// in runes: more than a row of the list has room for, as a UI moves the line so that this
// match is seen. The rest of a line of megabytes is left out.
const hitRoom = 1000

// searchHits is the lines found. The detail of an item is the line without the
// space it begins with, and its mark says that it is selected (">") or left out
// of the replacement ("x").
func (a *State) searchHits() view.List {
	s := a.search
	hits := s.Res().Hits
	top := min(s.Scroll(), len(hits))
	shown := hits[top:min(len(hits), top+a.SearchGeom().BodyH)]
	items := make([]view.Item, len(shown))
	for i, h := range shown {
		selected := top+i == s.Cursor()
		mark := ""
		switch {
		case h.Skip:
			mark = "x"
		case selected:
			mark = ">"
		}
		line := []rune(h.Line)
		lead := 0
		for lead < len(line) && (line[lead] == ' ' || line[lead] == '\t') {
			lead++
		}
		end := len(line)
		if len(h.Spans) > 0 {
			first := h.Spans[0][0]
			lead = max(min(lead, first), first-hitRoom)
			end = min(end, first+hitRoom)
		}
		items[i] = view.Item{
			Key: "", Mark: mark, Label: []style.Span{view.Say(fmt.Sprintf("%s:%d", cells.Visible(a.Rel(h.Path)), h.Row+1), besideStyle(selected))},
			Detail: hitSpans(line, nil, h.Spans, lead, end), Kind: "", Group: false, Toggle: view.ToggleNone, About: aboutHit(cells.Visible(a.Rel(h.Path)), h.Row+1),
		}
	}
	empty := ""
	if len(hits) == 0 && s.In(search.FQuery).Value() != "" && !s.Busy() && s.Res().Err == nil {
		empty = a.say(msg.T(dict.Dict.SearchNoLines))
	}
	return view.List{Items: items, Active: s.Cursor() - top, Top: top, Total: len(hits), Flow: view.FlowRows, Empty: empty}
}

// aboutHit is what the item of a line found in the file at path is about.
func aboutHit(path string, line int) *view.About {
	a := view.AboutFile(path, "")
	a.Line = line
	return a
}

// searchFile is the file of the selected line, around it, and under it what the
// replacement makes of it. With no line selected it has none.
func (a *State) searchFile() view.Text {
	hit := a.search.Cur()
	if hit == nil {
		return readText("", nil, 0, 0, 0, 0)
	}
	file := a.search.View() // read by fitSearch
	replaced := a.search.In(search.FRepl).Value() != "" && hit.New != hit.Line
	rows := max(1, a.SearchGeom().BodyH-2) // the heading and the space under it
	if replaced {
		rows = max(1, rows-2)
	}
	end := min(len(file.Lines), max(0, hit.Row-rows/2)+rows)
	top := max(0, end-rows)
	var lines []textline.Line
	for r := top; r < end; r++ {
		var colors []string
		if r < len(file.Colors) {
			colors = file.Colors[r]
		}
		if r != hit.Row {
			lines = append(lines, textline.Plain(r, hitSpans(file.Lines[r], colors, nil, 0, len(file.Lines[r]))))
			continue
		}
		lines = append(lines, textline.Plain(r, hitSpans(file.Lines[r], colors, hit.Spans, 0, len(file.Lines[r]))))
		if replaced {
			was, will := []rune(hit.Line), []rune(hit.New)
			from, to := textline.Plain(r, hitSpans(was, nil, nil, 0, len(was))), textline.Plain(r, hitSpans(will, nil, nil, 0, len(will)))
			from.Marks = []style.Mark{{Kind: style.MarkDeleted, Style: style.StyleDiffDelSign}}
			to.Marks = []style.Mark{{Kind: style.MarkAdded, Style: style.StyleDiffAddSign}}
			lines = append(lines, from, to)
		}
	}
	text := readText(hit.Path, lines, top, rows, 0, len(file.Lines))
	text.Head = view.Caption(style.StylePaletteBg, view.Loud(fmt.Sprintf(" %s:%d", cells.Visible(a.Rel(hit.Path)), hit.Row+1), style.StyleHeading))
	edit := view.Edit{
		CurLine: hit.Row, Lit: false, Cursors: nil, Selections: nil, Cursor: "", Focused: false, Relative: false,
		Numbers: len(file.Lines), Found: nil,
	}
	text.Edit = &edit
	return text
}

// hitSpans is the runes [from, to) of line, colored by colors (as textline.Source takes
// them), with the background of a match on the runes of hits, which are in the order of
// the line. A hit with no runes leaves a span with no text, and so does, without that
// background, the place between two hits that touch. A tab is one space. The line can be
// shorter than hits say: they are of the search, and the file may have changed since.
func hitSpans(line []rune, colors []string, hits [][2]int, from, to int) []style.Span {
	to = min(to, len(line))
	var out []style.Span
	put := func(start, end int, bg style.Style) {
		for _, s := range syntax.SpansOf(line[start:end], colors[min(start, len(colors)):]) {
			s.Text, s.Bg = cells.Visible(strings.ReplaceAll(s.Text, "\t", " ")), bg
			out = append(out, s)
		}
	}
	none := func(bg style.Style) {
		s := view.Say("", "")
		s.Bg = bg
		out = append(out, s)
	}
	at, touched := from, false // where out ends, and whether that is the end of a hit
	for _, h := range hits {
		start, end := max(from, h[0]), min(h[1], to)
		empty := h[0] == h[1]
		if start > end || start == end && !empty {
			continue
		}
		switch {
		case start > at:
			put(at, start, "")
		case touched && !empty:
			none("")
		}
		if empty {
			none(style.StyleMatch)
		} else {
			put(start, end, style.StyleMatch)
		}
		at, touched = end, !empty
	}
	if at < to {
		put(at, to, "")
	}
	return out
}

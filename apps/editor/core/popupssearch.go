package core

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/feature/search"
)

// searchPopup is the search window. Its body is, from the top, the conditions that
// are switched, a line about the search, the lines found beside the file of the
// selected one, and the keys.
func (a *Core) searchPopup() (p view.Popup, ok bool) {
	s := a.Search
	if !s.Open {
		return p, false
	}
	labels, hints := search.Labels(), search.Placeholders()
	fields := make([]view.Field, len(s.In))
	for i := range s.In {
		fields[i] = a.field(&s.In[i], a.say(labels[i]))
		fields[i].Placeholder = a.say(hints[i])
	}
	return view.Popup{
		Name: view.PopupSearch, At: view.AtPlace{Place: view.PlaceFull}, Title: a.say(msg.T("search.title")), Fields: fields,
		Body: []view.View{
			a.toggleList(AreaSearch, []bool{s.CaseSens, s.Word, s.Regex, s.KeepCase}, true),
			readText("", []textline.Line{textline.Plain(0, []style.Span{a.searchStatus()})}, 0, 1, 0, 1),
			view.Split{Head: view.NoBar(), Border: view.BorderSearch, First: a.searchHits(), Second: a.searchFile(), Active: 0},
			a.keyList(a.SearchKeys(), view.FlowLine),
		},
		Hint: "",
	}, true
}

// The places of the lists of the search window among the lists of its body.
const (
	searchTogglesAt = 0
	searchHitsAt    = 1
)

// pressSearch is a press on the item row of the list at list of the window.
func (a *Core) pressSearch(list, row int) []Effect {
	s := a.Search
	if !s.Open {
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
func (a *Core) toggleList(ar Area, on []bool, named bool) view.List {
	items := make([]view.Item, len(on))
	for i, n := range toggleRows(ar) {
		state := view.ToggleOff
		if on[i] {
			state = view.ToggleOn
		}
		label := a.say(searchSigns[n.label])
		if named {
			label += " " + a.say(msg.T(n.label))
		}
		items[i] = view.Item{
			Key: KeyName(n.key), Mark: "", Label: []style.Span{view.Say(label, "")}, Detail: nil, Kind: "", Group: false, Toggle: state,
		}
	}
	return view.List{Items: items, Active: -1, Top: 0, Total: len(items), Flow: view.FlowLine, Empty: ""}
}

// searchStatus is what the search window says about its search.
func (a *Core) searchStatus() style.Span {
	s := a.Search
	switch {
	case s.Res.Err != nil:
		return view.Say(" "+cells.Visible(FirstLine(s.Res.Err.Error())), style.StyleError)
	case s.In[FQuery].Value() == "":
		return view.Say(a.say(msg.T("search.needquery")), style.StyleLineNo)
	case s.Busy:
		return view.Say(a.say(msg.T("search.searching")), style.StyleLineNo)
	}
	more := msg.S("")
	if s.Res.Truncated {
		more = msg.T("search.more")
	}
	said := a.say(msg.T("search.summary", s.Res.Files, len(s.Res.Hits), more))
	if target, skipped := s.Counts(); s.In[FRepl].Value() != "" || skipped > 0 {
		said += a.say(msg.T("search.replacetargets", target, skipped))
	}
	return view.Say(said, "")
}

// searchHits is the lines found. The detail of an item is the line without the
// space it begins with, and its mark says that it is selected (">") or left out
// of the replacement ("x").
func (a *Core) searchHits() view.List {
	s := a.Search
	hits := s.Res.Hits
	top := min(s.Scroll, len(hits))
	shown := hits[top:min(len(hits), top+a.SearchGeom().BodyH)]
	items := make([]view.Item, len(shown))
	for i, h := range shown {
		selected := top+i == s.Cursor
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
		if len(h.Spans) > 0 {
			lead = min(lead, h.Spans[0][0])
		}
		items[i] = view.Item{
			Key: "", Mark: mark, Label: []style.Span{view.Say(fmt.Sprintf("%s:%d", cells.Visible(a.Rel(h.Path)), h.Row+1), besideStyle(selected))},
			Detail: hitSpans(line, nil, h.Spans, lead), Kind: "", Group: false, Toggle: view.ToggleNone,
		}
	}
	empty := ""
	if len(hits) == 0 && s.In[FQuery].Value() != "" && !s.Busy && s.Res.Err == nil {
		empty = a.say(msg.T("search.nolines"))
	}
	return view.List{Items: items, Active: s.Cursor - top, Top: top, Total: len(hits), Flow: view.FlowRows, Empty: empty}
}

// searchFile is the file of the selected line, around it, and under it what the
// replacement makes of it. With no line selected it has none.
func (a *Core) searchFile() view.Text {
	hit := a.Search.Cur()
	if hit == nil {
		return readText("", nil, 0, 0, 0, 0)
	}
	file := a.Search.View // read by fitSearch
	replaced := a.Search.In[FRepl].Value() != "" && hit.New != hit.Line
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
			lines = append(lines, textline.Plain(r, hitSpans(file.Lines[r], colors, nil, 0)))
			continue
		}
		lines = append(lines, textline.Plain(r, hitSpans(file.Lines[r], colors, hit.Spans, 0)))
		if replaced {
			from, to := textline.Plain(r, hitSpans([]rune(hit.Line), nil, nil, 0)), textline.Plain(r, hitSpans([]rune(hit.New), nil, nil, 0))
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

// hitSpans is line from rune from on, colored by colors (as textline.Source takes
// them), with the background of a match on the runes of hits. A hit with no
// runes leaves a span with no text, and so does, without that background, the
// place between two hits that touch. A tab is one space. The line can be shorter
// than hits say: they are of the search, and the file may have changed since.
func hitSpans(line []rune, colors []string, hits [][2]int, from int) []style.Span {
	var in [][2]int // the hits in the part of the line that is shown
	cuts := []int{from, len(line)}
	for _, h := range hits {
		if start, end := max(from, h[0]), min(h[1], len(line)); start < end || start == end && h[0] == h[1] {
			in, cuts = append(in, [2]int{start, end}), append(cuts, start, end)
		}
	}
	hits = in
	slices.Sort(cuts)
	var out []style.Span
	for i, end := range cuts[1:] {
		start := cuts[i]
		hit := slices.ContainsFunc(hits, func(h [2]int) bool { return start >= h[0] && end <= h[1] })
		if start == end {
			said := i > 0 && cuts[i-1] == start
			ends := slices.ContainsFunc(hits, func(h [2]int) bool { return h[0] < start && h[1] == start })
			starts := slices.ContainsFunc(hits, func(h [2]int) bool { return h[0] == start && h[1] > start })
			empty := slices.Contains(hits, [2]int{start, end})
			if said || !empty && !(ends && starts) {
				continue
			}
			hit = empty
		}
		spans := syntax.SpansOf(line[start:end], colors[min(start, len(colors)):])
		if start == end {
			spans = []style.Span{view.Say("", "")}
		}
		for _, s := range spans {
			s.Text = cells.Visible(strings.ReplaceAll(s.Text, "\t", " "))
			if hit {
				s.Bg = style.StyleMatch
			}
			out = append(out, s)
		}
	}
	return out
}

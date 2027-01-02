package shape

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// SearchIn is what the search window is drawn from.
type SearchIn struct {
	Panel   *search.Panel
	Root    string      // the folder that the paths shown are relative to
	Rows    int         // the rows of the lines found
	Toggles []ToggleKey // the conditions, in the order of the window
	Keys    []KeyItem   // the keys of its foot
}

// ToggleKey is a condition of a search that a key switches: its sign ("Aa") and its
// name.
type ToggleKey struct {
	Key         string
	Sign, Label dict.Sentence
	On          bool
}

// searchSigns is the signs of the conditions of the two searches, by the keys of the
// rows that switch them. The line of the conditions shows their keys, so the foot of the
// search window leaves them out.
var searchSigns = map[string]dict.Sentence{
	"alt+c": dict.Dict.SearchSignCase,
	"alt+w": dict.Dict.SearchSignWord,
	"alt+r": dict.Dict.SearchSignRegex,
	"alt+p": dict.Dict.SearchSignPreserve,
}

// SwitchesSearch reports whether key switches a condition of the two searches.
func SwitchesSearch(key string) bool {
	_, ok := searchSigns[key]
	return ok
}

// ToggleKeys is those of rows, the keys of one of the two searches, that switch its
// conditions, with whether each is on.
func ToggleKeys(rows []keys.Item, on ...bool) []ToggleKey {
	out := make([]ToggleKey, 0, len(on))
	for _, it := range rows {
		if sign, toggle := searchSigns[it.Key]; toggle {
			out = append(out, ToggleKey{Key: it.Key, Sign: sign, Label: it.Label, On: on[len(out)]})
		}
	}
	return out
}

// Search is the search window. Its body is, from the top, the conditions that
// are switched, a line about the search, the lines found beside the file of the
// selected one, and the keys.
func Search(in SearchIn) (p view.Popup, ok bool) {
	s := in.Panel
	if !s.Open() {
		return p, false
	}
	labels, hints := search.Labels(), search.Placeholders()
	fields := make([]view.Field, search.NumFields)
	for i := range search.NumFields {
		fields[i] = Field(s.In(i), Say(labels[i]))
		fields[i].Placeholder = Say(hints[i])
	}
	return view.Popup{
		Name: view.PopupSearch, At: view.AtPlace{Place: view.PlaceFull}, Title: Say(msg.T(dict.Dict.SearchTitle)), More: "", Fields: fields,
		Body: []view.View{
			Toggles(in.Toggles, true),
			ReadText("", []textline.Line{textline.Plain(0, []style.Span{searchStatus(s)})}, 0, 1, 0, 1),
			view.Split{Head: view.NoBar(), Border: view.BorderSearch, First: in.hits(), Second: in.file(), Active: 0},
			KeyList(in.Keys, view.FlowLine),
		},
		Hint: "", Keys: nil, From: NoHint, Sections: nil,
	}, true
}

// Toggles is the conditions of a search, each with the key that switches it: its sign
// ("[Aa]"), with named its name too.
func Toggles(keys []ToggleKey, named bool) view.List {
	items := make([]view.Item, len(keys))
	for i, k := range keys {
		state := view.ToggleOff
		if k.On {
			state = view.ToggleOn
		}
		label := Say(msg.T(k.Sign))
		if named {
			label += " " + Say(msg.T(k.Label))
		}
		items[i] = view.Item{
			Key: KeyName(k.Key), Mark: "", Label: []style.Span{view.Say(label, "")}, Detail: nil, Kind: "", Group: false, Toggle: state, About: nil,
		}
	}
	return view.List{Items: items, Active: -1, Top: 0, Total: len(items), Flow: view.FlowLine, Empty: ""}
}

// searchStatus is what the search window says about its search.
func searchStatus(s *search.Panel) style.Span {
	switch {
	case s.Res().Err != nil:
		return view.Say(" "+cells.Visible(cells.FirstLine(s.Res().Err.Error())), style.StyleError)
	case s.In(search.FQuery).Value() == "":
		return view.Say(Say(msg.T(dict.Dict.SearchNeedQuery)), style.StyleLineNo)
	case s.Busy():
		return view.Say(Say(msg.T(dict.Dict.SearchSearching)), style.StyleLineNo)
	}
	more := msg.S("")
	if s.Res().Truncated {
		more = msg.T(dict.Dict.SearchMore)
	}
	said := Say(msg.T3[int, int, fmt.Stringer](dict.Dict.SearchSummary, s.Res().Files, len(s.Res().Hits), more))
	if target, skipped := s.Counts(); s.In(search.FRepl).Value() != "" || skipped > 0 {
		said += Say(msg.T2(dict.Dict.SearchReplaceTargets, target, skipped))
	}
	return view.Say(said, "")
}

// hitRoom is how much of a line found is in the list on either side of its first match,
// in runes: more than a row of the list has room for, as a UI moves the line so that this
// match is seen. The rest of a line of megabytes is left out.
const hitRoom = 1000

// hits is the lines found. The detail of an item is the line without the
// space it begins with, and its mark says that it is selected (">") or left out
// of the replacement ("x").
func (in SearchIn) hits() view.List {
	s := in.Panel
	hits := s.Res().Hits
	top := min(s.Scroll(), len(hits))
	shown := hits[top:min(len(hits), top+in.Rows)]
	items := make([]view.Item, len(shown))
	for i, h := range shown {
		items[i] = hitItem(h, in.Root, top+i == s.Cursor())
	}
	empty := ""
	if len(hits) == 0 && s.In(search.FQuery).Value() != "" && !s.Busy() && s.Res().Err == nil {
		empty = Say(msg.T(dict.Dict.SearchNoLines))
	}
	return view.List{Items: items, Active: s.Cursor() - top, Top: top, Total: len(hits), Flow: view.FlowRows, Empty: empty}
}

// hitItem is the item of the line h that was found, with its path from root.
func hitItem(h *search.Hit, root string, selected bool) view.Item {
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
	at := cells.Visible(paths.RelTo(root, h.Path))
	return view.Item{
		Key: "", Mark: mark, Label: []style.Span{view.Say(fmt.Sprintf("%s:%d", at, h.Row+1), BesideStyle(selected))},
		Detail: hitSpans(line, nil, h.Spans, lead, end), Kind: "", Group: false, Toggle: view.ToggleNone, About: aboutHit(at, h.Row+1),
	}
}

// aboutHit is what the item of a line found in the file at path is about.
func aboutHit(path string, line int) *view.About {
	a := view.AboutFile(path, "")
	a.Line = line
	return a
}

// file is the file of the selected line, around it, and under it what the
// replacement makes of it. With no line selected it has none.
func (in SearchIn) file() view.Text {
	hit := in.Panel.Cur()
	if hit == nil {
		return ReadText("", nil, 0, 0, 0, 0)
	}
	file := in.Panel.View() // read by State.Fit
	replaced := in.Panel.In(search.FRepl).Value() != "" && hit.New != hit.Line
	rows := max(1, in.Rows-2) // the heading and the space under it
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
	text := ReadText(hit.Path, lines, top, rows, 0, len(file.Lines))
	text.Head = view.Caption(style.StylePaletteBg, view.Loud(fmt.Sprintf(" %s:%d", cells.Visible(paths.RelTo(in.Root, hit.Path)), hit.Row+1), style.StyleHeading))
	edit := view.Edit{
		CurLine: hit.Row, Lit: false, Cursors: nil, Selections: nil, Cursor: "", Focused: false, Relative: false,
		Numbers: len(file.Lines), TabWidth: buffer.UsualTabWidth, Found: nil,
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

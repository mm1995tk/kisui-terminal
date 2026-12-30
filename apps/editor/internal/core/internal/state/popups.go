package state

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// popups.go turns what is open over the screen into view.Popup: the small ones
// here, those of the language servers in popupslsp.go, of the review of a pull
// request in popupsreview.go, and the search window in popupssearch.go.

// Popups is what is over the screen now, in the room r, from the bottom to the
// top.
func (a *State) Popups(r Room) []view.Popup {
	var out []view.Popup
	add := func(p view.Popup, ok bool) {
		if ok {
			out = append(out, p)
		}
	}
	add(a.findPopup())
	add(a.pointPopup(r.Main))
	add(a.completionPopup(r.Main))
	add(a.hoverPopup(r.Main))
	add(a.signaturePopup())
	add(a.cardPopup(r.Main))
	add(a.composerPopup(r.Main))
	add(a.keysPopup(view.PopupMenu, a.SpaceMenu))
	add(a.palettePopup())
	add(a.searchPopup())
	add(a.contextPopup())
	add(a.proposalPopup())
	add(a.keysPopup(view.PopupKeys, a.KeyHelp))
	add(a.trustPopup())
	add(a.cmdlinePopup())
	add(a.confirmPopup())
	return out
}

// fitPopups brings the state of the open popups that depends on the room they
// have up to date for the frame about to be drawn: their scrolls, the widths of
// their inputs, and what the search window previews.
func (a *State) fitPopups(r Room) {
	a.fitHover(r.Main)
	a.fitPalette()
	a.fitSearch()
	a.fitContext()
	a.fitFind(r.Main.Width)
	a.cmd.Fit(a.regions.Sizes().ScreenW)
	a.fitProposals()
	a.fitReview(r.Main)
}

// ---- where a popup hangs ----

// textAt is where the character at p of t's buffer is in the text that the pane
// of t shows.
func (a *State) textAt(t *Tab, p buffer.Pos) view.AtText {
	row := p.Row + a.under(t).In(0, p.Row)
	if dv := a.DiffOf(t); dv != nil {
		row = dv.NewRow(p.Row)
	}
	return view.AtText{ID: t.Path(), Row: row, Rows: 1, Col: buffer.VisualCol(t.Buf.Lines[p.Row], p.Col), Above: false}
}

// CursorAt is where the cursor is in the texts that the pane of t shows: in that
// of the base while it is on the left side of a diff.
func (a *State) CursorAt(t *Tab) view.AtText {
	lt, dv := a.DiffLeft(t), a.DiffOf(t)
	if lt == nil || dv == nil || len(dv.Old) == 0 {
		return a.textAt(t, t.Buf.Cur)
	}
	cur := lt.Buf.Cur
	return view.AtText{
		ID: basePaneID(t.Path()), Row: dv.OldRow(cur.Row), Rows: 1,
		Col: buffer.VisualCol(lt.Buf.Lines[cur.Row], cur.Col), Above: false,
	}
}

// TextTop is the row at the top of the view of the text of t, counted as
// AtText.Row is.
func (a *State) TextTop(t *Tab) int {
	if dv := a.DiffOf(t); dv != nil {
		return dv.Start(t.Buf.ScrollRow)
	}
	_, top := a.TextBarRows(t)
	return top
}

// ---- the parts of a popup ----

// readText is a text that is only read, with nothing beside its lines: rows of
// them are in view, cols cells wide (0 = the lines are not cut to a width), from
// line top of total on.
func readText(id string, lines []textline.Line, top, rows, cols, total int) view.Text {
	return view.Text{
		ID:     id,
		Head:   view.NoBar(),
		View:   style.Viewport{Top: top, Rows: rows, Cols: cols, Left: 0, Total: total},
		From:   top,
		Lines:  lines,
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: nil,
		Bar:    nil,
		Start:  nil,
	}
}

// field is the input f with label before it.
func (a *State) field(f *widget.InputField, label string) view.Field {
	return view.Field{
		Label:       label,
		Text:        f.Value(),
		Cursor:      f.Position(),
		Placeholder: a.say(f.Placeholder),
		Focused:     f.Focused(),
		Rows:        1,
		Cols:        max(0, f.Width),
		Shown:       []textline.Cols{f.Shown()},
	}
}

// keyList is items as a list of keys and what they do.
func (a *State) keyList(items []KeyItem, flow view.Flow) view.List {
	out := make([]view.Item, len(items))
	for i, it := range items {
		out[i] = view.Item{
			Key: KeyName(it.Key), Mark: "", Label: []style.Span{view.Say(a.say(msg.T(it.Label)), "")}, Detail: nil, Kind: "",
			Group: it.Group, Toggle: view.ToggleNone, About: nil,
		}
	}
	return view.List{Items: out, Active: -1, Top: 0, Total: len(out), Flow: flow, Empty: ""}
}

// expandTabs is s with spaces for its tabs.
func expandTabs(s string) string { return strings.ReplaceAll(s, "\t", "    ") }

// ---- the popups ----

// cmdlinePopup is the command line.
func (a *State) cmdlinePopup() (p view.Popup, ok bool) {
	if !a.cmd.Open {
		return p, false
	}
	return view.Popup{
		Name: view.PopupCmdline, At: view.AtPlace{Place: view.PlaceFoot}, Title: "", More: "",
		Fields: []view.Field{a.field(&a.cmd.input, a.say(a.cmd.prefix()))}, Body: nil, Hint: "", Keys: nil, From: noHint, Sections: nil,
	}, true
}

// confirmPopup is the question asked on the status line. Its list is the keys
// that answer it and what they do.
func (a *State) confirmPopup() (p view.Popup, ok bool) {
	question := a.ask.Current()
	if question == nil {
		return p, false
	}
	does := []msg.Msg{question.Yes, question.No}
	items := make([]view.Item, len(does))
	for i, key := range ask.Keys() {
		items[i] = view.Item{Key: key, Mark: "", Label: []style.Span{view.Say(a.say(does[i]), "")}, Detail: nil, Kind: "", Group: false, Toggle: view.ToggleNone, About: nil}
	}
	return view.Popup{
		Name: view.PopupConfirm, At: view.AtPlace{Place: view.PlaceFoot}, Title: a.say(question.Prompt), More: "", Fields: nil,
		Body: []view.View{view.List{Items: items, Active: -1, Top: 0, Total: len(items), Flow: view.FlowLine, Empty: ""}}, Hint: "", Keys: nil, From: noHint, Sections: nil,
	}, true
}

// keysPopup is the list of keys that open gives: the guide of the Space tree, or
// the keys of the place that has them.
func (a *State) keysPopup(name view.PopupName, open func() (msg.Msg, []KeyItem, bool)) (p view.Popup, ok bool) {
	title, items, ok := open()
	if !ok || len(items) == 0 {
		return p, false
	}
	from := noHint
	if name == view.PopupMenu { // " Space w  Window"
		from.Key, from.Name, _ = strings.Cut(strings.TrimSpace(a.say(title)), "  ")
	}
	return view.Popup{
		Name: name, At: view.AtPlace{Place: view.PlaceCorner}, Title: a.say(title), More: "", Fields: nil,
		Body: []view.View{a.keyList(items, view.FlowGrid)}, Hint: "", Keys: nil, From: from, Sections: nil,
	}, true
}

// pointPopup is the bubble of the pointing, under the lines it points at.
func (a *State) pointPopup(r PaneRoom) (p view.Popup, ok bool) {
	t := a.CurText()
	rows := a.BubbleRows(t)
	if rows == 0 {
		return p, false
	}
	start, end, _ := a.PointBubble(t)
	at := a.textAt(t, buffer.Pos{Row: start, Col: 0})
	at.Rows += a.textAt(t, buffer.Pos{Row: end, Col: 0}).Row - at.Row
	if a.hasNoteRow(t, end) {
		at.Rows++ // the note row of the last line
	}
	cur := a.agent.Point().Cur()
	cols := agent.TextW(r.Cols)
	var lines []textline.Line
	for i, s := range cur.Shown(cols, rows-2) { // without the borders
		lines = append(lines, textline.Plain(i, []style.Span{view.Say(s, "")}))
	}
	keys := a.hintsIn(cur.Hint)
	return view.Popup{
		Name: view.PopupPoint, At: at, Title: a.say(cur.Title), More: "", Fields: nil,
		Body: []view.View{readText("", lines, 0, len(lines), cols, len(lines))}, Hint: " " + hintLine(keys, keyThenName, "  ") + " ", Keys: keys, From: noHint, Sections: nil,
	}, true
}

// palettePopup is the palette. A question it asks has no list.
func (a *State) palettePopup() (p view.Popup, ok bool) {
	if !a.pal.Open() {
		return p, false
	}
	var body []view.View
	var hints []view.Hint
	if a.pal.Prompt().IsZero() {
		top, rows, total := a.pal.InView()
		items := make([]view.Item, len(rows))
		for i, r := range rows {
			items[i] = a.paletteItem(r, top+i == a.pal.Sel())
		}
		body = []view.View{view.List{Items: items, Active: a.pal.Sel() - top, Top: top, Total: total, Flow: view.FlowRows, Empty: a.say(msg.T(dict.Dict.PaletteNoMatch))}}
		if a.pal.yanks != nil {
			body, hints = append(body, a.yankText()), a.yankKeys()
		}
	}
	return view.Popup{
		Name: view.PopupPalette, At: view.AtPlace{Place: view.PlaceTop}, Title: "", More: "",
		Fields: []view.Field{a.field(a.pal.Input(), a.pal.Label())}, Body: body, Hint: hintLine(hints, keyThenName, "   "), Keys: hints, From: noHint, Sections: nil,
	}, true
}

func (a *State) paletteItem(r palette.Item, selected bool) view.Item {
	label := r.Label.String()
	hit := map[int]bool{}
	for _, m := range r.Matched(label) {
		hit[m] = true
	}
	var spans []style.Span
	rs := []rune(cells.Visible(label)) // one rune for each one of label
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && hit[j] == hit[i] {
			j++
		}
		if hit[i] {
			spans = append(spans, view.Loud(string(rs[i:j]), style.StylePaletteHi))
		} else {
			spans = append(spans, view.Say(string(rs[i:j]), ""))
		}
		i = j
	}
	var detail []style.Span
	if d := a.say(r.Detail); d != "" && d != "." {
		detail = []style.Span{view.Say(d, besideStyle(selected))}
	}
	return view.Item{Key: "", Mark: "", Label: spans, Detail: detail, Kind: "", Group: false, Toggle: view.ToggleNone, About: r.About}
}

// besideStyle is the color of what is beside the words an item of a list is
// about.
func besideStyle(selected bool) style.Style {
	if selected {
		return style.StyleListSubSel
	}
	return style.StyleLineNo
}

// contextPopup is the text to paste to an agent.
func (a *State) contextPopup() (p view.Popup, ok bool) {
	c := a.agent.Context()
	if c == nil {
		return p, false
	}
	all, rows := c.Lines(), a.contextRows()
	end := min(len(all), c.Scroll+rows)
	var lines []textline.Line
	for i, l := range all[c.Scroll:end] {
		lines = append(lines, textline.Plain(c.Scroll+i, []style.Span{view.Say(cells.Visible(expandTabs(l)), "")}))
	}
	return view.Popup{
		Name: view.PopupContext, At: view.AtPlace{Place: view.PlaceTop}, Title: a.say(msg.T(dict.Dict.AgentContextTitle)), More: "", Fields: nil,
		Body: []view.View{readText("", lines, c.Scroll, rows, 0, len(all))}, Hint: "", Keys: a.hintsIn(msg.T(dict.Dict.AgentContextKeys)), From: noHint, Sections: nil,
	}, true
}

// proposalPopup is the change an agent asks to make, as a diff in one text. It
// waits while a y/n question is open: that question gets the keys (HandleKey),
// and the same y would seem to accept the change.
func (a *State) proposalPopup() (p view.Popup, ok bool) {
	pr := a.proposals.First()
	if pr == nil || a.ask.Current() != nil {
		return p, false
	}
	rows := a.proposalRows()
	var lines []textline.Line
	for _, l := range pr.Lines[pr.Scroll:min(len(pr.Lines), pr.Scroll+rows)] {
		span := view.Say(expandTabs(a.say(l.Text)), "")
		var marks []style.Mark
		switch l.Kind {
		case '+':
			marks = []style.Mark{{Kind: style.MarkAdded, Style: style.StyleDiffAddSign}}
		case '-':
			marks = []style.Mark{{Kind: style.MarkDeleted, Style: style.StyleDiffDelSign}}
		case '@':
			span.Style = style.StyleLineNo
		}
		line := textline.Plain(l.No, []style.Span{span})
		line.Marks = marks
		lines = append(lines, line)
	}
	text := readText(pr.Path, lines, pr.Scroll, rows, 0, len(pr.Lines))
	text.Side = view.SideUnified
	waiting := ""
	if n := a.proposals.Len(); n > 1 {
		waiting = a.say(msg.T1(dict.Dict.ProposalWaiting, n-1))
	}
	return view.Popup{
		Name: view.PopupProposal, At: view.AtPlace{Place: view.PlaceTop}, Title: a.say(msg.T1(dict.Dict.ProposalTitle, a.Rel(pr.Path))), More: waiting, Fields: nil,
		Body: []view.View{text}, Hint: "", Keys: a.hintsIn(msg.T(dict.Dict.ProposalKeys)), From: noHint, Sections: nil,
	}, true
}

// trustPopup is the question whether to trust the folder: what it means, and the
// answers.
func (a *State) trustPopup() (p view.Popup, ok bool) {
	if a.trust.Ask() == nil {
		return p, false
	}
	q := a.trust.Question(a.root)
	lines := make([]textline.Line, len(q.Lines))
	for i, l := range q.Lines {
		st := style.Style("")
		if l.Note {
			st = style.StyleLineNo
		}
		lines[i] = textline.Plain(i, []style.Span{view.Say(a.say(l.Text), st)})
	}
	answers := make([]view.Item, len(q.Choices))
	for i, c := range q.Choices {
		answers[i] = view.Item{Key: "", Mark: "", Label: []style.Span{view.Say(a.say(c), "")}, Detail: nil, Kind: "", Group: false, Toggle: view.ToggleNone, About: nil}
	}
	keys := a.hintsIn(msg.T(dict.Dict.TrustHint))
	return view.Popup{
		Name: view.PopupTrust, At: view.AtPlace{Place: view.PlaceTop}, Title: a.say(msg.T(dict.Dict.TrustTitle)), More: "", Fields: nil,
		Body: []view.View{
			readText("", lines, 0, len(lines), 0, len(lines)),
			view.List{Items: answers, Active: q.Sel, Top: 0, Total: len(answers), Flow: view.FlowRows, Empty: ""},
		},
		Hint: hintLine(keys, keyThenName, "   "), Keys: keys, From: noHint, Sections: nil,
	}, true
}

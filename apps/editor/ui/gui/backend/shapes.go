package backend

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

// shapes.go is the shapes of the core as the messages have them, but for the
// lines of a text (lines.go).

// spanOf is s with its text as signs, and what a press on it does.
func spanOf(s core.Span) span {
	link := s.Link
	do, ok := strings.CutPrefix(link, core.ActionPrefix)
	if ok {
		link = ""
	} else {
		do = ""
	}
	return span{
		Text: core.VisibleText(s.Text), W: 0, Fg: s.Style, Bg: s.Bg, Bold: s.Bold, Italic: s.Italic, Underline: s.Underline, Strike: s.Strike, Link: link, Do: do,
	}
}

func spansOf(ss []core.Span) []span {
	out := make([]span, len(ss))
	for i, s := range ss {
		out[i] = spanOf(s)
	}
	return out
}

// spanIf is s, nil when it says nothing.
func spanIf(s core.Span) *span {
	if s.Text == "" {
		return nil
	}
	out := spanOf(s)
	return &out
}

// barOf is b, nil when there is nothing in it.
func barOf(b core.Bar) *bar {
	if b.Empty() {
		return nil
	}
	out := bar{Left: spansOf(b.Left), Short: spansOf(b.Short), Tail: spansOf(b.Tail), Right: spansOf(b.Right), Bg: b.Bg, Shrink: b.Shrink, Give: b.Give, Keys: hintsOf(b.Keys), Choice: choiceOf(b.Choice)}
	return &out
}

func choiceOf(c *core.Choice) *choice {
	if c == nil {
		return nil
	}
	out := choice{Names: c.Names, On: c.On, Do: c.Press}
	return &out
}

func hintsOf(hs []core.KeyHint) []hint {
	out := make([]hint, len(hs))
	for i, h := range hs {
		out[i] = hint{Key: h.Key, Name: h.Name}
	}
	return out
}

func startOf(s *core.Start) *start {
	if s == nil {
		return nil
	}
	out := start{Title: s.Title, Keys: hintsOf(s.Keys)}
	return &out
}

func aboutOf(a *core.About) *about {
	if a == nil {
		return nil
	}
	out := about{Path: core.VisibleText(a.Path), Line: a.Line, Kind: a.Kind, Grave: a.Grave, Lead: a.Lead, In: core.VisibleText(a.In), Keys: a.Keys, Code: a.Code, When: core.VisibleText(a.When)}
	return &out
}

func sectionsOf(ss []core.Section) []section {
	out := make([]section, len(ss))
	for i, s := range ss {
		blocks := make([]block, len(s.Blocks))
		for j, b := range s.Blocks {
			lines := make([][]span, len(b.Lines))
			for k, l := range b.Lines {
				lines[k] = spansOf(l)
			}
			blocks[j] = block{Code: b.Code, Lines: lines}
		}
		out[i] = section{Title: s.Title, Tag: spanIf(s.Tag), Current: s.Current, Copied: s.Copied, Focus: s.Focus, Copy: s.Copy, Blocks: blocks}
	}
	return out
}

// footOf is the bars below everything, and what is in them.
func footOf(c *core.Core, bars []core.Bar) footMsg {
	s := c.StatusShown()
	return footMsg{
		T: "foot", Bars: barsOf(bars), Keys: hintsOf(c.DiffKeys()),
		Status: status{
			Mode: s.Mode, Color: s.Style, Pending: s.Pending, Tour: s.Tour, Marks: s.Marks, Branch: s.Branch, Errors: s.Errors, Warnings: s.Warnings,
			Msg: s.Msg, Err: s.MsgErr, Keys: hintsOf(s.Keys), Facts: s.Facts,
		},
	}
}

func barsOf(bs []core.Bar) []bar {
	out := []bar{}
	for _, b := range bs {
		if b := barOf(b); b != nil {
			out = append(out, *b)
		}
	}
	return out
}

func imagesOf(ims []core.TextImage) []image {
	out := make([]image, len(ims))
	for i, im := range ims {
		out[i] = image{Row: im.Row, Rows: im.Rows, Col: im.Col, Blob: im.Blob, W: im.W, H: im.H}
	}
	return out
}

func scrollOf(b *core.Scroll) *scroll {
	if b == nil {
		return nil
	}
	out := scroll{Marks: make([]stripe, len(b.Marks)), Dim: b.Dim}
	for i, m := range b.Marks {
		out.Marks[i] = stripe{From: m.Start, To: m.End, Kind: m.Kind}
	}
	return &out
}

// editOf is the cursors, the selections and the numbers of v, the text of tab, or
// of the base of its diff; nil for a text that is only read.
func (s *Session) editOf(v core.Text, tab *core.Tab, base bool) *edit {
	e := v.Edit
	if e == nil {
		return nil
	}
	b, cursors := tab.Buf, e.Cursors
	if base {
		if dv := s.core.DiffOf(tab); dv != nil && dv.Left != nil {
			b = dv.Left.Buf
		} else {
			b, cursors = nil, nil
		}
	}
	at := func(p core.Pos) point {
		w := s.core.PlaceOf(tab, base, p)
		return point{Row: w.Row, Col: w.Col}
	}
	row, lit := -1, e.Lit
	if b != nil && e.CurLine < len(b.Lines) {
		row = at(core.Pos{Row: e.CurLine, Col: 0}).Row
	}
	cells, selected := []cell{}, []area(nil)
	for i, p := range cursors {
		c := at(p)
		w := 1
		if text := b.Lines[p.Row]; p.Col < len(text) && text[p.Col] != '\t' {
			w = core.RuneWidth(text[p.Col], c.Col)
		}
		cells = append(cells, cell{Row: c.Row, Col: c.Col, W: w})
		if r := e.Selections[i]; r.Start != r.End {
			selected = append(selected, area{From: at(r.Start), To: at(r.End)})
			lit = lit && i > 0 // the line of the main cursor is not lit while something is selected
		}
	}
	out := edit{
		Row: row, No: e.CurLine, Lit: lit, Focused: e.Focused && s.focused, Relative: e.Relative, Numbers: e.Numbers, Color: e.Cursor,
		Cursors: cells, Selected: selected,
	}
	return &out
}

func listOf(l core.List) listView {
	items := make([]listItem, len(l.Items))
	for i, it := range l.Items {
		items[i] = listItem{Key: it.Key, Mark: it.Mark, Label: spansOf(it.Label), Detail: spansOf(it.Detail), Kind: it.Kind, Group: it.Group, Toggle: it.Toggle, About: aboutOf(it.About)}
	}
	return listView{Kind: "list", Items: items, Active: l.Active, Top: l.Top, Total: l.Total, Flow: l.Flow, Empty: l.Empty}
}

func nodeOf(n core.TreeNode) treeNode {
	return treeNode{
		Depth: n.Depth, Fold: n.Fold, Mark: spanIf(n.Mark), Icon: spanIf(n.Icon), Label: spanOf(n.Label), Right: spansOf(n.Right),
		Selected: n.Selected, Current: n.Current, ID: n.ID,
	}
}

// tree is v. Its nodes follow the view.
func (f *framer) tree(v core.Tree) any {
	f.seen[v.ID] = true
	t := f.s.trees[v.ID]
	if t == nil {
		none := tree{told: false, nodes: nil, rows: nil}
		t = &none
		f.s.trees[v.ID] = t
	}
	if m := t.take(v.ID, v.Nodes); m != nil {
		f.after = append(f.after, *m)
	}
	return treeView{
		Kind: "tree", Key: v.ID, Head: barOf(v.Head), Focused: v.Focused && f.s.focused, Guides: v.Guides, Glyphs: v.Glyphs, Give: v.Give, Empty: v.Empty,
		Menu: v.ID == core.TreeFiles,
	}
}

// ---- popups ----

func (f *framer) popups(ps []core.Popup) []popup {
	out := make([]popup, len(ps))
	for i, p := range ps {
		fields := make([]field, len(p.Fields))
		for j, fd := range p.Fields {
			cols := 0
			if fd.Rows > 1 { // it wraps where the cursor keys of shj move by its rows
				cols = fd.Cols
			}
			fields[j] = field{Label: fd.Label, Text: fd.Text, Cursor: fd.Cursor, Placeholder: fd.Placeholder, Focused: fd.Focused, Rows: fd.Rows, Cols: cols}
		}
		body := make([]any, len(p.Body))
		for j, v := range p.Body {
			body[j] = f.inPopup(v, p.Name)
		}
		out[i] = popup{
			Name: p.Name, At: f.anchor(p.At), Title: p.Title, More: p.More, Fields: fields, Body: body, Hint: p.Hint, Keys: hintsOf(p.Keys), From: nil,
			Sections: sectionsOf(p.Sections),
		}
		if from := p.From; from.Key != "" {
			h := hint{Key: from.Key, Name: from.Name}
			out[i].From = &h
		}
	}
	return out
}

func (f *framer) anchor(a core.Anchor) any {
	switch a := a.(type) {
	case core.AtText:
		if key, ok := f.ids[a.ID]; ok {
			return atText{Kind: "text", Key: key, Row: a.Row, Rows: a.Rows, Col: a.Col, Above: a.Above}
		}
	case core.AtPlace:
		return atPlace{Kind: "place", Place: a.Place}
	}
	return atPlace{Kind: "place", Place: core.PlaceMiddle} // the text is not in the panes
}

// inPopup is v, a part of the body of the popup called name. Its texts have their
// lines in them.
func (f *framer) inPopup(v core.View, name core.PopupName) any {
	switch v := v.(type) {
	case core.Text:
		return f.popupText(v, name)
	case core.Split:
		return splitView{
			Kind: "split", Head: barOf(v.Head), Border: v.Border, Down: v.Border.Down(),
			First: f.inPopup(v.First, name), Second: f.inPopup(v.Second, name), Active: v.Active,
		}
	case core.List:
		return listOf(v)
	case core.Tree:
		// in the side bar only
	}
	return nil
}

func (f *framer) popupText(v core.Text, name core.PopupName) textView {
	var selected func(core.PaneLine) (from, to int)
	if h := f.s.hover; name == core.PopupHover && h.on {
		selected = func(l core.PaneLine) (int, int) { return core.HoverSelCols(l.No, v.View.Cols, h.a, h.b) }
	}
	var numbers *edit
	if v.Edit != nil { // the lines have numbers
		e := edit{Row: -1, No: v.Edit.CurLine, Lit: false, Focused: false, Relative: false, Numbers: v.Edit.Numbers, Color: "", Cursors: []cell{}, Selected: nil}
		numbers = &e
	}
	lc := lineMaker{text: v, popup: true, selected: selected}
	lines := make([]line, len(v.Lines))
	for i, l := range v.Lines {
		lines[i] = lc.line(l)
	}
	return textView{
		Kind: "text", Key: "", ID: v.ID, Head: barOf(v.Head), Edit: numbers, Side: v.Side, Dim: v.Dim, Bar: nil,
		Top: v.View.Top, Total: v.View.Total, Cols: v.View.Cols, Lines: lines, Images: imagesOf(v.Images), Start: nil,
	}
}

package session

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/held"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/shapes"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// editOf is the cursors, the selections and the numbers of v, the text of tab, or
// of the base of its diff; nil for a text that is only read.
func (s *Session) editOf(v core.Text, tab *core.Tab, base bool) *schema.Edit {
	e := v.Edit
	if e == nil {
		return nil
	}
	b, cursors := tab.Buf, e.Cursors
	if base {
		if dv := s.core.Panes().Texts.DiffOf(tab); dv != nil && dv.Left != nil {
			b = dv.Left.Buf
		} else {
			b, cursors = nil, nil
		}
	}
	place := s.core.Panes().Texts.At
	if base {
		place = s.core.Panes().Texts.AtBase
	}
	at := func(p core.Pos) schema.Point {
		w := place(tab, p)
		return schema.Point{Row: w.Row, Col: w.Col}
	}
	row, lit := -1, e.Lit
	if b != nil && e.CurLine < len(b.Lines) {
		row = at(core.Pos{Row: e.CurLine, Col: 0}).Row
	}
	cells, selected := []schema.Cell{}, []schema.Area(nil)
	for i, p := range cursors {
		c := at(p)
		w := 1
		if text := b.Lines[p.Row]; p.Col < len(text) && text[p.Col] != '\t' {
			w = core.RuneWidth(text[p.Col], c.Col, b.TabWidth())
		}
		cells = append(cells, schema.Cell{Row: c.Row, Col: c.Col, W: w})
		if r := e.Selections[i]; r.Start != r.End {
			selected = append(selected, schema.Area{From: at(r.Start), To: at(r.End)})
			lit = lit && i > 0 // the line of the main cursor is not lit while something is selected
		}
	}
	out := schema.Edit{
		Row: row, No: e.CurLine, Lit: lit, Focused: e.Focused && s.focused, Relative: e.Relative, Numbers: e.Numbers, Color: e.Cursor,
		Cursors: cells, Selected: selected,
	}
	return &out
}

// tree is v. Its nodes follow the view.
func (f *framer) tree(v core.Tree) any {
	f.seen[v.ID] = true
	t := f.s.trees[v.ID]
	if t == nil {
		none := held.Tree{}
		t = &none
		f.s.trees[v.ID] = t
	}
	if m := t.Take(v.ID, v.Nodes); m != nil {
		f.after = append(f.after, *m)
	}
	return schema.TreeView{
		Kind: "tree", Key: v.ID, Head: shapes.BarOf(v.Head), Focused: v.Focused && f.s.focused, Guides: v.Guides, Glyphs: v.Glyphs, Give: v.Give, Empty: v.Empty,
		Menu: v.ID == core.TreeFiles,
	}
}

// ---- popups ----

func (f *framer) popups(ps []core.Popup) []schema.Popup {
	out := make([]schema.Popup, len(ps))
	for i, p := range ps {
		fields := make([]schema.Field, len(p.Fields))
		for j, fd := range p.Fields {
			cols := 0
			if fd.Rows > 1 { // it wraps where the cursor keys of shj move by its rows
				cols = fd.Cols
			}
			fields[j] = schema.Field{Label: fd.Label, Text: fd.Text, Cursor: fd.Cursor, Placeholder: fd.Placeholder, Focused: fd.Focused, Rows: fd.Rows, Cols: cols}
		}
		body := make([]any, len(p.Body))
		for j, v := range p.Body {
			body[j] = f.inPopup(v, p.Name)
		}
		out[i] = schema.Popup{
			Name: p.Name, At: f.anchor(p.At), Title: p.Title, More: p.More, Fields: fields, Body: body, Hint: p.Hint, Keys: shapes.HintsOf(p.Keys), From: nil,
			Sections: shapes.SectionsOf(p.Sections),
		}
		if from := p.From; from.Key != "" {
			h := schema.Hint{Key: from.Key, Name: from.Name}
			out[i].From = &h
		}
	}
	return out
}

func (f *framer) anchor(a core.Anchor) any {
	switch a := a.(type) {
	case core.AtText:
		if key, ok := f.ids[a.ID]; ok {
			return schema.AtText{Kind: "text", Key: key, Row: a.Row, Rows: a.Rows, Col: a.Col, Above: a.Above}
		}
	case core.AtPlace:
		return schema.AtPlace{Kind: "place", Place: a.Place}
	}
	return schema.AtPlace{Kind: "place", Place: core.PlaceMiddle} // the text is not in the panes
}

// inPopup is v, a part of the body of the popup called name. Its texts have their
// lines in them.
func (f *framer) inPopup(v core.View, name core.PopupName) any {
	switch v := v.(type) {
	case core.Text:
		return f.popupText(v, name)
	case core.Split:
		return schema.SplitView{
			Kind: "split", Head: shapes.BarOf(v.Head), Border: v.Border, Down: v.Border.Down(),
			First: f.inPopup(v.First, name), Second: f.inPopup(v.Second, name), Active: v.Active,
		}
	case core.List:
		return shapes.ListOf(v)
	case core.Tree:
		// in the side bar only
	}
	return nil
}

func (f *framer) popupText(v core.Text, name core.PopupName) schema.TextView {
	var selected func(core.PaneLine) (from, to int)
	if c := f.s.core; name == core.PopupHover && c.Facts().HoverSelected {
		selected = func(l core.PaneLine) (int, int) { return c.HoverPointer().Selected(l.No, v.View.Cols) }
	}
	var numbers *schema.Edit
	if v.Edit != nil { // the lines have numbers
		e := schema.Edit{Row: -1, No: v.Edit.CurLine, Lit: false, Focused: false, Relative: false, Numbers: v.Edit.Numbers, Color: "", Cursors: []schema.Cell{}, Selected: nil}
		numbers = &e
	}
	lc := shapes.Liner{Text: v, Popup: true, Selected: selected}
	lines := make([]schema.Line, len(v.Lines))
	for i, l := range v.Lines {
		lines[i] = lc.Line(l)
	}
	return schema.TextView{
		Kind: "text", Key: "", ID: v.ID, Head: shapes.BarOf(v.Head), Edit: numbers, Side: v.Side, Dim: v.Dim, Bar: nil,
		Top: v.View.Top, Total: v.View.Total, Cols: v.View.Cols, Lines: lines, Images: shapes.ImagesOf(v.Images), Start: nil,
	}
}

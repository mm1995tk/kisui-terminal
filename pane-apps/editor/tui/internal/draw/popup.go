package draw

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// Room is what the popups are drawn in, in cells of the screen.
type Room struct {
	W, H   int             // the screen
	Area   Area            // the text of the pane with the focus
	Search core.SearchGeom // the parts of the search window
	Img    ImageOf
}

// Popup draws p: its name chooses the frame around it, its margins and its width,
// and the shapes of its body are drawn as they are everywhere (popupbody.go).
func Popup(p core.Popup, r Room) []string {
	const tall = 1 << 20 // a panel that is as high as what is in it
	switch p.Name {
	case core.PopupPoint:
		return bubble(p)
	case core.PopupHover:
		return sections(p)
	case core.PopupCard:
		return page(p, r.Img)
	case core.PopupComposer:
		return editor(p, r.Img)
	case core.PopupSearch:
		return window(p, r.Search)
	case core.PopupPalette:
		return panel(p, core.Clamp(r.W*3/5, 30, 100), tall, margins{lead: "  ", tail: "", right: 1, kind: 0, top: true, gap: false, bottom: true})
	case core.PopupContext:
		return panel(p, core.Clamp(r.W*3/5, 30, 100), tall, onlyText)
	case core.PopupProposal:
		return panel(p, core.Clamp(r.W*4/5, 30, 140), tall, onlyText)
	case core.PopupTrust:
		return panel(p, min(72, r.W), r.H-1, margins{lead: " ", tail: "…", right: 0, kind: 0, top: false, gap: true, bottom: true})
	case core.PopupCompletion:
		m := margins{lead: " ", tail: "…", right: 0, kind: 9, top: false, gap: false, bottom: false}
		return panel(p, core.Clamp(widest(p)+m.kind+1, 20, 60), tall, m)
	case core.PopupSignature:
		w := widest(p) + 2 // a cell on each side
		return panel(p, min(w, max(10, r.W-r.Area.X)), tall, margins{lead: " ", tail: "…", right: 1, kind: 0, top: false, gap: false, bottom: false})
	case core.PopupMenu, core.PopupKeys:
		return keyGrid(p, r.Area.W, r.Area.H)
	case core.PopupFind:
		return []string{findRow(p, r.Area.W)}
	case core.PopupCmdline:
		return []string{InputRow(p, r.W)}
	case core.PopupConfirm: // the status line asks it, and this is what answers it
		list, _ := p.Body[0].(core.List)
		w := 1 // a cell after the last one
		for i, it := range list.Items {
			w += keyCells(i, it)
		}
		return []string{keyRow(list, min(w, r.W))}
	}
	return nil
}

// Place is where the box rows of the popup called name stands at pl.
func (r Room) Place(pl core.Place, name core.PopupName, rows []string) (x, y int) {
	a, w, n := r.Area, BoxWidth(rows), len(rows)
	switch pl {
	case core.PlaceTop:
		if name == core.PopupTrust { // all of it above the status line, if it can be
			return (r.W - w) / 2, max(0, min(3, r.H-1-n))
		}
		// the first row is as wide as the panel; the row of an input is wider when its label is
		return (r.W - ansi.StringWidth(rows[0])) / 2, 1
	case core.PlaceFull:
		return r.Search.X, r.Search.Y
	case core.PlaceHead:
		return PopupPos(a, r.W, a.X, a.Y, rows)
	case core.PlaceMiddle:
		return Centered(a, rows)
	case core.PlaceBottom:
		return a.X + max(0, (a.W-w)/2), max(a.Y, a.Y+a.H-n)
	case core.PlaceCorner:
		return a.X + a.W - w, max(0, a.Y+a.H-n)
	case core.PlaceFoot:
		if name == core.PopupConfirm {
			return 0, max(0, r.H-1-n) // on the question
		}
	}
	return 0, r.H - 1
}

// widest is the width of the widest line or item of p.
func widest(p core.Popup) int {
	w := 0
	for _, v := range p.Body {
		switch v := v.(type) {
		case core.List:
			for _, it := range v.Items {
				w = max(w, spansWidth(it.Label))
			}
		case core.Text:
			for _, l := range v.Lines {
				w = max(w, spansWidth(l.Spans))
			}
		case core.Tree, core.Split:
			// nothing in them says a width
		}
	}
	return w
}

// ---- popups with no border ----

// margins is what a panel leaves around what is in it.
type margins struct {
	lead        string // before each line and item
	tail        string // the end of a line or an item that is cut
	right       int    // blank cells after a line or an item
	kind        int    // the width of the kinds of the items, at the right end
	top         bool   // a blank row above the inputs
	gap, bottom bool   // a blank row between the parts of the body, and below them
}

// onlyText is the margins of a panel with nothing but lines of text.
var onlyText = margins{lead: " ", tail: "…", right: 0, kind: 0, top: false, gap: false, bottom: false}

// panel draws p with no border, w cells wide and at most h rows high: the title,
// the inputs, the body and the hint. When it does not fit, the lines of a text
// above a list go first.
func panel(p core.Popup, w, h int, m margins) []string {
	var out []string
	blank := theme.StPalette.Render(core.FitCells("", w))
	if m.top {
		out = append(out, theme.StPaletteBox.Render(core.FitCells("", w)))
	}
	if p.Title != "" {
		out = append(out, theme.StPaletteBox.Render(core.FitCells(" "+strings.TrimSpace(p.Title)+titleKeys(p)+p.More, w)))
	}
	for _, f := range p.Fields {
		label := theme.StPaletteBox.Render(f.Label)
		out = append(out, label+theme.FitStyled(fieldRows(f, InputStyleOn(theme.CPaletteBg))[0], w-ansi.StringWidth(label), theme.StPalette))
	}
	for i, v := range p.Body {
		switch v := v.(type) {
		case core.Text:
			below := 0
			if i+1 < len(p.Body) {
				if l, ok := p.Body[i+1].(core.List); ok {
					below = len(l.Items) + 3 // the blank rows around it, and the hint
				}
			}
			if i > 0 { // the text of the item selected in the list above it
				out = append(out, blank)
			}
			rows := panelText(v, w, m)
			rows = rows[:core.Clamp(h-len(out)-below, 0, len(rows))]
			out = append(out, rows...)
			if m.gap && len(rows) > 0 {
				out = append(out, blank)
			}
			if v.View.Total > v.View.Rows {
				at := dict.Current().AgentContextLines(v.View.Top+1, v.View.Top+len(v.Lines), v.View.Total)
				out = append(out, theme.StPaletteDim.Render(core.FitCells(at, w)))
			}
		case core.List:
			out = append(out, panelItems(v, w, m)...)
		case core.Tree, core.Split:
			// no panel has one
		}
	}
	if m.bottom && len(out)+2 <= h {
		out = append(out, blank)
	}
	if p.Hint != "" && len(out) < h {
		out = append(out, theme.StPaletteDim.Render(core.FitCells(m.lead+p.Hint, w)))
	}
	return out
}

// titleKeys is the keys of p after its title, when nothing else says them.
func titleKeys(p core.Popup) string {
	if p.Hint != "" || len(p.Keys) == 0 {
		return ""
	}
	said := make([]string, len(p.Keys))
	for i, k := range p.Keys {
		said[i] = k.Key + ": " + k.Name
	}
	return " (" + strings.Join(said, " / ") + ")"
}

// InputRow draws p, the command line, on a row w cells wide: the label and the input.
func InputRow(p core.Popup, w int) string {
	f := p.Fields[0]
	input := fieldRows(f, InputStyleOn(theme.CEditorBg))[0]
	return theme.StPanel.Render(f.Label) + theme.FitStyled(input, w-ansi.StringWidth(f.Label), theme.StPanel)
}

// findRow draws p, the find box, on a row w cells wide: the label and the input, and at
// the right end the parts of its body that there is room for, the first ones first.
func findRow(p core.Popup, w int) string {
	f := p.Fields[0]
	left := theme.StFindLabel.Render(f.Label) + fieldRows(f, InputStyleOn(theme.CPaletteBg))[0]
	from, parts := findParts(p, w)
	var right strings.Builder
	for _, v := range parts {
		switch v := v.(type) {
		case core.Text:
			right.WriteString(inkOn(theme.CPaletteBg).line(v.Lines[0], partCells(v), ""))
		case core.List:
			right.WriteString(keyRow(v, partCells(v)))
		case core.Tree, core.Split:
			// the box has none
		}
	}
	return theme.FitStyled(left, from, theme.StPalette) + right.String()
}

// findParts is the parts of the body of p, the find box, that fit on its row, and the
// cell where the first one begins.
func findParts(p core.Popup, w int) (from int, parts []core.View) {
	f := p.Fields[0]
	from = w
	for i, v := range p.Body {
		n := partCells(v)
		if from-n < ansi.StringWidth(f.Label)+f.Cols+1 {
			break
		}
		from, parts = from-n, p.Body[:i+1]
	}
	return from, parts
}

// partCells is the width of v, a part of the find box, with a blank cell after it.
func partCells(v core.View) int {
	n := 1
	switch v := v.(type) {
	case core.Text:
		n += spansWidth(v.Lines[0].Spans)
	case core.List:
		for i, it := range v.Items {
			n += keyCells(i, it)
		}
	case core.Tree, core.Split:
		// the box has none
	}
	return n
}

// ---- popups in a frame ----

// frame draws the border of a box and the space inside it.
type frame struct {
	line, pad lipgloss.Style
}

// row is s, a row of what is in the box, between the borders.
func (f frame) row(s string) string {
	side, pad := f.line.Render("│"), f.pad.Render(" ")
	return side + pad + s + pad + side
}

// edge is a horizontal border w cells wide from the corner open to the corner
// end, with the words left and right on it.
func (f frame) edge(open, left, right, end string, w int) string {
	n := w - 2 - ansi.StringWidth(left) - ansi.StringWidth(right)
	return f.line.Render(open + left + strings.Repeat("─", max(0, n)) + right + end)
}

// frameOn is the frame of a box on the background bg.
func frameOn(bg, border string) frame {
	return frame{line: theme.BgFg(bg, border), pad: theme.BgFg(bg, theme.CEditorFg)}
}

// textOf is the text p shows: the first one in its body.
func textOf(p core.Popup) (t core.Text, ok bool) {
	for _, v := range p.Body {
		if t, ok = v.(core.Text); ok {
			return t, true
		}
	}
	return t, false
}

// bubble draws p as a box on the text of the editor: the title on the top border,
// and the hint at the right end of the bottom one. Words that do not fit on a
// border are left out.
func bubble(p core.Popup) []string {
	t, _ := textOf(p)
	w := t.View.Cols + 4
	f := frameOn(theme.CEditorBg, theme.CPoint)
	on := func(words string) bool { return words != "" && ansi.StringWidth(words)+3 <= w }
	title, hint := "", ""
	if on(p.Title) {
		title = "─" + p.Title
	}
	if on(p.Hint) {
		hint = p.Hint + "─"
	}
	top := frame{line: f.line.Bold(true), pad: f.pad}
	out := []string{top.edge("╭", title, "", "╮", w)}
	for _, l := range t.Lines {
		out = append(out, f.row(inkOn(theme.CEditorBg).line(l, w-4, "…")))
	}
	return append(out, f.edge("╰", "", hint, "╯", w))
}

// page draws p as a box on the background of the editor: the hint and, when the
// text is longer than the box, which of its rows are in view are on the bottom
// border.
func page(p core.Popup, img ImageOf) []string {
	t, _ := textOf(p)
	vw := t.View
	w := vw.Cols + 4
	f := frameOn(theme.CEditorBg, theme.CHoverBorder)
	out := []string{f.edge("╭", "", "", "╮", w)}
	for _, l := range readRows(t, vw.Cols, img) {
		out = append(out, f.row(l))
	}
	at := ""
	if vw.Total > vw.Rows {
		at = fmt.Sprintf(" %d/%d ", vw.Top+len(t.Lines), vw.Total)
	}
	hint := "─" + p.Hint
	if ansi.StringWidth(hint)+ansi.StringWidth(at)+3 > w {
		hint, at = "", ""
	}
	return append(out, f.edge("╰", hint, at, "╯", w))
}

// editor draws p as a box with an input of some rows: the title on the top border,
// the hint on the one under the input, and below it the text, on the background of
// the editor.
func editor(p core.Popup, img ImageOf) []string {
	in := p.Fields[0]
	w := in.Cols + 4
	f := frameOn(theme.CPaletteBg, theme.CHoverBorder)
	out := []string{f.edge("╭", "─"+ansi.Truncate(" "+p.Title+" ", w-4, "…"), "", "╮", w)}
	for _, l := range fieldRows(in, InputStyleOn(theme.CPaletteBg)) {
		out = append(out, f.row(theme.FitStyled(l, in.Cols, f.pad)))
	}
	out = append(out, f.line.Render("├"+core.FitCells(p.Hint, w-2)+"┤"))
	if t, ok := textOf(p); ok {
		below := frame{line: f.line, pad: theme.StEmpty}
		out = append(out, below.row(Bar(t.Head, in.Cols)))
		for _, l := range readRows(t, in.Cols, img) {
			out = append(out, below.row(l))
		}
	}
	return append(out, f.edge("╰", "", "", "╯", w))
}

// sections draws p as a box whose text is cut into parts by rules, with the keys
// under one more rule at the bottom.
func sections(p core.Popup) []string {
	t, _ := textOf(p)
	vw := t.View
	w := vw.Cols + 4
	f := frameOn(theme.CHoverBg, theme.CHoverBorder)
	rule := f.edge("├", "", "", "┤", w)
	out := []string{f.edge("╭", "", "", "╮", w)}
	for _, l := range t.Lines {
		if l.Rule {
			out = append(out, rule)
			continue
		}
		out = append(out, f.row(inkOn(theme.CHoverBg).line(l, vw.Cols, "")))
	}
	at := ""
	if vw.Total > vw.Rows {
		end := vw.Top + len(t.Lines)
		at = fmt.Sprintf("%d/%d", end, vw.Total)
		if vw.Top > 0 {
			at = "↑ " + at
		}
		if end < vw.Total {
			at += " ↓"
		}
	}
	return append(out, rule, f.row(keysLine(p.Hint, at, vw.Cols)), f.edge("╰", "", "", "╯", w))
}

// keysLine draws hint, the keys of a popup as "name: key" with two spaces between,
// w cells wide: the names dim, and at, where the view is, at the right end when
// there is room for it.
func keysLine(hint, at string, w int) string {
	if aw := ansi.StringWidth(at); aw > 0 && aw+1 < w {
		hint = ansi.Truncate(hint, w-aw-1, "")
	} else {
		at, hint = "", ansi.Truncate(hint, w, "")
	}
	dim, key := theme.BgFg(theme.CHoverBg, core.CurTheme().Dim), theme.BgFg(theme.CHoverBg, theme.CHoverFg)
	var sb strings.Builder
	for i, part := range strings.Split(hint, "  ") {
		if i > 0 {
			sb.WriteString(key.Render("  "))
		}
		if name, k, ok := strings.Cut(part, ": "); ok {
			sb.WriteString(dim.Render(name + ": "))
			sb.WriteString(key.Render(k))
		} else {
			sb.WriteString(dim.Render(part))
		}
	}
	return theme.FitStyled(sb.String(), w-ansi.StringWidth(at), key) + dim.Render(at)
}

// window draws p as the box that g places: the inputs two on a row, each in a box
// of its own, and the body under them from the top to the bottom. The two sides
// of a Split fill the rows that are left.
func window(p core.Popup, g core.SearchGeom) []string {
	f := frame{line: theme.StPaletteBox, pad: theme.StPalette}
	side := f.line.Render("│")
	row := func(s string) string { return side + theme.FitStyled(s, g.Inner, theme.StPalette) + side }
	out := []string{f.edge("┌", "─"+p.Title, "", "┐", g.Pw)}
	pad := theme.StPalette.Render(" ")
	for i := 0; i+1 < len(p.Fields); i += 2 {
		l, r := fieldBox(p.Fields[i], g.Bl), fieldBox(p.Fields[i+1], g.Br)
		for k := range l {
			out = append(out, row(pad+l[k]+pad+r[k]+pad))
		}
	}
	for _, v := range p.Body {
		switch v := v.(type) {
		case core.List:
			out = append(out, row(keyRow(v, g.Inner)))
		case core.Text:
			for _, l := range v.Lines {
				out = append(out, row(inkOn(theme.CPaletteBg).line(l, g.Inner, "")))
			}
		case core.Split:
			first, second := windowSide(v.First, g.Lw, g.BodyH), windowSide(v.Second, g.Rw, g.BodyH)
			mid := strings.Repeat("─", g.Lw)
			out = append(out, f.edge("├", mid+"┬", "", "┤", g.Pw))
			for i := range first {
				out = append(out, side+first[i]+side+second[i]+side)
			}
			out = append(out, f.edge("├", mid+"┴", "", "┤", g.Pw))
		case core.Tree:
			// the window has none
		}
	}
	return append(out, f.edge("└", "", "", "┘", g.Pw))
}

// windowSide draws v, a side of the window, as h rows of w cells.
func windowSide(v core.View, w, h int) []string {
	var out []string
	switch v := v.(type) {
	case core.List:
		out = foundItems(v, w)
	case core.Text:
		out = numberedText(v, w)
	case core.Tree, core.Split:
		// no side has one
	}
	for len(out) < h {
		out = append(out, theme.StPalette.Render(core.FitCells("", w)))
	}
	return out[:h]
}

// fieldBox draws f, w cells wide, in a box with its label on the top border. The
// border of the one with the keys is bold.
func fieldBox(f core.Field, w int) []string {
	line := theme.BgFg(theme.CPaletteBg, theme.CBorder)
	if f.Focused {
		line = theme.BgFg(theme.CPaletteBg, core.CurTheme().Strong).Bold(true)
	}
	b := frame{line: line, pad: theme.StPalette}
	st := InputStyleOn(theme.CPaletteBg)
	st.Placeholder, st.First = theme.StPaletteDim, theme.BgFg(core.CurTheme().Cursor, core.CurTheme().CursorFg)
	return []string{
		b.edge("┌", "─ "+f.Label+" ", "", "┐", w),
		b.row(theme.FitStyled(fieldRows(f, st)[0], w-4, theme.StPalette)),
		b.edge("└", "", "", "┘", w),
	}
}

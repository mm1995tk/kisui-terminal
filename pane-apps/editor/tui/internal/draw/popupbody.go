package draw

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// popupbody.go draws the shapes in the body of a popup: the lines of a Text, and
// the items of a List as each Flow has them.

// ---- text ----

// ink is the colors of the text that has none of its own; fg is "" for the
// terminal's own color.
type ink struct{ bg, fg string }

func inkOn(bg string) ink { return ink{bg: bg, fg: theme.CEditorFg} }

func (k ink) style() lipgloss.Style {
	st := lipgloss.NewStyle().Background(lipgloss.Color(k.bg))
	if k.fg != "" {
		st = st.Foreground(lipgloss.Color(k.fg))
	}
	return st
}

// spans draws spans on k.
func (k ink) spans(spans []core.Span) string {
	var sb strings.Builder
	for _, s := range spans {
		if s.Text != "" {
			sb.WriteString(k.of(s).Render(core.VisibleText(s.Text)))
		}
	}
	return sb.String()
}

// fit is spans drawn on k in w cells: cut with tail at the end when they do not
// fit, and otherwise with blank cells after them.
func (k ink) fit(spans []core.Span, w int, tail string) string {
	s := k.spans(spans)
	if ansi.StringWidth(s) > w {
		s = ansi.Truncate(s, max(0, w), tail)
	}
	return s + k.style().Render(strings.Repeat(" ", max(0, w-ansi.StringWidth(s))))
}

// line draws l, a line that is only read, in w cells: its words, and what it has
// at its right end, which keeps its place (Line.Right).
func (k ink) line(l core.PaneLine, w int, tail string) string {
	left, right := fitLine(l, w)
	return k.fit(left, w-spansWidth(right), tail) + k.spans(right)
}

// fitLine is what l shows in w cells: the words, cut when they reach what is at the
// right end, with a cell between the two.
func fitLine(l core.PaneLine, w int) (left, right []core.Span) {
	if len(l.Right) == 0 {
		return l.Spans, nil
	}
	return cutSpans(l.Spans, w-spansWidth(l.Right)-1), l.Right
}

// panelText draws the lines of t in w cells. In a diff in one text each line
// begins with its sign.
func panelText(t core.Text, w int, m margins) []string {
	plain := func(text string) core.Span {
		return core.Span{Text: text, Style: "", Bg: "", Bold: false, Italic: false, Underline: false, Strike: false, Link: ""}
	}
	out := make([]string, len(t.Lines))
	for i, l := range t.Lines {
		k, lead := inkOn(theme.CPaletteBg), m.lead
		if t.Side == core.SideUnified && l.No >= 0 { // not the heading of a hunk
			switch {
			case IsDeletedLine(l):
				k, lead = ink{bg: theme.CDelBg, fg: ""}, lead+"- "
			case ChangedLine(l):
				k, lead = ink{bg: theme.CAddBg, fg: ""}, lead+"+ "
			default:
				lead += "  "
			}
		}
		l.Spans = slices.Concat([]core.Span{plain(lead)}, l.Spans, []core.Span{plain(strings.Repeat(" ", m.right))})
		out[i] = k.line(l, w, m.tail)
	}
	return out
}

// numberedText draws t, w cells wide, under its heading and a blank row: its lines
// after their numbers, or after the sign of a line that is not in the file as it
// is. The match stays in view when the lines are longer than w.
func numberedText(t core.Text, w int) []string {
	if t.Edit == nil {
		return nil
	}
	nd := max(3, len(strconv.Itoa(t.Edit.Numbers)))
	cw := max(1, w-nd-3)
	left := 0
	for _, l := range t.Lines {
		left = max(left, leftOf(l.Spans, cw))
	}
	out := []string{Bar(t.Head, w), theme.StPalette.Render(core.FitCells("", w))}
	for _, l := range t.Lines {
		k, no, sign := inkOn(theme.CPaletteBg), "", ""
		switch {
		case IsDeletedLine(l):
			k.bg, sign = theme.CDelBg, "-"
		case ChangedLine(l):
			k.bg, sign = theme.CAddBg, "+"
		default:
			no, sign = strconv.Itoa(l.No+1), "│"
		}
		out = append(out, theme.StPaletteDim.Render(fmt.Sprintf("%*s %s ", nd, no, sign))+k.fit(dropRunes(l.Spans, left), cw, ""))
	}
	return out
}

// leftOf is how many characters of a line go out of view on the left so that its
// first match shows in w cells.
func leftOf(spans []core.Span, w int) int {
	runes := func(ss []core.Span) int {
		n := 0
		for _, s := range ss {
			n += len([]rune(s.Text))
		}
		return n
	}
	hit := func(s core.Span) bool { return s.Bg == core.StyleMatch }
	first := slices.IndexFunc(spans, hit)
	if first < 0 {
		return 0
	}
	end := first
	for end < len(spans) && hit(spans[end]) {
		end++
	}
	if runes(spans[:end]) < w {
		return 0
	}
	return max(0, runes(spans[:first])-w/3)
}

// dropRunes is spans without their first n characters.
func dropRunes(spans []core.Span, n int) []core.Span {
	out := make([]core.Span, 0, len(spans))
	for _, s := range spans {
		rs := []rune(s.Text)
		cut := min(n, len(rs))
		n -= cut
		s.Text = string(rs[cut:])
		out = append(out, s)
	}
	return out
}

// ---- lists ----

// itemInk is the colors of an item of a list.
func itemInk(selected bool) ink {
	if selected {
		return ink{bg: theme.CListSel, fg: core.CurTheme().Strong}
	}
	return inkOn(theme.CPaletteBg)
}

// besideInk is itemInk for what is beside the words of an item.
func besideInk(selected bool) ink {
	k := itemInk(selected)
	k.fg = theme.CLineNo
	if selected {
		k.fg = core.CurTheme().SubSel
	}
	return k
}

// panelItems draws the items of l under one another in w cells, or the words for
// none: the name, the detail when all of it fits, and the kind at the right end.
func panelItems(l core.List, w int, m margins) []string {
	if len(l.Items) == 0 && l.Empty != "" {
		return []string{theme.StPaletteDim.Render(core.FitCells(l.Empty, w))}
	}
	out := make([]string, len(l.Items))
	for i, it := range l.Items {
		k := itemInk(i == l.Active)
		room := w - m.kind - m.right
		row := k.style().Render(m.lead) + k.spans(it.Label)
		if ansi.StringWidth(row) > room {
			row = ansi.Truncate(row, room, m.tail)
		}
		if m.kind > 0 {
			out[i] = theme.FitStyled(row, w-m.kind, k.style()) + besideInk(i == l.Active).style().Render(core.FitCells(" "+it.Kind, m.kind))
			continue
		}
		if detail := k.style().Render("  ") + k.spans(it.Detail); len(it.Detail) > 0 && ansi.StringWidth(row)+ansi.StringWidth(detail) <= room {
			row += detail
		}
		out[i] = theme.FitStyled(row, w, k.style())
	}
	return out
}

// foundItems draws the items of l as lines found in files, in w cells: the mark
// and the place, which is cut at its start when it is long, and the line, moved so
// that the match in it shows.
func foundItems(l core.List, w int) []string {
	if len(l.Items) == 0 && l.Empty != "" {
		return []string{theme.StPaletteDim.Render(core.FitCells(l.Empty, w))}
	}
	out := make([]string, len(l.Items))
	for i, it := range l.Items {
		place := spansText(it.Label)
		if most := max(12, w*3/5); ansi.StringWidth(place) > most {
			place = "…" + ansi.TruncateLeft(place, ansi.StringWidth(place)-most+1, "")
		}
		place = core.FitCells(it.Mark, 2) + place + "  "
		room := max(1, w-ansi.StringWidth(place))
		out[i] = besideInk(i == l.Active).style().Render(place) +
			itemInk(i == l.Active).fit(dropRunes(it.Detail, leftOf(it.Detail, room)), room, "")
	}
	return out
}

// GroupMark follows the name of a group in a list of keys: the key opens another
// level instead of running something (the leader guide of kisui-terminal shows
// its groups the same way, dimmed and with " ›").
const GroupMark = " ›"

// keyRow draws the items of l, keys and what they do, side by side in w cells. An
// item that does not fit is left out with those after it, so that a key is never
// cut; one that is switched on or off is cut instead, so that its state shows.
func keyRow(l core.List, w int) string {
	var sb strings.Builder
	used := 0
	for i, it := range l.Items {
		n := keyCells(i, it)
		if it.Toggle == core.ToggleNone && used+n > w {
			break
		}
		look := theme.StPaletteDim
		if it.Toggle == core.ToggleOn {
			look = theme.StPaletteSel
		}
		sb.WriteString(theme.StPalette.Render(strings.Repeat(" ", keyGap(i))))
		sb.WriteString(theme.StPaletteHi.Render(it.Key))
		sb.WriteString(theme.StPalette.Render(" "))
		sb.WriteString(look.Render(spansText(it.Label)))
		used += n
	}
	return theme.FitStyled(sb.String(), w, theme.StPalette)
}

// keyGap is the blank cells before item i of a keyRow.
func keyGap(i int) int {
	if i == 0 {
		return 1
	}
	return 2
}

// keyCells is how many cells it, item i of a keyRow, takes with the gap before it.
func keyCells(i int, it core.ListItem) int {
	return keyGap(i) + ansi.StringWidth(it.Key) + 1 + spansWidth(it.Label)
}

// keyGrid draws p, a list of keys, no wider than maxW and, when it can, no taller
// than maxH, or nothing when there is no room for it. The names of a column start
// at the same cell, after the widest key of the list. It takes two columns when
// they fit without cutting a name, and more columns, cutting the names to fit,
// when the rows would not fit in maxH: a row that is not drawn could not be seen
// at all, while a cut name still shows its key.
func keyGrid(p core.Popup, maxW, maxH int) []string {
	list, _ := p.Body[0].(core.List)
	items := list.Items
	keyW, cellW := 0, 0
	for _, it := range items {
		keyW = max(keyW, ansi.StringWidth(it.Key))
	}
	for _, it := range items {
		cellW = max(cellW, keyW+1+ansi.StringWidth(keyName(it)))
	}
	cols := 2
	if len(items) < 6 || maxW < 60 || 2*cellW+4 > maxW {
		cols = 1 // two columns would cut the names
	}
	// The heading takes a row; add columns until the rows fit, while a column
	// still has room for its keys and a little of the names.
	for (len(items)+cols-1)/cols+1 > maxH && cols < len(items) && (maxW-2-cols*2)/(cols+1) >= keyW+4 {
		cols++
	}
	per := (len(items) + cols - 1) / cols
	if fit := (maxW - 2 - (cols-1)*2) / cols; cols*cellW+(cols-1)*2+2 > maxW && cols > 1 {
		cellW = max(keyW+2, fit)
	}
	w := min(cols*cellW+(cols-1)*2+2, maxW)
	if w < 8 {
		return nil
	}
	box := []string{theme.StPaletteBox.Render(core.FitCells(p.Title, w))}
	for r := range per {
		cells := make([]string, 0, cols)
		for i := r; i < len(items); i += per {
			it, look := items[i], theme.StPalette
			if it.Group {
				look = theme.StPaletteDim
			}
			name := keyName(it)
			if cols > 1 {
				name = ansi.Truncate(name, max(0, cellW-keyW-1), "")
			}
			key := theme.FitStyled(theme.StPaletteHi.Render(it.Key), keyW+1, theme.StPalette)
			cells = append(cells, theme.FitStyled(key+look.Render(name), cellW, theme.StPalette))
		}
		row := theme.StPalette.Render(" ") + strings.Join(cells, theme.StPalette.Render("  "))
		box = append(box, theme.FitStyled(ansi.Truncate(row, w-1, ""), w, theme.StPalette))
	}
	return box
}

// keyName is the name of it in a list of keys, with GroupMark after a group's.
func keyName(it core.ListItem) string {
	if it.Group {
		return spansText(it.Label) + GroupMark
	}
	return spansText(it.Label)
}

func spansText(spans []core.Span) string {
	var sb strings.Builder
	for _, s := range spans {
		sb.WriteString(s.Text)
	}
	return sb.String()
}

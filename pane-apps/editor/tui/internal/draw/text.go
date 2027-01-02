// Package draw turns what core says to show into the rows of the terminal UI:
// a function for each shape of core.Screen (Text, Tree, Bar), and Popup for what
// is over it. It reads only the values it is given and the colors of the
// theme; App decides where they go.
package draw

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// Text draws v as exactly h lines of w cells, with its scroll bar in the last
// column. The images on it are looked up with img. The width of characters,
// the tab stops and the colors of the theme are decided here.
func Text(v core.Text, w, h int, img ImageOf) []string {
	textW := w
	if v.Bar != nil {
		textW = w - 1
	}
	out := make([]string, 0, h)
	switch {
	case textW <= 0:
	case v.Edit == nil:
		out = readRows(v, textW, img)
	default:
		ld := NewLineDrawer(v, textW)
		for _, l := range v.Lines[:min(len(v.Lines), h)] {
			out = append(out, ld.Draw(l))
		}
	}
	for len(out) < h {
		out = append(out, theme.StEmpty.Render(strings.Repeat(" ", max(0, textW))))
	}
	if v.Bar != nil && w > 0 {
		bar := ScrollBar(*v.Bar, h)
		for i := range out {
			out[i] += bar[i]
		}
	}
	return out
}

// readRows draws the lines of a text that is only read, w cells wide.
func readRows(v core.Text, w int, img ImageOf) []string {
	lines := make([][]core.Span, len(v.Lines))
	for i, l := range v.Lines {
		lines[i] = l.Spans
	}
	out := spanRows(lines, v.View.Top, v.Images, w, img)
	for i := range out {
		out[i] = theme.FitStyled(out[i], w, theme.StEmpty)
	}
	return out
}

// LineDrawer draws the lines of a text with line numbers and cursors.
type LineDrawer struct {
	p         core.TextEdit
	diff      core.DiffSide
	gw, textW int
	scrollCol int
	tab       int // the width of a tab
	hasSel    bool
}

func NewLineDrawer(v core.Text, w int) LineDrawer {
	gw := core.GutterWidthFor(v.Edit.Numbers)
	return LineDrawer{
		p: *v.Edit, diff: v.Side, gw: gw, textW: max(0, w-gw), scrollCol: v.View.Left, tab: v.Edit.TabWidth,
		hasSel: len(v.Edit.Selections) > 0 && v.Edit.Selections[0].Start != v.Edit.Selections[0].End,
	}
}

// Draw draws pl, a line of the text.
func (ld LineDrawer) Draw(pl core.PaneLine) string {
	if ld.diff != core.SideNone && (pl.Blank || ld.diff != core.SideOld && IsDeletedLine(pl)) {
		return ld.oldLine(pl) // the space of a line of the other side, or a deleted line of a unified diff
	}
	if pl.Note != "" {
		return drawNoteRow(pl.Note, ld.gw, ld.gw+ld.textW)
	}
	if pl.Blank { // the room for the bubble of the pointing
		return theme.StEmpty.Render(strings.Repeat(" ", ld.gw+ld.textW))
	}
	p, gw, textW, scrollCol, hasSel := ld.p, ld.gw, ld.textW, ld.scrollCol, ld.hasSel
	row := pl.No
	isCur := row == p.CurLine && p.Lit
	lineBg := theme.CEditorBg
	if isCur && !hasSel {
		lineBg = theme.CCurLine
	}
	// a diff row keeps its own background under the cursor, so an added
	// line stays green when the cursor is on it
	if ld.diff != core.SideNone && ChangedLine(pl) {
		lineBg = theme.CAddBg
		if pl.Dim {
			lineBg = theme.CSideBg // HEAD has drifted from its remote: gray, not green
		}
	} else if ld.diff != core.SideNone && IsDeletedLine(pl) { // the base side of a diff
		lineBg = theme.CDelBg
		if pl.Dim {
			lineBg = theme.CSideBg
		}
	}
	if pl.Point { // the lines an agent points at: yellow, over the colors of a diff too
		lineBg = theme.CPointBg
	}
	numSt := theme.StLineNo
	if isCur {
		numSt = theme.BgFg(lineBg, theme.CLineNoCur)
	} else if pl.Point {
		numSt = theme.BgFg(lineBg, theme.CLineNo)
	}
	n := row + 1
	if p.Relative && !isCur {
		n = row - p.CurLine
		if n < 0 {
			n = -n
		}
	}
	var sb strings.Builder
	var hd *core.LineDiagnostic // the diagnostic shown at the end of the line
	if d, ok := core.HeadDiagnostic(pl.Diag); ok {
		hd = &d
	}
	mark, diagMark := markColor(pl, core.MarkThread), markColor(pl, core.MarkDiag)
	// One cell: the thread of a pull request (mark) comes before the ◆ of a
	// mark of an agent, because clicking the cell opens the thread.
	if pl.Point {
		sb.WriteString(theme.BgFg(lineBg, theme.CPoint).Render("▌"))
	} else if mark != "" { // before the - of a deleted line, which its background shows too
		sb.WriteString(theme.BgFg(lineBg, mark).Render("●"))
	} else if IsDeletedLine(pl) {
		sb.WriteString(theme.BgFg(lineBg, theme.CDelSign).Render("-"))
	} else if pl.HasMark(core.MarkNote) {
		sb.WriteString(theme.BgFg(lineBg, theme.CMark).Render("◆"))
	} else if diagMark != "" {
		sb.WriteString(theme.BgFg(lineBg, diagMark).Render("●"))
	} else {
		sb.WriteString(theme.BgFg(lineBg, theme.CLineNo).Render(" "))
	}
	sb.WriteString(numSt.Render(fmt.Sprintf("%*d ", gw-2, n)))

	// the text of the line and the color of each rune ("" = none)
	var line []rune
	var lc []string
	for _, sp := range p.SpansOn(pl, ld.diff) {
		c := core.StyleColor(sp.Style)
		for _, r := range sp.Text {
			line = append(line, r)
			lc = append(lc, c)
		}
	}
	found := p.FoundOn(pl, ld.diff)
	matchBg := func(col int) string { // "" where nothing is found
		// asked for each cell up to the right end of the pane, of a line that may be long
		i := sort.Search(len(found), func(i int) bool { return found[i].Cols.End > col })
		switch {
		case i == len(found) || col < found[i].Cols.Start:
			return ""
		case found[i].Now:
			return theme.CMatchNow
		}
		return theme.CMatch
	}
	inSel := func(col int) bool {
		at := core.Pos{Row: row, Col: col}
		for _, s := range p.Selections {
			if !at.Less(s.Start) && at.Less(s.End) {
				return true
			}
		}
		return false
	}
	isCursor := func(col int) bool {
		for _, c := range p.Cursors {
			if c.Row == row && c.Col == col {
				return true
			}
		}
		return false
	}
	// underline the ranges of diagnostics on this line
	underline := func(col int) string {
		best := ""
		bestRank := 99
		for _, dg := range pl.Diag {
			if col >= dg.Start && col < dg.End && int(dg.Severity) < bestRank {
				best, bestRank = core.StyleColor(core.DiagStyle(dg.Severity)), int(dg.Severity)
			}
		}
		return best
	}

	var seg strings.Builder
	var segKey theme.CellStyle
	segOpen := false
	flush := func() {
		if segOpen {
			sb.WriteString(theme.StyleFor(segKey).Render(seg.String()))
			seg.Reset()
			segOpen = false
		}
	}
	put := func(k theme.CellStyle, s string) {
		if segOpen && k != segKey {
			flush()
		}
		segKey = k
		segOpen = true
		seg.WriteString(s)
	}

	vis := 0
	drawn := 0
	guideW := pl.Indent
	isGuideCol := func(v int) bool { return slices.Contains(pl.Guides, v) }
	guideColor := func(v int, bg string) string {
		if slices.Contains(pl.Bright, v) {
			return theme.BrightGuideColor(bg)
		}
		return theme.GuideColor(bg)
	}
	cellBg := func(col int) string {
		if inSel(col) {
			return theme.CSelection
		}
		if bg := matchBg(col); bg != "" {
			return bg
		}
		for _, m := range pl.Words {
			if col >= m.Start && col < m.End {
				if pl.Dim || pl.Point {
					return lineBg
				}
				if IsDeletedLine(pl) {
					return theme.CDelWordBg
				}
				return theme.CAddWordBg
			}
		}
		return lineBg
	}
	for col := 0; col <= len(line) && drawn < textW; col++ {
		cursorHere := p.Focused && isCursor(col)
		var r rune = ' '
		rw := 1
		if col < len(line) {
			r = line[col]
			rw = core.RuneWidth(r, vis, ld.tab)
		} else if !cursorHere && !inSel(col) {
			break
		}
		fg := theme.CEditorFg
		if col < len(lc) && lc[col] != "" {
			fg = lc[col]
		}
		if pl.Dim {
			fg = core.CurTheme().Dim
		}
		bg, under := cellBg(col), ""
		if hd != nil && col < len(line) { // a row no diagnostic starts on is not underlined (only Cont ones touch it)
			if u := underline(col); u != "" {
				under = u
				fg = u
				if col < len(lc) && lc[col] != "" {
					fg = lc[col]
				}
			}
		}
		isGuide := col < len(line) && (r == ' ' || r == '\t') && vis < guideW && isGuideCol(vis)
		if isGuide {
			fg = guideColor(vis, bg)
		}
		cursor := ""
		if cursorHere {
			cursor = core.StyleColor(p.Cursor)
		}
		k := theme.CellStyle{
			Fg:     fg,
			Bg:     bg,
			Cursor: cursor,
			Under:  under,
		}
		if r == '\t' || col == len(line) {
			for c := 0; c < rw; c++ {
				if vis+c >= scrollCol && drawn < textW {
					kk := k
					if c > 0 {
						kk.Cursor = ""
					}
					if c == 0 && isGuide {
						put(kk, "│")
					} else {
						put(kk, " ")
					}
					drawn++
				}
			}
		} else if vis >= scrollCol {
			if drawn+rw > textW {
				break
			}
			if isGuide {
				r = '│'
			}
			put(k, string(core.VisibleRune(r)))
			drawn += rw
		} else if vis+rw > scrollCol {
			put(k, strings.Repeat(" ", vis+rw-scrollCol))
			drawn += vis + rw - scrollCol
		}
		vis += rw
	}
	// guides of a blank line extend past its end
	for v := vis; v < guideW && drawn < textW; v++ {
		if v < scrollCol {
			continue
		}
		ch := " "
		if isGuideCol(v) {
			ch = "│"
		}
		bg := cellBg(len(line))
		put(theme.CellStyle{
			Fg:     guideColor(v, bg),
			Bg:     bg,
			Cursor: "",
			Under:  "",
		}, ch)
		drawn++
	}
	flush()
	// inline diagnostic message (like Helix's inline diagnostics)
	if hd != nil && drawn+6 < textW {
		msg := "   ● " + core.VisibleText(core.FirstLine(hd.Message))
		msg = core.FitCells(msg, textW-drawn)
		sb.WriteString(theme.BgFg(lineBg, core.StyleColor(core.DiagStyle(hd.Severity))).Faint(true).Render(msg))
		drawn = textW
	}
	if drawn < textW {
		sb.WriteString(theme.StyleFor(theme.CellStyle{
			Fg:     theme.CEditorFg,
			Bg:     lineBg,
			Cursor: "",
			Under:  "",
		}).Render(strings.Repeat(" ", textW-drawn)))
	}
	return sb.String()
}

// drawNoteRow draws the note row of a mark (shj mark) w cells wide: the note
// after a ◆ that stands where the text of the lines begins (gw is the width
// of the gutter), in the mark's color on its background. The note comes from
// an agent, so its control characters are made visible.
func drawNoteRow(note string, gw, w int) string {
	lead := strings.Repeat(" ", gw) + "◆ "
	return theme.BgFg(theme.CMarkBg, theme.CMark).Render(core.FitCells(lead+core.VisibleText(note), w))
}

// markColor is the color of the mark of kind k on pl, "" when it has none.
func markColor(pl core.PaneLine, k core.MarkKind) string {
	for _, m := range pl.Marks {
		if m.Kind == k {
			return core.StyleColor(m.Style)
		}
	}
	return ""
}

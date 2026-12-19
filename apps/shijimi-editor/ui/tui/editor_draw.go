package tui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
)

type cellStyle struct {
	fg, bg string
	cursor string // cursor color, "" = none
	under  string // underline color
}

var cellStyles = map[cellStyle]lipgloss.Style{}

func styleFor(k cellStyle) lipgloss.Style {
	if s, ok := cellStyles[k]; ok {
		return s
	}
	s := bgfg(k.bg, k.fg)
	if k.cursor != "" {
		s = bgfg(k.cursor, core.CurTheme.CursorFg)
	}
	if k.under != "" {
		s = s.Underline(true)
	}
	cellStyles[k] = s
	return s
}

// drawTextPane draws the Pane of a text file as exactly h lines of width w.
// It reads only p and o: the cell width of characters, tab stops, the line
// numbers and the colors of the theme are decided here.
func drawTextPane(p screen.Pane, w, h int, o core.EditorOpts) []string {
	ld := newLineDrawer(p, w, o)
	out := make([]string, 0, h)
	for i := range h {
		if i >= len(p.Lines) {
			out = append(out, stEmpty.Render(strings.Repeat(" ", w)))
			continue
		}
		out = append(out, ld.draw(p.Lines[i]))
	}
	return out
}

// lineDrawer draws the lines of one text pane (a Pane of Kind text, or the
// changed side of a diff) as cells of the width the pane has.
type lineDrawer struct {
	p         screen.Pane
	o         core.EditorOpts
	gw, textW int
	scrollCol int
	q         []rune
	hasSel    bool
	fadeCur   bool // the side of a diff that does not have the cursor: its cursor line is not lit
}

// fading is d with fadeCur set to fade.
func (d lineDrawer) fading(fade bool) lineDrawer {
	d.fadeCur = fade
	return d
}

func newLineDrawer(p screen.Pane, w int, o core.EditorOpts) lineDrawer {
	gw := core.GutterWidthFor(p.Viewport.Total)
	return lineDrawer{
		p: p, o: o, gw: gw, textW: max(0, w-gw), scrollCol: p.Viewport.Left,
		q:       []rune(strings.ToLower(o.Query)),
		hasSel:  len(p.Selections) > 0 && p.Selections[0].Start != p.Selections[0].End,
		fadeCur: false,
	}
}

// draw draws the line pl, which is one of ld.p.Lines.
func (ld lineDrawer) draw(pl screen.Line) string {
	if pl.Note != "" {
		return drawNoteRow(pl.Note, ld.gw, ld.gw+ld.textW)
	}
	p, o, gw, textW, scrollCol, q, hasSel := ld.p, ld.o, ld.gw, ld.textW, ld.scrollCol, ld.q, ld.hasSel
	row := pl.No
	isCur := row == p.CurLine && !ld.fadeCur
	lineBg := cEditorBg
	if isCur && !hasSel {
		lineBg = cCurLine
	}
	// a diff row keeps its own background under the cursor, so an added
	// line stays green when the cursor is on it
	if p.Kind == screen.KindDiff && changedLine(pl) {
		lineBg = cAddBg
		if pl.Dim {
			lineBg = cSideBg // HEAD has drifted from its remote: gray, not green
		}
	} else if p.Kind == screen.KindDiff && isDeletedLine(pl) { // the base side of a diff
		lineBg = cDelBg
		if pl.Dim {
			lineBg = cSideBg
		}
	}
	if pl.Point { // the lines an agent points at: yellow, over the colors of a diff too
		lineBg = cPointBg
	}
	numSt := stLineNo
	if isCur {
		numSt = bgfg(lineBg, cLineNoCur)
	} else if pl.Point {
		numSt = bgfg(lineBg, cLineNo)
	}
	n := row + 1
	if o.Relative && !isCur {
		n = row - p.CurLine
		if n < 0 {
			n = -n
		}
	}
	var sb strings.Builder
	var hd *screen.Diagnostic // the diagnostic shown at the end of the line
	if d, ok := core.HeadDiagnostic(pl.Diag); ok {
		hd = &d
	}
	mark := ""
	if o.GutterMark != nil {
		mark = o.GutterMark(row)
	}
	diagMark := ""
	for _, m := range pl.Marks {
		if m.Kind == screen.MarkDiag {
			diagMark = core.StyleColor(m.Style)
		}
	}
	// One cell: the thread of a pull request (mark) comes before the ◆ of a
	// mark of an agent, because clicking the cell opens the thread.
	if pl.Point {
		sb.WriteString(bgfg(lineBg, cPoint).Render("▌"))
	} else if mark != "" { // before the - of a deleted line, which its background shows too
		sb.WriteString(bgfg(lineBg, mark).Render("●"))
	} else if isDeletedLine(pl) {
		sb.WriteString(bgfg(lineBg, cDelSign).Render("-"))
	} else if pl.HasMark(screen.MarkNote) {
		sb.WriteString(bgfg(lineBg, cMark).Render("◆"))
	} else if diagMark != "" {
		sb.WriteString(bgfg(lineBg, diagMark).Render("●"))
	} else {
		sb.WriteString(bgfg(lineBg, cLineNo).Render(" "))
	}
	sb.WriteString(numSt.Render(fmt.Sprintf("%*d ", gw-2, n)))

	// the text of the line and the color of each rune ("" = none)
	var line []rune
	var lc []string
	for _, sp := range pl.Spans {
		c := core.StyleColor(sp.Style)
		for _, r := range sp.Text {
			line = append(line, r)
			lc = append(lc, c)
		}
	}
	var matchCols []int
	if len(q) > 0 {
		matchCols = core.MatchCols(line, q)
	}
	inMatch := func(col int) bool {
		for _, m := range matchCols {
			if col >= m && col < m+len(q) {
				return true
			}
		}
		return false
	}
	inSel := func(col int) bool {
		at := screen.Pos{Line: row, Col: col}
		for _, s := range p.Selections {
			if !core.PosLess(at, s.Start) && core.PosLess(at, s.End) {
				return true
			}
		}
		return false
	}
	isCursor := func(col int) bool {
		for _, c := range p.Cursors {
			if c.Line == row && c.Col == col {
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
	var segKey cellStyle
	segOpen := false
	flush := func() {
		if segOpen {
			sb.WriteString(styleFor(segKey).Render(seg.String()))
			seg.Reset()
			segOpen = false
		}
	}
	put := func(k cellStyle, s string) {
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
	cellBg := func(col int) string {
		switch {
		case inSel(col):
			return cSelection
		case inMatch(col):
			return cMatch
		}
		for _, m := range pl.Words {
			if col >= m.Start && col < m.End {
				if pl.Dim || pl.Point {
					return lineBg
				}
				if isDeletedLine(pl) {
					return cDelWordBg
				}
				return cAddWordBg
			}
		}
		return lineBg
	}
	for col := 0; col <= len(line) && drawn < textW; col++ {
		cursorHere := o.Focused && isCursor(col)
		var r rune = ' '
		rw := 1
		if col < len(line) {
			r = line[col]
			rw = core.RuneWidth(r, vis)
		} else if !cursorHere && !inSel(col) {
			break
		}
		fg := cEditorFg
		if col < len(lc) && lc[col] != "" {
			fg = lc[col]
		}
		if pl.Dim {
			fg = core.CurTheme.Dim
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
			fg = guideColor(bg)
		}
		cursor := ""
		if cursorHere {
			cursor = o.CursorColor
		}
		k := cellStyle{
			fg:     fg,
			bg:     bg,
			cursor: cursor,
			under:  under,
		}
		if r == '\t' || col == len(line) {
			for c := 0; c < rw; c++ {
				if vis+c >= scrollCol && drawn < textW {
					kk := k
					if c > 0 {
						kk.cursor = ""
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
			put(k, string(cells.VisibleRune(r)))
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
		put(cellStyle{
			fg:     guideColor(bg),
			bg:     bg,
			cursor: "",
			under:  "",
		}, ch)
		drawn++
	}
	flush()
	// inline diagnostic message (like Helix's inline diagnostics)
	if hd != nil && drawn+6 < textW {
		msg := "   ● " + cells.Visible(core.FirstLine(hd.Message))
		msg = cells.Fit(msg, textW-drawn)
		sb.WriteString(bgfg(lineBg, core.StyleColor(core.DiagStyle(hd.Severity))).Faint(true).Render(msg))
		drawn = textW
	}
	if drawn < textW {
		sb.WriteString(styleFor(cellStyle{
			fg:     cEditorFg,
			bg:     lineBg,
			cursor: "",
			under:  "",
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
	return bgfg(cMarkBg, cMark).Render(cells.Fit(lead+cells.Visible(note), w))
}

func renderWelcome(w, h int) []string {
	type row struct {
		text string
		head bool
	}
	msg := []row{{text: "shijimi", head: true}, {text: "", head: false}}
	msg = append(msg,
		row{text: i18n.T("help.vs.openfile"), head: false},
		row{text: i18n.T("help.vs.palette"), head: false},
		row{text: i18n.T("help.vs.tree"), head: false},
		row{text: i18n.T("help.vs.diffpr"), head: false},
		row{text: i18n.T("help.vs.diffhead"), head: false},
		row{text: i18n.T("help.vs.terminal"), head: false},
		row{text: i18n.T("help.vs.quit"), head: false},
	)
	out := make([]string, h)
	top := max(0, (h-len(msg))/2)
	for i := range out {
		out[i] = stEmpty.Render(strings.Repeat(" ", w))
	}
	for i, m := range msg {
		if top+i >= h {
			break
		}
		width := lipgloss.Width(m.text)
		pad := max(0, (w-34)/2)
		st := stWelcome
		if m.head {
			pad = max(0, (w-width)/2)
			st = stWelcomeH
		}
		out[top+i] = st.Render(cells.Fit(strings.Repeat(" ", pad)+m.text, w))
	}
	return out
}

// renderEditor draws the visible part of a buffer as exactly h lines of
// width w: the Pane of the buffer (BuildTextPane), drawn as cells.
func renderEditor(t *core.Tab, w, h int, o core.EditorOpts) []string {
	return drawTextPane(core.BuildTextPane(t, w, h, o.PaneOpts), w, h, o)
}

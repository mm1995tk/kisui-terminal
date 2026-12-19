package tui

import (
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
)

func (a *App) dvGeom(l layout) core.DiffGeom {
	w := max(0, l.rightW-1) // the last column is the change bar
	leftW, rightX, rightW := 0, l.rightX, w
	if a.core.SplitShown() {
		leftW = a.diffLeftWidth(w)
		rightX = l.rightX + leftW + 1
		rightW = w - leftW - 1
	}
	return core.DiffGeom{
		Top:    l.editY,
		H:      max(0, l.editH),
		RightX: rightX,
		RightW: rightW,
		BarX:   l.rightX + w,
		LeftW:  leftW,
	}
}

// cursorScreen returns the screen position of the cursor cell.
func (a *App) cursorScreen(t *core.Tab, l layout) (x, y int) {
	if lt := a.core.DiffLeft(t); lt != nil {
		if dv := a.core.DiffOf(t); dv != nil && len(dv.OldIdx) > 0 {
			g := a.dvGeom(l)
			lb := lt.Buf
			x = l.rightX + core.GutterWidthFor(len(dv.OldIdx)) + core.VisualCol(lb.Lines[lb.Cur.Row], lb.Cur.Col) - t.Buf.ScrollCol
			y = g.Top + dv.OldIdx[min(lb.Cur.Row, len(dv.OldIdx)-1)] - dv.Start(t.Buf.ScrollRow)
			return x, y
		}
	}
	return a.posScreen(t, l, t.Buf.Cur)
}

// posScreen is the screen cell of the character at p in t's buffer.
func (a *App) posScreen(t *core.Tab, l layout, p core.Pos) (x, y int) {
	b := t.Buf
	x = l.rightX + core.GutterWidth(b) + core.VisualCol(b.Lines[p.Row], p.Col) - b.ScrollCol
	y = l.editY + a.core.TextRowOf(t, p.Row)
	if dv := a.core.DiffOf(t); dv != nil {
		g := a.dvGeom(l)
		x += g.RightX - l.rightX
		y = g.Top + dv.NewIdx[min(b.Cur.Row, len(dv.NewIdx)-1)] - dv.Start(b.ScrollRow)
	}
	return x, y
}

// renderDiffText draws the diff view of t in the area l gives the file: its
// header, which takes the place of the title row (the title row would only
// repeat the file name), and the Panes (BuildDiffPanes) with the change bar.
func (a *App) renderDiffText(t *core.Tab, dv *core.DiffView, l layout, focused bool) (header string, body []string) {
	g := a.dvGeom(l)
	opts := a.core.EditorOpts(t, focused)
	panes := a.core.BuildDiffPanes(t, dv, g, opts.PaneOpts)
	cur := panes[len(panes)-1]
	header = drawDiffHeader(cur.Title, diffHint(dv), l.rightW, cur.Dim, a.core.Cfg.Editor.FileIcons)
	return header, drawDiff(panes, g, opts, a.core.CommentMark(t), a.core.DiffLeft(t) != nil, a.separator(l, input.ResizeDiff))
}

// diffMouseToCursor moves the cursor to the buffer line under (x, y) in a
// diff view. Rows that exist only on the base side snap to the next line.
func (a *App) diffMouseToCursor(t *core.Tab, dv *core.DiffView, l layout, row, col int, extend bool) bool {
	if lt := a.core.DiffLeft(t); lt != nil {
		return a.leftMouseToCursor(t, lt, dv, l, row, col, extend)
	}
	g := a.dvGeom(l)
	b := t.Buf
	// g is in screen cells; row and col count from the pane's corner.
	gTop, gLeft := g.Top-l.top, g.RightX-l.rightX
	// on text: a row that has a line on this side, right of the gutter
	onText := row >= gTop && row < gTop+g.H && col >= gLeft+core.GutterWidth(b)
	if onText {
		onText = dv.HasNew(dv.Start(b.ScrollRow) + row - gTop)
	}
	col = core.Clamp(col, gLeft, gLeft+g.RightW-1)
	if row < gTop {
		b.MoveLines(-1, extend)
	} else if row >= gTop+g.H {
		b.MoveLines(1, extend)
	}
	idx := core.Clamp(dv.Start(b.ScrollRow)+core.Clamp(row-gTop, 0, max(0, g.H-1)), 0, len(dv.Rows)-1)
	newRow := -1
	for i := idx; i < len(dv.Rows) && newRow < 0; i++ {
		newRow = dv.Rows[i].New
	}
	for i := idx; i >= 0 && newRow < 0; i-- {
		newRow = dv.Rows[i].New
	}
	if newRow < 0 {
		return false
	}
	vis := max(0, col-gLeft-core.GutterWidth(b)) + b.ScrollCol
	if extend {
		b.SetCursorDrag(newRow, vis)
	} else {
		b.StartDrag(newRow, vis)
	}
	a.core.FollowCursor()
	return onText
}

// leftMouseToCursor is diffMouseToCursor with the cursor on the left side lt:
// the base line under (row, col), the rows that exist only on the right side
// snapping to the next base line.
func (a *App) leftMouseToCursor(t, lt *core.Tab, dv *core.DiffView, l layout, row, col int, extend bool) bool {
	g := a.dvGeom(l)
	b := lt.Buf
	gTop := g.Top - l.top
	onText := row >= gTop && row < gTop+g.H && col >= core.GutterWidthFor(len(dv.OldIdx)) && col < g.LeftW
	if onText {
		onText = dv.HasOld(dv.Start(t.Buf.ScrollRow) + row - gTop)
	}
	col = core.Clamp(col, 0, max(0, g.LeftW-1))
	if row < gTop {
		b.MoveLines(-1, extend)
	} else if row >= gTop+g.H {
		b.MoveLines(1, extend)
	}
	idx := core.Clamp(dv.Start(t.Buf.ScrollRow)+core.Clamp(row-gTop, 0, max(0, g.H-1)), 0, len(dv.Rows)-1)
	oldRow := dv.NearestOld(idx)
	vis := max(0, col-core.GutterWidthFor(len(dv.OldIdx))) + t.Buf.ScrollCol
	if extend {
		b.SetCursorDrag(oldRow, vis)
	} else {
		b.StartDrag(oldRow, vis)
	}
	a.core.FollowCursor()
	return onText
}

// changesTitle is the title of the list of changes: the number of changed
// files and, for a pull request, how many are viewed, as much as fits beside
// the chip in w cells.
func changesTitle(l core.ChangesList, w int) string {
	title := fmt.Sprintf(" CHANGES (%d)", l.Files)
	if l.PR {
		if long := title + fmt.Sprintf("  viewed %d/%d", l.Viewed, l.Files); ansi.StringWidth(long+l.Base+" ") <= w {
			return long
		}
		title += fmt.Sprintf(" ✓%d/%d", l.Viewed, l.Files)
	}
	return title
}

// statusLetter is the letter of a file's status in the list and its style.
func statusLetter(status string) (string, screen.Style) {
	switch status {
	case "added":
		return "A", screen.StyleDiffAddSign
	case "deleted":
		return "D", screen.StyleDiffDelSign
	case "renamed":
		return "R", screen.StyleGitRenamed
	case "binary":
		return "B", screen.StyleLineNo
	}
	return "M", screen.StyleDirty
}

// drawChanges draws the list of changed files as h lines of w cells.
func drawChanges(l core.ChangesList, w, h int, focused, lit bool) []string {
	out := make([]string, 0, h)
	chip := l.Base + " "
	title := changesTitle(l, w)
	tw := max(0, w-ansi.StringWidth(chip))
	if lit { // the title row is the border with the explorer, and it is being moved
		out = append(out, stSideTitleLit.Render(cells.Fit(title, tw)+cells.Fit(chip, w-tw)))
	} else {
		out = append(out, stSideTitle.Render(cells.Fit(title, tw))+bgfg(cSideBg, cAccent).Bold(true).Render(cells.Fit(chip, w-tw)))
	}
	for i := range max(0, h-1) {
		if i >= len(l.Rows) {
			msg := ""
			if i == 0 && l.Total == 0 {
				switch {
				case l.Loading:
					msg = i18n.T("gd.loading")
				case !l.Err.IsZero():
					msg = i18n.T("gd.error") + cells.Visible(tr(l.Err))
				default:
					msg = i18n.T("gd.nochanges")
				}
			}
			out = append(out, stSide.Render(cells.Fit(msg, w)))
			continue
		}
		row := l.Rows[i]
		indent := " " + strings.Repeat("  ", row.Depth)
		bg := cSideBg
		if row.Selected {
			bg = cListSelUnf
			if focused {
				bg = cListSel
			}
		}
		if row.Dir {
			mark := "▾ "
			if row.Closed {
				mark = "▸ "
			}
			out = append(out, bgfg(bg, core.CurTheme.SubSel).Render(cells.Fit(indent+mark+cells.Visible(row.Name), w)))
			continue
		}
		letter, style := statusLetter(row.Status)
		col := core.StyleColor(style)
		name := cells.Visible(row.Name)
		if row.Stale {
			name += " ✎"
		}
		add, del := fmt.Sprintf(" +%d", row.Added), fmt.Sprintf(" -%d ", row.Deleted)
		viewed, notes, marks := " ", "", ""
		if row.Viewed {
			viewed = "✓"
		}
		if row.Threads > 0 {
			notes = fmt.Sprintf(" ●%d", row.Threads)
		}
		if row.Marks > 0 {
			marks = fmt.Sprintf(" ◆%d", row.Marks)
		}
		nameW := max(0, w-ansi.StringWidth(indent)-2-ansi.StringWidth(notes+marks+add+del))
		line := bgfg(bg, cAddSign).Render(viewed) + bgfg(bg, cSideFg).Render(indent[1:]) + bgfg(bg, col).Bold(true).Render(letter) +
			bgfg(bg, cSideFg).Render(" "+cells.Fit(name, nameW)) + bgfg(bg, core.CurTheme.Renamed).Render(notes) +
			bgfg(bg, cMark).Render(marks) + bgfg(bg, cAddSign).Render(add) + bgfg(bg, cDelSign).Render(del)
		out = append(out, fitStyled(line, w, bgfg(bg, cSideFg)))
	}
	return out
}

// changeBar draws the bar of a diff Pane h cells high.
func changeBar(d *screen.DiffInfo, h int, dim bool) []string {
	out := scrollBar(d.Rows, d.Top, h, d.Hunks)
	if dim { // HEAD has drifted from its remote: the marks lose their colors
		for i, k := range core.BarKinds(d.Rows, h, d.Hunks) {
			if k == screen.MarkAdded || k == screen.MarkDeleted || k == screen.MarkModified {
				lo, hi := core.BarRange(i, h, d.Rows)
				bg := cEditorBg
				if hi > d.Top && lo < d.Top+h {
					bg = cBarView
				}
				out[i] = bgfg(bg, core.CurTheme.Dim).Render("▐")
			}
		}
	}
	return out
}

// scrollBar draws a bar h cells high over total rows of which the h from top
// are on screen: a lighter background over the rows on screen and a mark per
// change in hunks (none for a plain file or Markdown preview). All three
// views draw their bar with it.
func scrollBar(total, top, h int, hunks []screen.Hunk) []string {
	kinds := core.BarKinds(total, h, hunks)
	out := make([]string, h)
	for i, k := range kinds {
		lo, hi := core.BarRange(i, h, total)
		bg := cEditorBg
		if hi > top && lo < top+h {
			bg = cBarView
		}
		switch k {
		case screen.MarkAdded:
			out[i] = bgfg(bg, cAddSign).Render("▐")
		case screen.MarkDeleted:
			out[i] = bgfg(bg, cDelSign).Render("▐")
		case screen.MarkModified:
			out[i] = bgfg(bg, cModSign).Render("▐")
		case screen.MarkNone, screen.MarkDiag, screen.MarkNote:
			out[i] = bgfg(bg, cEditorFg).Render(" ")
		}
	}
	return out
}

// diffHintWidth is the width the hint takes in the header of a diff.
func diffHintWidth(hint string) int {
	if hint == "" {
		return 0
	}
	return ansi.StringWidth(hint) + 1
}

// diffHint is the hint at the right of the header of a diff (nothing for one
// pane: there is nothing to switch).
func diffHint(dv *core.DiffView) string {
	if dv.Single {
		return ""
	}
	return i18n.T("gd.splittoggle")
}

// drawDiffHeader draws the header row of a diff: the file name with what was
// added and deleted, the review note and the hint, w cells wide.
func drawDiffHeader(title screen.Title, hint string, w int, dim, icons bool) string {
	name := " " + cells.Visible(title.Text)
	if title.Dirty {
		name += " ●"
	}
	stats := fmt.Sprintf("  +%d", title.Added)
	dels := fmt.Sprintf(" -%d", title.Deleted)
	tag := ""
	if title.ReadOnly { // the right side is HEAD
		tag = i18n.T("gd.readonlytag")
	}
	noteFg := core.CurTheme.Renamed
	if title.NoteWarn {
		noteFg = core.CurTheme.DiagWarn
	}
	addFg, delFg, nameFg := cAddSign, cDelSign, core.CurTheme.Strong
	if dim { // HEAD has drifted from its remote: gray, with no color of its own
		addFg, delFg, nameFg = core.CurTheme.Dim, core.CurTheme.Dim, core.CurTheme.Dim
	}
	hw := diffHintWidth(hint)
	bw := titleCopyWidth(&title, w-hw, icons) // the icon before the name
	w -= bw
	nw := max(0, min(ansi.StringWidth(name), w-hw-ansi.StringWidth(stats+dels+tag)))
	head := bgfg(cTabBarBg, nameFg).Bold(true).Render(ansi.Truncate(name, nw, "…")) +
		bgfg(cTabBarBg, addFg).Render(stats) + bgfg(cTabBarBg, delFg).Render(dels) +
		bgfg(cTabBarBg, core.CurTheme.Dim).Render(tag) +
		bgfg(cTabBarBg, noteFg).Render(tr(title.Note))
	return copyButton(&title, bw, icons) + fitStyled(head, max(0, w-hw), bgfg(cTabBarBg, core.CurTheme.Strong)) +
		bgfg(cTabBarBg, core.CurTheme.Dim).Render(cells.Fit(" "+hint, hw))
}

// drawDiff draws the rows of the Panes of a diff (the last one is the current
// side and has the change bar) as g.H lines, with sep between two panes.
// mark gives the color of the ● of a display row of the diff in the pane of
// the base (left) or the other one, "" for none (core.CommentMark; nil is no
// marks): the two sides number their lines apart, so a mark is asked for by
// the row and the pane, not by a line number.
func drawDiff(panes []screen.Pane, g core.DiffGeom, o core.EditorOpts, mark func(idx int, left bool) string, leftFocus bool, sep string) []string {
	cur := panes[len(panes)-1]
	two := len(panes) == 2
	bar := changeBar(cur.Diff, g.H, cur.Dim)
	ro, lo := o, o // the cursor is on one side only
	ro.Focused, lo.Focused = o.Focused && !leftFocus, o.Focused && leftFocus
	idx := 0 // the display row being drawn
	if mark != nil {
		ro.GutterMark = func(int) string { return mark(idx, false) }
		lo.GutterMark = func(int) string { return mark(idx, true) }
	}
	ld := newLineDrawer(cur, g.RightW, ro)
	var lld lineDrawer
	if two {
		ld.fadeCur, lld = leftFocus, newLineDrawer(panes[0], g.LeftW, lo).fading(!leftFocus)
	}
	width := g.RightW
	if two {
		width += g.LeftW + 1
	}
	out := make([]string, 0, g.H)
	for i := range g.H {
		if i >= len(cur.Lines) {
			out = append(out, stEmpty.Render(cells.Fit("", width))+bar[i])
			continue
		}
		pl := cur.Lines[i]
		idx = cur.Diff.Top + i
		var line string
		if pl.Blank || isDeletedLine(pl) { // the deleted lines of a unified diff
			line = drawOldLine(cur, pl, g.RightW, ro.GutterMark)
		} else {
			line = ld.draw(pl)
		}
		if two {
			ol := panes[0].Lines[i]
			if ol.Blank {
				line = drawOldLine(panes[0], ol, g.LeftW, nil) + sep + line
			} else {
				line = lld.draw(ol) + sep + line
			}
		}
		out = append(out, line+bar[i])
	}
	return out
}

// drawOldLine draws pl, a line of the base (or the space where the base has
// none), w cells wide. mark gives the color of the ● of the line (a review
// thread on it), which takes the place of the sign; nil is no marks.
func drawOldLine(p screen.Pane, pl screen.Line, w int, mark func(row int) string) string {
	if pl.Blank {
		return bgfg(cSideBg, cLineNo).Render(cells.Fit("", w))
	}
	gw := core.GutterWidthFor(p.Viewport.Total)
	bg, sc, sign := cEditorBg, cLineNo, " "
	if isDeletedLine(pl) {
		bg, sc, sign = cDelBg, cDelSign, "-"
	}
	spans, words, wordBg := pl.Spans, pl.Words, cDelWordBg
	if pl.Dim { // HEAD has drifted from its remote: gray text and gray rows
		if isDeletedLine(pl) {
			bg = cSideBg
		}
		sc, words, wordBg = core.CurTheme.Dim, nil, bg
		spans = make([]screen.Span, len(pl.Spans))
		for i, sp := range pl.Spans {
			spans[i] = screen.Span{
				Text:      sp.Text,
				Style:     screen.StyleDim,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}
		}
	}
	if mark != nil && mark(pl.No) != "" {
		sc, sign = mark(pl.No), "●"
	}
	gutter := bgfg(bg, sc).Render(sign) + bgfg(bg, cLineNo).Render(fmt.Sprintf("%*d ", gw-2, pl.No+1))
	return gutter + drawSpans(spans, bg, words, wordBg, w-gw, p.Viewport.Left)
}

// drawCompareBar draws the line above everything in diff mode: what is
// compared with what, the left side <- the right side. pr is the pull request
// whose base is the left side, nil for HEAD; branch is the one checked out;
// right is the right side (core.RightWork or core.RightHead).
func drawCompareBar(branch string, pr *core.PrInfo, right string, w int) string {
	bg := cTabBarBg
	dim := bgfg(bg, core.CurTheme.Dim)
	text := bgfg(bg, cEditorFg)
	strong := bgfg(bg, core.CurTheme.Strong).Bold(true)
	var sb strings.Builder
	sb.WriteString(text.Render(" "))
	rightSide := text.Render(i18n.T("gd.worktree"))
	if branch != "" {
		rightSide = text.Render(fmt.Sprintf(i18n.T("gd.worktreebranch"), cells.Visible(branch)))
	}
	if right == core.RightHead {
		rightSide = strong.Render("HEAD") + dim.Render(i18n.T("gd.readonlyside"))
	}
	if pr != nil {
		sb.WriteString(bgfg(core.CurTheme.Renamed, core.CurTheme.CursorFg).Bold(true).Render(fmt.Sprintf(" PR #%d ", pr.Number)))
		sb.WriteString(strong.Render(" " + cells.Visible(pr.Title)))
		state, col := pr.State, cAddSign
		switch {
		case pr.IsDraft && pr.State == "OPEN":
			state, col = "DRAFT", core.CurTheme.Dim
		case pr.State == "MERGED":
			col = core.CurTheme.Renamed
		case pr.State == "CLOSED":
			col = cDelSign
		}
		sb.WriteString(text.Render("  "))
		sb.WriteString(bgfg(bg, col).Bold(true).Render(cells.Visible(state)))
		if pr.Author.Login != "" {
			sb.WriteString(dim.Render("  @" + cells.Visible(pr.Author.Login)))
		}
		sb.WriteString(dim.Render(i18n.T("gd.comparing")))
		sb.WriteString(strong.Render(cells.Visible(pr.BaseRefName)))
		sb.WriteString(text.Render(i18n.T("gd.prbase")))
	} else {
		sb.WriteString(bgfg(cAccent, core.CurTheme.AccentFg).Bold(true).Render(" DIFF "))
		sb.WriteString(dim.Render(i18n.T("gd.comparing")))
		sb.WriteString(strong.Render("HEAD"))
		sb.WriteString(text.Render(" ← "))
	}
	sb.WriteString(rightSide)
	// how to close it, at the right end when it fits
	hint := dim.Render(i18n.T("gd.bar.closekey")) + strong.Render(i18n.T("gd.bar.closeop")) + text.Render(" ")
	if pad := w - ansi.StringWidth(sb.String()) - ansi.StringWidth(hint); pad > 0 {
		return sb.String() + text.Render(strings.Repeat(" ", pad)) + hint
	}
	return fitStyled(sb.String(), w, text)
}

// drawDiffHelp draws the keys of diff mode (DiffHelp) on the line below it.
func drawDiffHelp(help string, w int) string {
	return bgfg(cSideBg, core.CurTheme.Dim).Render(cells.Fit(help, w))
}

// changedLine reports whether pl is a line of a change on the current side of
// a diff (drawn on the added background).
func changedLine(pl screen.Line) bool {
	for _, m := range pl.Marks {
		if m.Kind == screen.MarkAdded || m.Kind == screen.MarkModified {
			return true
		}
	}
	return false
}

func isDeletedLine(pl screen.Line) bool { return pl.HasMark(screen.MarkDeleted) }

// drawSpans draws spans on bg, w cells wide. The runes inside words get
// wordBg instead. The first skip cells of the line are left out (a sideways
// scroll).
func drawSpans(spans []screen.Span, bg string, words []screen.Cols, wordBg string, w, skip int) string {
	if w <= 0 {
		return ""
	}
	var sb strings.Builder
	used, idx, col := 0, 0, 0 // cells drawn, rune index into the line, cells passed
	var run strings.Builder
	var runKey cellStyle
	flush := func() {
		if run.Len() > 0 {
			sb.WriteString(styleFor(runKey).Render(run.String()))
			run.Reset()
		}
	}
	// emit draws s in fg and reports whether there is room for more.
	emit := func(s, fg string) bool {
		// by grapheme cluster, measured as the terminal draws it
		for g := uniseg.NewGraphemes(s); g.Next(); {
			cell := bg
			for _, wd := range words {
				if idx >= wd.Start && idx < wd.End {
					cell = wordBg
					break
				}
			}
			idx += len(g.Runes())
			ch := g.Str()
			if ch == "\t" {
				ch = "    "
			} else {
				ch = cells.Visible(ch) // the base comes from git: its control characters are drawn as text
			}
			cw := ansi.StringWidth(ch)
			if cw == 0 && skip > 0 && used == 0 { // a combining mark of the rune left of the view
				continue
			}
			if col < skip { // left of the view; a wide rune cut by the edge leaves blanks
				col += cw
				if col <= skip {
					continue
				}
				ch = strings.Repeat(" ", col-skip)
				cw = col - skip
			}
			if used+cw > w {
				return false
			}
			if k := (cellStyle{
				fg:     fg,
				bg:     cell,
				cursor: "",
				under:  "",
			}); k != runKey {
				flush()
				runKey = k
			}
			run.WriteString(ch)
			used += cw
		}
		return used < w
	}
	for _, sp := range spans {
		fg := core.StyleColor(sp.Style)
		if fg == "" {
			fg = cEditorFg
		}
		if !emit(sp.Text, fg) {
			break
		}
	}
	flush()
	if used < w {
		sb.WriteString(styleFor(cellStyle{
			fg:     cEditorFg,
			bg:     bg,
			cursor: "",
			under:  "",
		}).Render(strings.Repeat(" ", w-used)))
	}
	return sb.String()
}

// highlightText draws text with syntax colors on bg, w cells wide (LexSpans
// drawn by drawSpans). The runes inside spans get markBg instead.
func highlightText(text string, lex chroma.Lexer, bg string, spans []core.DiffSpan, markBg string, w, skip int) string {
	return drawSpans(core.LexSpans(text, lex), bg, core.ColsOf(spans), markBg, w, skip)
}

// drawDriftBand draws the band under the compare bar that says why a side that
// is HEAD is gray: HEAD has drifted from its remote.
func drawDriftBand(text string, w int) string {
	st := bgfg(core.CurTheme.DiagWarn, cEditorBg).Bold(true)
	return st.Render(cells.Fit(" ⚠ "+text, w))
}

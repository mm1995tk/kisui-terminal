package draw

import (
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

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
func statusLetter(status string) (string, core.Style) {
	switch status {
	case "added":
		return "A", core.StyleDiffAddSign
	case "deleted":
		return "D", core.StyleDiffDelSign
	case "renamed":
		return "R", core.StyleGitRenamed
	case "binary":
		return "B", core.StyleLineNo
	}
	return "M", core.StyleDirty
}

// Changes draws the list of changed files as h lines of w cells.
func Changes(l core.ChangesList, w, h int, focused, lit bool) []string {
	out := make([]string, 0, h)
	chip := l.Base + " "
	title := changesTitle(l, w)
	tw := max(0, w-ansi.StringWidth(chip))
	if lit { // the title row is the border with the explorer, and it is being moved
		out = append(out, theme.StSideTitleLit.Render(core.FitCells(title, tw)+core.FitCells(chip, w-tw)))
	} else {
		out = append(out, theme.StSideTitle.Render(core.FitCells(title, tw))+theme.BgFg(theme.CSideBg, theme.CAccent).Bold(true).Render(core.FitCells(chip, w-tw)))
	}
	for i := range max(0, h-1) {
		if i >= len(l.Rows) {
			msg := ""
			if i == 0 && l.Total == 0 {
				switch {
				case l.Loading:
					msg = i18n.T("gd.loading")
				case !l.Err.IsZero():
					msg = i18n.T("gd.error") + core.VisibleText(i18n.Text(l.Err))
				default:
					msg = i18n.T("gd.nochanges")
				}
			}
			out = append(out, theme.StSide.Render(core.FitCells(msg, w)))
			continue
		}
		row := l.Rows[i]
		indent := " " + strings.Repeat("  ", row.Depth)
		bg := theme.CSideBg
		if row.Selected {
			bg = theme.CListSelUnf
			if focused {
				bg = theme.CListSel
			}
		}
		if row.Dir {
			mark := "▾ "
			if row.Closed {
				mark = "▸ "
			}
			out = append(out, theme.BgFg(bg, core.CurTheme().SubSel).Render(core.FitCells(indent+mark+core.VisibleText(row.Name), w)))
			continue
		}
		letter, style := statusLetter(row.Status)
		col := core.StyleColor(style)
		name := core.VisibleText(row.Name)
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
		line := theme.BgFg(bg, theme.CAddSign).Render(viewed) + theme.BgFg(bg, theme.CSideFg).Render(indent[1:]) + theme.BgFg(bg, col).Bold(true).Render(letter) +
			theme.BgFg(bg, theme.CSideFg).Render(" "+core.FitCells(name, nameW)) + theme.BgFg(bg, core.CurTheme().Renamed).Render(notes) +
			theme.BgFg(bg, theme.CMark).Render(marks) + theme.BgFg(bg, theme.CAddSign).Render(add) + theme.BgFg(bg, theme.CDelSign).Render(del)
		out = append(out, theme.FitStyled(line, w, theme.BgFg(bg, theme.CSideFg)))
	}
	return out
}

// changeBar draws the bar of a diff Pane h cells high.
func changeBar(d *core.DiffInfo, h int, dim bool) []string {
	out := ScrollBar(d.Rows, d.Top, h, d.Hunks)
	if dim { // HEAD has drifted from its remote: the marks lose their colors
		for i, k := range core.BarKinds(d.Rows, h, d.Hunks) {
			if k == core.MarkAdded || k == core.MarkDeleted || k == core.MarkModified {
				lo, hi := core.BarRange(i, h, d.Rows)
				bg := theme.CEditorBg
				if hi > d.Top && lo < d.Top+h {
					bg = theme.CBarView
				}
				out[i] = theme.BgFg(bg, core.CurTheme().Dim).Render("▐")
			}
		}
	}
	return out
}

// ScrollBar draws a bar h cells high over total rows of which the h from top
// are on screen: a lighter background over the rows on screen and a mark per
// change in hunks (none for a plain file or Markdown preview). All three
// views draw their bar with it.
func ScrollBar(total, top, h int, hunks []core.Hunk) []string {
	kinds := core.BarKinds(total, h, hunks)
	out := make([]string, h)
	for i, k := range kinds {
		lo, hi := core.BarRange(i, h, total)
		bg := theme.CEditorBg
		if hi > top && lo < top+h {
			bg = theme.CBarView
		}
		switch k {
		case core.MarkAdded:
			out[i] = theme.BgFg(bg, theme.CAddSign).Render("▐")
		case core.MarkDeleted:
			out[i] = theme.BgFg(bg, theme.CDelSign).Render("▐")
		case core.MarkModified:
			out[i] = theme.BgFg(bg, theme.CModSign).Render("▐")
		case core.MarkNone, core.MarkDiag, core.MarkNote:
			out[i] = theme.BgFg(bg, theme.CEditorFg).Render(" ")
		}
	}
	return out
}

// DiffHintWidth is the width the hint takes in the header of a diff.
func DiffHintWidth(hint string) int {
	if hint == "" {
		return 0
	}
	return ansi.StringWidth(hint) + 1
}

// DiffHint is the hint at the right of the header of a diff (nothing for one
// pane: there is nothing to switch).
func DiffHint(dv *core.DiffView) string {
	if dv.Single {
		return ""
	}
	return i18n.T("gd.splittoggle")
}

// DiffHeader draws the header row of a diff: the file name with what was
// added and deleted, the review note and the hint, w cells wide.
func DiffHeader(title core.Title, hint string, w int, dim, icons bool) string {
	name := " " + core.VisibleText(title.Text)
	if title.Dirty {
		name += " ●"
	}
	stats := fmt.Sprintf("  +%d", title.Added)
	dels := fmt.Sprintf(" -%d", title.Deleted)
	tag := ""
	if title.ReadOnly { // the right side is HEAD
		tag = i18n.T("gd.readonlytag")
	}
	noteFg := core.CurTheme().Renamed
	if title.NoteWarn {
		noteFg = core.CurTheme().DiagWarn
	}
	addFg, delFg, nameFg := theme.CAddSign, theme.CDelSign, core.CurTheme().Strong
	if dim { // HEAD has drifted from its remote: gray, with no color of its own
		addFg, delFg, nameFg = core.CurTheme().Dim, core.CurTheme().Dim, core.CurTheme().Dim
	}
	hw := DiffHintWidth(hint)
	bw := TitleCopyWidth(&title, w-hw, icons) // the icon before the name
	w -= bw
	nw := max(0, min(ansi.StringWidth(name), w-hw-ansi.StringWidth(stats+dels+tag)))
	head := theme.BgFg(theme.CTabBarBg, nameFg).Bold(true).Render(ansi.Truncate(name, nw, "…")) +
		theme.BgFg(theme.CTabBarBg, addFg).Render(stats) + theme.BgFg(theme.CTabBarBg, delFg).Render(dels) +
		theme.BgFg(theme.CTabBarBg, core.CurTheme().Dim).Render(tag) +
		theme.BgFg(theme.CTabBarBg, noteFg).Render(i18n.Text(title.Note))
	return copyButton(&title, bw, icons) + theme.FitStyled(head, max(0, w-hw), theme.BgFg(theme.CTabBarBg, core.CurTheme().Strong)) +
		theme.BgFg(theme.CTabBarBg, core.CurTheme().Dim).Render(core.FitCells(" "+hint, hw))
}

// Diff draws the rows of the Panes of a diff (the last one is the current
// side and has the change bar) as g.H lines, with sep between two panes.
// mark gives the color of the ● of a display row of the diff in the pane of
// the base (left) or the other one, "" for none (core.CommentMark; nil is no
// marks): the two sides number their lines apart, so a mark is asked for by
// the row and the pane, not by a line number.
func Diff(panes []core.Pane, g core.DiffGeom, o core.EditorOpts, mark func(idx int, left bool) string, leftFocus bool, sep string) []string {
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
	ld := NewLineDrawer(cur, g.RightW, ro)
	var lld LineDrawer
	if two {
		ld.fadeCur, lld = leftFocus, NewLineDrawer(panes[0], g.LeftW, lo).fading(!leftFocus)
	}
	width := g.RightW
	if two {
		width += g.LeftW + 1
	}
	out := make([]string, 0, g.H)
	for i := range g.H {
		if i >= len(cur.Lines) {
			out = append(out, theme.StEmpty.Render(core.FitCells("", width))+bar[i])
			continue
		}
		pl := cur.Lines[i]
		idx = cur.Diff.Top + i
		var line string
		if pl.Blank || IsDeletedLine(pl) { // the deleted lines of a unified diff
			line = OldLine(cur, pl, g.RightW, ro.GutterMark)
		} else {
			line = ld.Draw(pl)
		}
		if two {
			ol := panes[0].Lines[i]
			if ol.Blank {
				line = OldLine(panes[0], ol, g.LeftW, nil) + sep + line
			} else {
				line = lld.Draw(ol) + sep + line
			}
		}
		out = append(out, line+bar[i])
	}
	return out
}

// OldLine draws pl, a line of the base (or the space where the base has
// none), w cells wide. mark gives the color of the ● of the line (a review
// thread on it), which takes the place of the sign; nil is no marks.
func OldLine(p core.Pane, pl core.PaneLine, w int, mark func(row int) string) string {
	if pl.Blank {
		return theme.BgFg(theme.CSideBg, theme.CLineNo).Render(core.FitCells("", w))
	}
	gw := core.GutterWidthFor(p.Viewport.Total)
	bg, sc, sign := theme.CEditorBg, theme.CLineNo, " "
	if IsDeletedLine(pl) {
		bg, sc, sign = theme.CDelBg, theme.CDelSign, "-"
	}
	spans, words, wordBg := pl.Spans, pl.Words, theme.CDelWordBg
	if pl.Dim { // HEAD has drifted from its remote: gray text and gray rows
		if IsDeletedLine(pl) {
			bg = theme.CSideBg
		}
		sc, words, wordBg = core.CurTheme().Dim, nil, bg
		spans = make([]core.Span, len(pl.Spans))
		for i, sp := range pl.Spans {
			spans[i] = core.Span{
				Text:      sp.Text,
				Style:     core.StyleDim,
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
	gutter := theme.BgFg(bg, sc).Render(sign) + theme.BgFg(bg, theme.CLineNo).Render(fmt.Sprintf("%*d ", gw-2, pl.No+1))
	return gutter + drawSpans(spans, bg, words, wordBg, w-gw, p.Viewport.Left)
}

// CompareBar draws the line above everything in diff mode: what is
// compared with what, the left side <- the right side. pr is the pull request
// whose base is the left side, nil for HEAD; branch is the one checked out;
// right is the right side (core.RightWork or core.RightHead).
func CompareBar(branch string, pr *core.PrInfo, right string, w int) string {
	bg := theme.CTabBarBg
	dim := theme.BgFg(bg, core.CurTheme().Dim)
	text := theme.BgFg(bg, theme.CEditorFg)
	strong := theme.BgFg(bg, core.CurTheme().Strong).Bold(true)
	var sb strings.Builder
	sb.WriteString(text.Render(" "))
	rightSide := text.Render(i18n.T("gd.worktree"))
	if branch != "" {
		rightSide = text.Render(fmt.Sprintf(i18n.T("gd.worktreebranch"), core.VisibleText(branch)))
	}
	if right == core.RightHead {
		rightSide = strong.Render("HEAD") + dim.Render(i18n.T("gd.readonlyside"))
	}
	if pr != nil {
		sb.WriteString(theme.BgFg(core.CurTheme().Renamed, core.CurTheme().CursorFg).Bold(true).Render(fmt.Sprintf(" PR #%d ", pr.Number)))
		sb.WriteString(strong.Render(" " + core.VisibleText(pr.Title)))
		state, col := pr.State, theme.CAddSign
		switch {
		case pr.IsDraft && pr.State == "OPEN":
			state, col = "DRAFT", core.CurTheme().Dim
		case pr.State == "MERGED":
			col = core.CurTheme().Renamed
		case pr.State == "CLOSED":
			col = theme.CDelSign
		}
		sb.WriteString(text.Render("  "))
		sb.WriteString(theme.BgFg(bg, col).Bold(true).Render(core.VisibleText(state)))
		if pr.Author.Login != "" {
			sb.WriteString(dim.Render("  @" + core.VisibleText(pr.Author.Login)))
		}
		sb.WriteString(dim.Render(i18n.T("gd.comparing")))
		sb.WriteString(strong.Render(core.VisibleText(pr.BaseRefName)))
		sb.WriteString(text.Render(i18n.T("gd.prbase")))
	} else {
		sb.WriteString(theme.BgFg(theme.CAccent, core.CurTheme().AccentFg).Bold(true).Render(" DIFF "))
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
	return theme.FitStyled(sb.String(), w, text)
}

// DiffHelp draws the keys of diff mode (DiffHelp) on the line below it.
func DiffHelp(help string, w int) string {
	return theme.BgFg(theme.CSideBg, core.CurTheme().Dim).Render(core.FitCells(help, w))
}

// ChangedLine reports whether pl is a line of a change on the current side of
// a diff (drawn on the added background).
func ChangedLine(pl core.PaneLine) bool {
	for _, m := range pl.Marks {
		if m.Kind == core.MarkAdded || m.Kind == core.MarkModified {
			return true
		}
	}
	return false
}

func IsDeletedLine(pl core.PaneLine) bool { return pl.HasMark(core.MarkDeleted) }

// drawSpans draws spans on bg, w cells wide. The runes inside words get
// wordBg instead. The first skip cells of the line are left out (a sideways
// scroll).
func drawSpans(spans []core.Span, bg string, words []core.Cols, wordBg string, w, skip int) string {
	if w <= 0 {
		return ""
	}
	var sb strings.Builder
	used, idx, col := 0, 0, 0 // cells drawn, rune index into the line, cells passed
	var run strings.Builder
	var runKey theme.CellStyle
	flush := func() {
		if run.Len() > 0 {
			sb.WriteString(theme.StyleFor(runKey).Render(run.String()))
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
				ch = core.VisibleText(ch) // the base comes from git: its control characters are drawn as text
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
			if k := (theme.CellStyle{
				Fg:     fg,
				Bg:     cell,
				Cursor: "",
				Under:  "",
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
			fg = theme.CEditorFg
		}
		if !emit(sp.Text, fg) {
			break
		}
	}
	flush()
	if used < w {
		sb.WriteString(theme.StyleFor(theme.CellStyle{
			Fg:     theme.CEditorFg,
			Bg:     bg,
			Cursor: "",
			Under:  "",
		}).Render(strings.Repeat(" ", w-used)))
	}
	return sb.String()
}

// HighlightText draws text with syntax colors on bg, w cells wide (LexSpans
// drawn by drawSpans). The runes inside spans get markBg instead.
func HighlightText(text string, lex chroma.Lexer, bg string, spans []core.DiffSpan, markBg string, w, skip int) string {
	return drawSpans(core.LexSpans(text, lex), bg, core.ColsOf(spans), markBg, w, skip)
}

// DriftBand draws the band under the compare bar that says why a side that
// is HEAD is gray: HEAD has drifted from its remote.
func DriftBand(text string, w int) string {
	st := theme.BgFg(core.CurTheme().DiagWarn, theme.CEditorBg).Bold(true)
	return st.Render(core.FitCells(" ⚠ "+text, w))
}

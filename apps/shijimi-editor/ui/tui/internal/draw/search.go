package draw

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// styledRunes renders rs[from:] in exactly w cells. colors gives per-rune
// foregrounds ("" = fg); spans are highlighted as matches.
func styledRunes(rs []rune, colors []string, from, w int, bg, fg string, spans [][2]int) string {
	type look struct{ fg, bg string }
	var sb, run strings.Builder
	var cur look
	used := 0
	flush := func() {
		if run.Len() > 0 {
			sb.WriteString(theme.BgFg(cur.bg, cur.fg).Render(run.String()))
			run.Reset()
		}
	}
	for i := max(0, from); i < len(rs); i++ {
		r := rs[i]
		if r == '\t' {
			r = ' '
		}
		r = core.VisibleRune(r)
		rw := ansi.StringWidth(string(r))
		if used+rw > w {
			break
		}
		lf, lb := fg, bg
		if i < len(colors) && colors[i] != "" {
			lf = colors[i]
		}
		for _, sp := range spans {
			if i >= sp[0] && i < sp[1] {
				lb = theme.CMatch
			}
		}
		l := look{fg: lf, bg: lb}
		if l != cur {
			flush()
			cur = l
		}
		run.WriteRune(r)
		used += rw
	}
	flush()
	if used < w {
		sb.WriteString(theme.BgFg(bg, fg).Render(strings.Repeat(" ", w-used)))
	}
	return sb.String()
}

func statusLine(s *core.SearchPanel) string {
	switch {
	case s.Res.Err != nil:
		return theme.BgFg(theme.CPaletteBg, theme.CError).Render(" " + core.FirstLine(s.Res.Err.Error()))
	case s.In[core.FQuery].Value() == "":
		return theme.StPaletteDim.Render(i18n.T("search.needquery"))
	case s.Busy:
		return theme.StPaletteDim.Render(i18n.T("search.searching"))
	}
	more := ""
	if s.Res.Truncated {
		more = i18n.T("search.more")
	}
	out := fmt.Sprintf(i18n.T("search.summary"), s.Res.Files, len(s.Res.Hits), more)
	if target, skipped := s.Counts(); s.In[core.FRepl].Value() != "" || skipped > 0 {
		out += fmt.Sprintf(i18n.T("search.replacetargets"), target, skipped)
	}
	return theme.StPalette.Render(out)
}

// togglesLine is the toggles of the search window, each after the key that
// switches it (SearchToggleKeys).
func togglesLine(s *core.SearchPanel) string {
	keys := core.SearchToggleKeys()
	on := []bool{s.CaseSens, s.Word, s.Regex, s.KeepCase}
	names := []string{i18n.T("search.opt.case"), i18n.T("search.opt.word"), i18n.T("search.opt.regex"), i18n.T("search.opt.preserve")}
	var out strings.Builder
	out.WriteString(theme.StPalette.Render(" "))
	for i, name := range names {
		if i > 0 {
			out.WriteString(theme.StPalette.Render("  "))
		}
		look := theme.StPaletteDim
		if on[i] {
			look = theme.StPaletteSel
		}
		out.WriteString(theme.StPaletteHi.Render(core.KeyName(keys[i])))
		out.WriteString(theme.StPalette.Render(" "))
		out.WriteString(look.Render(name))
	}
	return out.String()
}

// fieldBox draws input field i as a three-row box whose top edge carries the
// label. The focused field gets a bold border in the strong colour.
func fieldBox(s *core.SearchPanel, i, w int) [3]string {
	bd := theme.BgFg(theme.CPaletteBg, theme.CBorder)
	if i == s.Field {
		bd = theme.BgFg(theme.CPaletteBg, core.CurTheme().Strong).Bold(true)
	}
	title := " " + i18n.Text(core.SearchLabels()[i]) + " "
	// The width of the input is set in fit.
	body := ViewField(&s.In[i], InputStyleOn(theme.CPaletteBg))
	if s.In[i].Value() == "" {
		body = searchPlaceholder(s, i)
	}
	return [3]string{
		bd.Render("┌─" + title + strings.Repeat("─", max(0, w-3-ansi.StringWidth(title))) + "┐"),
		bd.Render("│") + theme.StPalette.Render(" ") + theme.FitStyled(body, w-4, theme.StPalette) + theme.StPalette.Render(" ") + bd.Render("│"),
		bd.Render("└" + strings.Repeat("─", max(0, w-2)) + "┘"),
	}
}

func matchedRows(s *core.SearchPanel, rel func(string) string, w, h int) []string {
	var out []string
	for i := s.Scroll; i < len(s.Res.Hits) && len(out) < h; i++ {
		out = append(out, matchedRow(rel, s.Res.Hits[i], w, i == s.Cursor))
	}
	if len(s.Res.Hits) == 0 && s.In[core.FQuery].Value() != "" && !s.Busy && s.Res.Err == nil {
		out = append(out, theme.StPaletteDim.Render(core.FitCells(i18n.T("search.nolines"), w)))
	}
	for len(out) < h {
		out = append(out, theme.StPalette.Render(core.FitCells("", w)))
	}
	return out
}

// firstColumn picks the first visible column so that the first match is in
// view within w cells.
func firstColumn(spans [][2]int, from, w int) int {
	if len(spans) == 0 || spans[0][1]-from < w {
		return from
	}
	return max(from, spans[0][0]-w/3)
}

func matchedRow(rel func(string) string, h *core.SearchHit, w int, selected bool) string {
	bg, fg, dim := theme.CPaletteBg, theme.CEditorFg, theme.CLineNo
	if selected {
		bg, fg, dim = theme.CListSel, core.CurTheme().Strong, core.CurTheme().SubSel
	}
	marker := "  "
	switch {
	case h.Skip:
		marker = "x "
	case selected:
		marker = "> "
	}
	label := fmt.Sprintf("%s:%d", core.VisibleText(rel(h.Path)), h.Row+1)
	if maxL := max(12, w*3/5); ansi.StringWidth(label) > maxL {
		label = "…" + ansi.TruncateLeft(label, ansi.StringWidth(label)-maxL+1, "")
	}
	prefix := marker + label + "  "
	rs := []rune(h.Line)
	lead := 0
	for lead < len(rs) && (rs[lead] == ' ' || rs[lead] == '\t') {
		lead++
	}
	if len(h.Spans) > 0 {
		lead = min(lead, h.Spans[0][0])
	}
	avail := max(1, w-ansi.StringWidth(prefix))
	return theme.BgFg(bg, dim).Render(prefix) + styledRunes(rs, nil, firstColumn(h.Spans, lead, avail), avail, bg, fg, h.Spans)
}

func viewRows(s *core.SearchPanel, rel func(string) string, w, h int) []string {
	blank := theme.StPalette.Render(core.FitCells("", w))
	var out []string
	if hit := s.Cur(); hit != nil && h > 0 {
		v := s.View // loaded in fit
		out = append(out, theme.BgFg(theme.CPaletteBg, core.CurTheme().Heading).Bold(true).Render(core.FitCells(fmt.Sprintf(" %s:%d", core.VisibleText(rel(hit.Path)), hit.Row+1), w)), blank)

		nd := max(3, len(strconv.Itoa(len(v.Lines))))
		cw := max(1, w-nd-3)
		gutter := theme.BgFg(theme.CPaletteBg, theme.CLineNo)
		xoff := firstColumn(hit.Spans, 0, cw)
		diff := s.In[core.FRepl].Value() != "" && hit.New != hit.Line
		budget := max(1, h-2)
		if diff {
			budget = max(1, budget-2)
		}
		start := max(0, hit.Row-budget/2)
		end := min(len(v.Lines), start+budget)
		start = max(0, end-budget)
		for r := start; r < end; r++ {
			var colors []string
			if r < len(v.Colors) {
				colors = v.Colors[r]
			}
			var spans [][2]int
			if r == hit.Row {
				spans = hit.Spans
			}
			out = append(out, gutter.Render(fmt.Sprintf("%*d │ ", nd, r+1))+styledRunes(v.Lines[r], colors, xoff, cw, theme.CPaletteBg, theme.CEditorFg, spans))
			if r == hit.Row && diff {
				out = append(out,
					gutter.Render(fmt.Sprintf("%*s - ", nd, ""))+styledRunes([]rune(hit.Line), nil, xoff, cw, theme.CDelBg, theme.CEditorFg, nil),
					gutter.Render(fmt.Sprintf("%*s + ", nd, ""))+styledRunes([]rune(hit.New), nil, xoff, cw, theme.CAddBg, theme.CEditorFg, nil))
			}
		}
	}
	for len(out) < h {
		out = append(out, blank)
	}
	return out[:h]
}

// searchPlaceholder draws the hint of an empty field with the cursor on its
// first character, in the panel's colours.
func searchPlaceholder(s *core.SearchPanel, i int) string {
	rs := []rune(i18n.Text(core.SearchPlaceholders()[i]))
	first := theme.StPaletteDim.Render(string(rs[0]))
	if s.In[i].Focused() {
		first = theme.BgFg(core.CurTheme().Cursor, core.CurTheme().CursorFg).Render(string(rs[0]))
	}
	return first + theme.StPaletteDim.Render(string(rs[1:]))
}

// SearchKeysLine is the foot of the search window: the keys usable now, as
// "Key label" in the order of the table, in w cells. The keys that come after
// the first one that does not fit are left out, so a key is never cut.
func SearchKeysLine(items []core.KeyItem, w int) string {
	var sb strings.Builder
	used := 0
	for _, it := range items {
		key, label := core.KeyName(it.Key), i18n.T(it.Label)
		cell := ansi.StringWidth(key) + 1 + ansi.StringWidth(label)
		gap := 2
		if used == 0 {
			gap = 1
		}
		if used+gap+cell > w {
			break
		}
		sb.WriteString(theme.StPalette.Render(strings.Repeat(" ", gap)))
		sb.WriteString(theme.StPaletteHi.Render(key))
		sb.WriteString(theme.StPaletteDim.Render(" " + label))
		used += gap + cell
	}
	return theme.FitStyled(sb.String(), w, theme.StPalette)
}

// Search draws the window that g places, as a box of cells. The window
// fills the screen except for a one-cell margin on every side. keys is what
// its foot lists (SearchKeys), and rel names a path as the editor shows it.
func Search(s *core.SearchPanel, keys []core.KeyItem, g core.SearchGeom, rel func(string) string) (box []string) {
	pw, inner, lw, rw := g.Pw, g.Inner, g.Lw, g.Rw

	bs := func(t string) string { return theme.StPaletteBox.Render(t) }
	line := func(content string) string { return bs("│") + content + bs("│") }

	title := i18n.T("search.title")
	box = append(box, bs("┌─"+title+strings.Repeat("─", max(0, pw-3-ansi.StringWidth(title)))+"┐"))

	// Two columns: search | replace, then include | exclude.
	bl, br := g.Bl, g.Br
	sp := theme.StPalette.Render(" ")
	for _, pair := range [][2]int{{core.FQuery, core.FRepl}, {core.FInclude, core.FExclude}} {
		l, r := fieldBox(s, pair[0], bl), fieldBox(s, pair[1], br)
		for k := range l {
			box = append(box, line(sp+l[k]+sp+r[k]+sp))
		}
	}
	box = append(box, line(theme.FitStyled(togglesLine(s), inner, theme.StPalette)))

	box = append(box, line(theme.FitStyled(statusLine(s), inner, theme.StPalette)))
	box = append(box, bs("├"+strings.Repeat("─", lw)+"┬"+strings.Repeat("─", rw)+"┤"))

	matched := matchedRows(s, rel, lw, s.BodyH)
	preview := viewRows(s, rel, rw, s.BodyH)
	for i := 0; i < s.BodyH; i++ {
		box = append(box, bs("│")+matched[i]+bs("│")+preview[i]+bs("│"))
	}
	box = append(box, bs("├"+strings.Repeat("─", lw)+"┴"+strings.Repeat("─", rw)+"┤"))
	box = append(box, line(SearchKeysLine(keys, inner)))
	box = append(box, bs("└"+strings.Repeat("─", inner)+"┘"))
	return box
}

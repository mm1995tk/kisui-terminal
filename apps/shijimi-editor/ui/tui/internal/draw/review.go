package draw

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// Card draws a review card Overlay as a bordered box ov.View.Cols+4 cells
// wide: the content rows, the hint on the bottom border and, when the card
// scrolls, where the rows are among all of them.
func Card(ov screen.Overlay, img ImageOf) []string {
	vw := *ov.View // CardOverlay always sets it
	w := vw.Cols + 4
	end := vw.Top + len(ov.Lines)
	bd := theme.BgFg(theme.CEditorBg, theme.CHoverBorder)
	iw := w - 2
	out := []string{bd.Render("╭" + strings.Repeat("─", iw) + "╮")}
	pad := theme.StEmpty.Render(" ")
	for _, l := range MdRows(ov.Lines, vw.Top, ov.Images, vw.Cols, img) {
		out = append(out, bd.Render("│")+pad+l+pad+bd.Render("│"))
	}
	ind := ""
	if vw.Total > vw.Rows {
		ind = fmt.Sprintf(" %d/%d ", end, vw.Total)
	}
	bottom := strings.Repeat("─", iw)
	hint := cells.Visible(i18n.Text(ov.Hint))
	if hw, in := ansi.StringWidth(hint), ansi.StringWidth(ind); hw+in+2 <= iw {
		bottom = "─" + hint + strings.Repeat("─", iw-hw-in-1) + ind
	}
	return append(out, bd.Render("╰"+bottom+"╯"))
}

// ComposerWidth is the width of the comment editor's box in an editor area
// areaW cells wide, and of the text area inside it.
func ComposerWidth(areaW int) (w, iw int) {
	w = min(96, areaW-2)
	if w < 24 {
		w = max(10, areaW)
	}
	return w, w - 4
}

// Composer draws a comment editor Overlay as a bordered box ov.View.Cols+4
// cells wide. input is the text field as the widget draws it (its scrolling
// and cursor), which stays until the widget is replaced by our own type.
func Composer(ov screen.Overlay, input []string, img ImageOf) []string {
	iw := ov.View.Cols
	w := iw + 4
	bd := theme.BgFg(theme.CPaletteBg, theme.CHoverBorder)
	in := theme.BgFg(theme.CPaletteBg, theme.CEditorFg)
	line := func(s string) string {
		return bd.Render("│") + in.Render(" ") + theme.FitStyled(s, iw, in) + in.Render(" ") + bd.Render("│")
	}
	title := " " + cells.Visible(i18n.Text(ov.Title)) + " "
	top := "╭─" + ansi.Truncate(title, w-4, "…")
	top += strings.Repeat("─", max(0, w-1-ansi.StringWidth(top))) + "╮"
	rows := []string{bd.Render(top)}
	for _, l := range input {
		rows = append(rows, line(l))
	}
	rows = append(rows, bd.Render("├"+cells.Fit(cells.Visible(i18n.Text(ov.Hint)), w-2)+"┤"))
	if label := i18n.Text(ov.Compose.PreviewLabel); label != "" {
		prev := append([]string{theme.StPanelDim.Render(cells.Fit(label, iw))}, MdRows(ov.Lines, 0, ov.Images, iw, img)...)
		for _, p := range prev {
			rows = append(rows, bd.Render("│")+theme.StEmpty.Render(" ")+theme.FitStyled(p, iw, theme.StEmpty)+theme.StEmpty.Render(" ")+bd.Render("│"))
		}
	}
	return append(rows, bd.Render("╰"+strings.Repeat("─", w-2)+"╯"))
}

// ComposerRows is the text of the comment editor's input as the box shows it:
// the rows the core's text area gives, in the colours of the palette, with the
// placeholder in the first row while there is no text, and the cursor drawn
// reversed on its cell (the terminal's own cursor stays hidden).
func ComposerRows(ta *core.TextArea) []string {
	st := InputStyleOn(theme.CPaletteBg)
	rows := ta.Rows()
	cx, cy, ok := ta.CursorCell()
	for i := range rows {
		base := st.Text
		if i == 0 && ta.Value() == "" {
			rows[i], base = i18n.T("rv.markdownok"), st.Placeholder
		}
		if ok && i == cy {
			rows[i] = WithCaret(rows[i], cx, base, st.Cursor)
			continue
		}
		rows[i] = base.Render(rows[i])
	}
	return rows
}

package draw

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// Palette draws a palette Overlay as a box w cells wide. in is the TUI's
// state of the input (what is in view of a long text); the Overlay holds the
// text and the caret.
func Palette(ov screen.Overlay, in *core.InputField, w int) []string {
	var out []string
	label := core.PaletteLabel(cells.Visible(i18n.Text(ov.Title)), ov.Field.Prefix)
	out = append(out, theme.StPaletteBox.Render(cells.Fit("", w)))
	out = append(out, theme.StPaletteBox.Render(label)+theme.FitStyled(ViewField(in, InputStyleOn(theme.CPaletteBg)), w-ansi.StringWidth(label), theme.StPalette))
	for i, it := range ov.Items {
		out = append(out, RenderItem(it, w, i == ov.Active))
	}
	if !ov.Hint.IsZero() {
		out = append(out, theme.StPaletteDim.Render(cells.Fit(cells.Visible(i18n.Text(ov.Hint)), w)))
	}
	out = append(out, theme.StPalette.Render(cells.Fit("", w)))
	return out
}

// Trust draws the question whether to trust the folder as a box w cells
// wide: the title, the lines that explain it (a dim one is a note), the
// answers, and the hint.
func Trust(ov screen.Overlay, w, h int) []string {
	text := func(s string) string { return cells.Fit(" "+cells.Visible(s), w) }
	out := []string{theme.StPaletteBox.Render(text(i18n.Text(ov.Title)))}
	lines := ov.Lines
	// the title, the rows to pick, the blank lines around them and the hint
	// are kept; the lines that explain it go first when it does not fit
	if room := h - len(ov.Items) - 4; len(lines) > room {
		lines = lines[:max(0, room)]
	}
	for _, l := range lines {
		var sb strings.Builder
		for _, sp := range l.Spans {
			sb.WriteString(cells.Visible(sp.Text))
		}
		if l.Dim {
			out = append(out, theme.StPaletteDim.Render(text(sb.String())))
		} else {
			out = append(out, theme.StPalette.Render(text(sb.String())))
		}
	}
	if len(lines) > 0 {
		out = append(out, theme.StPalette.Render(text("")))
	}
	for i, it := range ov.Items {
		if i == ov.Active {
			out = append(out, theme.StPaletteSel.Render(text(i18n.Text(it.Label))))
		} else {
			out = append(out, theme.StPalette.Render(text(i18n.Text(it.Label))))
		}
	}
	if len(out)+2 <= h {
		out = append(out, theme.StPalette.Render(text("")))
	}
	if len(out) < h {
		out = append(out, theme.StPaletteDim.Render(text(i18n.Text(ov.Hint))))
	}
	return out
}

func RenderItem(it screen.Item, w int, selected bool) string {
	base, hi := theme.StPalette, theme.StPaletteHi
	if selected {
		base, hi = theme.StPaletteSel, theme.StPaletteHiS
	}
	matched := map[int]bool{}
	for _, m := range it.Matched {
		matched[m] = true
	}
	var sb strings.Builder
	sb.WriteString(base.Render("  "))
	used := 2
	for i, r := range []rune(cells.Visible(i18n.Text(it.Label))) {
		rw := ansi.StringWidth(string(r))
		if used+rw > w-1 {
			break
		}
		if matched[i] {
			sb.WriteString(hi.Render(string(r)))
		} else {
			sb.WriteString(base.Render(string(r)))
		}
		used += rw
	}
	if detail := cells.Visible(i18n.Text(it.Detail)); detail != "" && detail != "." {
		d := "  " + detail
		dw := ansi.StringWidth(d)
		if used+dw < w {
			st := theme.StPaletteDim
			if selected {
				st = theme.BgFg(theme.CListSel, core.CurTheme.SubSel)
			}
			sb.WriteString(st.Render(d))
			used += dw
		}
	}
	if used < w {
		sb.WriteString(base.Render(strings.Repeat(" ", w-used)))
	}
	return sb.String()
}

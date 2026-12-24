package draw

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

// mdSpanKey is the look of a span as the terminal draws it.
type mdSpanKey struct {
	fg, bg                      string
	bold, italic, under, strike bool
}

var mdSpanStyles = map[mdSpanKey]lipgloss.Style{}

// spanLine draws spans, w cells wide: the rest of the line after them is the
// editor background.
func spanLine(spans []core.Span, w int) string {
	var sb strings.Builder
	for _, sp := range spans {
		if sp.Text == "" {
			continue
		}
		fg, bg := core.StyleColor(sp.Style), core.StyleColor(sp.Bg)
		if fg == "" {
			fg = theme.CEditorFg
		}
		if bg == "" {
			bg = theme.CEditorBg
		}
		k := mdSpanKey{fg: fg, bg: bg, bold: sp.Bold, italic: sp.Italic, under: sp.Underline, strike: sp.Strike}
		st, ok := mdSpanStyles[k]
		if !ok {
			st = theme.BgFg(k.bg, k.fg).Bold(k.bold).Italic(k.italic).Underline(k.under).Strikethrough(k.strike)
			mdSpanStyles[k] = st
		}
		sb.WriteString(st.Render(core.VisibleText(sp.Text)))
	}
	if pad := w - ansi.StringWidth(sb.String()); pad > 0 {
		sb.WriteString(theme.StEmpty.Render(strings.Repeat(" ", pad)))
	}
	return sb.String()
}

// MdRows draws lines, which are the rows of a document from row top, as
// lines of w cells (see spanRows).
func MdRows(lines []core.Line, top int, images []core.PreviewImage, w int, img ImageOf) []string {
	rows := make([][]core.Span, len(lines))
	for i, l := range lines {
		rows[i] = l.Spans
	}
	return spanRows(rows, top, core.TextImages(images), w, img)
}

// spanRows draws lines, which are the rows of a document from row top, as
// lines of w cells. The rows of images are drawn from the images in the
// terminal, looked up with img; images are the ones that may be in view.
func spanRows(lines [][]core.Span, top int, images []core.TextImage, w int, img ImageOf) []string {
	out := make([]string, 0, len(lines))
	rows := map[int][]string{} // the rows of an image, by its index in images
	for i, l := range lines {
		row := top + i
		idx := slices.IndexFunc(images, func(im core.TextImage) bool { return row >= im.Row && row < im.Row+im.Rows })
		if idx < 0 {
			out = append(out, spanLine(l, w))
			continue
		}
		im := images[idx]
		if rows[idx] == nil {
			iw := max(0, w-im.Col)
			if iv := img(im.Blob); iv != nil {
				rows[idx] = ImageBody(iv, iw, im.Rows)
			} else { // gone: drawn again when the preview is made again
				blank := theme.StEmpty.Render(strings.Repeat(" ", iw))
				rows[idx] = slices.Repeat([]string{blank}, im.Rows)
			}
		}
		out = append(out, spanLine(l, im.Col)+rows[idx][row-im.Row])
	}
	return out
}

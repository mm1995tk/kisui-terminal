package tui

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// previewLines draws the Markdown preview of t in an area w x h.
func (a *App) previewLines(t *core.Tab, w, h int) []string {
	if w <= 0 || h <= 0 {
		return make([]string, max(0, h))
	}
	p := a.core.BuildPreviewPane(t, w-1, h)
	out := a.drawPreview(p, w, h)
	for i, l := range p.Lines {
		if i >= len(out) || a.previewImageRow(p, l.No) {
			continue
		}
		if s0, s1 := a.core.PreviewSelCols(t, w-1, l.No, l); s0 < s1 {
			// the selection is drawn reversed, as in the terminal panel
			out[i] = core.MarkRow(ansi.Cut(out[i], 0, w-1), w-1, s0, s1) + ansi.Cut(out[i], w-1, w)
		}
	}
	return out
}

// previewImageRow reports whether row of the document is drawn by an image.
func (a *App) previewImageRow(p screen.Pane, row int) bool {
	return slices.ContainsFunc(p.Preview.Images, func(im screen.PreviewImage) bool { return row >= im.Row && row < im.Row+im.Rows })
}

// drawPreview draws the Pane of a Markdown preview as h lines of w cells.
func (a *App) drawPreview(p screen.Pane, w, h int) []string {
	if w <= 0 || h <= 0 {
		return make([]string, max(0, h))
	}
	textW := w - 1
	var out []string
	if textW > 0 {
		out = a.drawMdRows(p.Lines, p.Preview.Top, p.Preview.Images, textW)
	}
	for len(out) < h {
		out = append(out, theme.StEmpty.Render(strings.Repeat(" ", textW)))
	}
	bar := draw.ScrollBar(p.Viewport.Total, p.Viewport.Top, min(h, p.Viewport.Rows), nil)
	for len(bar) < h {
		bar = append(bar, theme.StEmpty.Render(" "))
	}
	for i := range out {
		row := ansi.Truncate(out[i], textW, "")
		if n := textW - ansi.StringWidth(row); n > 0 {
			row += theme.StEmpty.Render(strings.Repeat(" ", n))
		}
		out[i] = row + bar[i]
	}
	return out
}

// drawMdDoc draws a rendered Markdown document as lines of w cells.
func (a *App) drawMdDoc(doc core.MdDoc, w int) []string {
	return a.drawMdRows(doc.Lines, 0, doc.Images, w)
}

// drawMdRows draws lines, which are the rows of a document from row top, as
// lines of w cells. The rows of images are drawn from the images in the
// terminal; images are the ones that may be in view.
func (a *App) drawMdRows(lines []screen.Line, top int, images []screen.PreviewImage, w int) []string {
	out := make([]string, 0, len(lines))
	rows := map[int][]string{} // the rows of an image, by its index in images
	for i, l := range lines {
		row := top + i
		idx := slices.IndexFunc(images, func(im screen.PreviewImage) bool { return row >= im.Row && row < im.Row+im.Rows })
		if idx < 0 {
			out = append(out, drawMdLine(l, w))
			continue
		}
		im := images[idx]
		if rows[idx] == nil {
			iw := max(0, w-im.Col)
			if iv := a.core.Previews.Image(im.Image.Blob); iv != nil {
				rows[idx] = imageBody(iv, iw, im.Rows)
			} else { // gone: drawn again when the preview is made again
				blank := theme.StEmpty.Render(strings.Repeat(" ", iw))
				rows[idx] = slices.Repeat([]string{blank}, im.Rows)
			}
		}
		out = append(out, drawMdLine(l, im.Col)+rows[idx][row-im.Row])
	}
	return out
}

// mdSpanKey is the look of a span as the terminal draws it.
type mdSpanKey struct {
	fg, bg                      string
	bold, italic, under, strike bool
}

var mdSpanStyles = map[mdSpanKey]lipgloss.Style{}

// drawMdLine draws l, w cells wide: the rest of the line after its spans is
// the editor background.
func drawMdLine(l screen.Line, w int) string {
	var sb strings.Builder
	for _, sp := range l.Spans {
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
		sb.WriteString(st.Render(cells.Visible(sp.Text)))
	}
	if pad := w - ansi.StringWidth(sb.String()); pad > 0 {
		sb.WriteString(theme.StEmpty.Render(strings.Repeat(" ", pad)))
	}
	return sb.String()
}

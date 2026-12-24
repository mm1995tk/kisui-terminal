package draw

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/ui/tui/internal/theme"
)

// PreviewImageRow reports whether row of the document is drawn by an image.
func PreviewImageRow(p core.Pane, row int) bool {
	return slices.ContainsFunc(p.Preview.Images, func(im core.PreviewImage) bool { return row >= im.Row && row < im.Row+im.Rows })
}

// Preview draws the Pane of a Markdown preview as h lines of w cells, the
// images looked up with img.
func Preview(p core.Pane, w, h int, img ImageOf) []string {
	if w <= 0 || h <= 0 {
		return make([]string, max(0, h))
	}
	textW := w - 1
	var out []string
	if textW > 0 {
		out = MdRows(p.Preview.Lines, p.Preview.Top, p.Preview.Images, textW, img)
	}
	for len(out) < h {
		out = append(out, theme.StEmpty.Render(strings.Repeat(" ", textW)))
	}
	bar := ScrollBar(p.Viewport.Total, p.Viewport.Top, min(h, p.Viewport.Rows), nil)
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

// MdRows draws lines, which are the rows of a document from row top, as
// lines of w cells. The rows of images are drawn from the images in the
// terminal, looked up with img; images are the ones that may be in view.
func MdRows(lines []core.Line, top int, images []core.PreviewImage, w int, img ImageOf) []string {
	out := make([]string, 0, len(lines))
	rows := map[int][]string{} // the rows of an image, by its index in images
	for i, l := range lines {
		row := top + i
		idx := slices.IndexFunc(images, func(im core.PreviewImage) bool { return row >= im.Row && row < im.Row+im.Rows })
		if idx < 0 {
			out = append(out, MdLine(l, w))
			continue
		}
		im := images[idx]
		if rows[idx] == nil {
			iw := max(0, w-im.Col)
			if iv := img(im.Image.Blob); iv != nil {
				rows[idx] = ImageBody(iv, iw, im.Rows)
			} else { // gone: drawn again when the preview is made again
				blank := theme.StEmpty.Render(strings.Repeat(" ", iw))
				rows[idx] = slices.Repeat([]string{blank}, im.Rows)
			}
		}
		out = append(out, MdLine(l, im.Col)+rows[idx][row-im.Row])
	}
	return out
}

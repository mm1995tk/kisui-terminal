package draw

import (
	"cmp"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// spanKey is the look of a span as the terminal draws it.
type spanKey struct {
	fg, bg                      string
	bold, italic, under, strike bool
}

var spanStyles = map[spanKey]lipgloss.Style{}

// of is how s is drawn on k: with the colors of k where it has none of its own.
func (k ink) of(s core.Span) lipgloss.Style {
	key := spanKey{
		fg: cmp.Or(core.StyleColor(s.Style), k.fg), bg: cmp.Or(core.StyleColor(s.Bg), k.bg), bold: s.Bold, italic: s.Italic, under: s.Underline, strike: s.Strike,
	}
	st, ok := spanStyles[key]
	if !ok {
		st = ink{bg: key.bg, fg: key.fg}.style().Bold(s.Bold).Italic(s.Italic).Underline(s.Underline).Strikethrough(s.Strike)
		spanStyles[key] = st
	}
	return st
}

// spanLine draws spans, w cells wide: the rest of the line after them is the
// editor background.
func spanLine(spans []core.Span, w int) string {
	s := inkOn(theme.CEditorBg).spans(spans)
	return s + theme.StEmpty.Render(strings.Repeat(" ", max(0, w-ansi.StringWidth(s))))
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

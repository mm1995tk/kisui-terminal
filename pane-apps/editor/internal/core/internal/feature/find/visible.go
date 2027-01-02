package find

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/match"
)

// VisibleHits is the matches of search in the text of b that are on lines, the shown
// ones, and on those between them. at is the place among all the Hits of the text of
// the match that the text is at, which need not be a shown one; -1 for none. search is
// nil when nothing is looked for.
func VisibleHits(b *buffer.Buffer, search *match.Search, at int, lines []textline.Line) []view.Found {
	from, to := len(b.Lines), 0
	for _, l := range lines {
		if l.No >= 0 { // the others are rows with no line of the text
			from, to = min(from, l.No), max(to, l.No+1)
		}
	}
	if search == nil || from >= to {
		return nil
	}
	now := match.Hit{Row: -1, Start: 0, End: 0}
	if all := search.Hits(b); at >= 0 && at < len(all) {
		now = all[at]
	}
	hits := search.On(b, from, to)
	out := make([]view.Found, len(hits))
	for i, h := range hits {
		out[i] = view.Found{Row: h.Row, Cols: textline.Cols{Start: h.Start, End: h.End}, Now: h == now}
	}
	return out
}

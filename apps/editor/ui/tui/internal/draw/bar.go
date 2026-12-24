package draw

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

// ButtonRoom is the width that what is beside a button at the start of a bar
// keeps at least, before the button is dropped from a narrow bar.
const ButtonRoom = 8

// Bar draws b as a row of w cells.
func Bar(b core.Bar, w int) string {
	left, right := fitBar(b, w)
	var sb strings.Builder
	for _, s := range left {
		sb.WriteString(spanOn(s, b.Bg).Render(s.Text))
	}
	bg := lipgloss.NewStyle().Background(lipgloss.Color(core.StyleColor(b.Bg)))
	sb.WriteString(bg.Render(strings.Repeat(" ", max(0, w-spansWidth(left)-spansWidth(right)))))
	for _, s := range right {
		sb.WriteString(spanOn(s, b.Bg).Render(s.Text))
	}
	return sb.String()
}

// LitBar draws b as Bar does, in the colors of a border that is being moved.
func LitBar(b core.Bar, w int) string {
	lit := func(spans []core.Span) []core.Span {
		out := slices.Clone(spans)
		for i := range out {
			out[i].Style, out[i].Bg = core.StyleStatusFg, ""
		}
		return out
	}
	b.Left, b.Short, b.Tail, b.Right, b.Bg = lit(b.Left), lit(b.Short), lit(b.Tail), lit(b.Right), core.StyleAccent
	return Bar(b, w)
}

// BarAction is the operation of the button at cell x of b drawn w cells wide,
// "" when there is none.
func BarAction(b core.Bar, w, x int) string {
	left, right := fitBar(b, w)
	at := 0
	for _, s := range left {
		if at += ansi.StringWidth(s.Text); x >= 0 && x < at {
			return action(s)
		}
	}
	at = w - spansWidth(right)
	for _, s := range right {
		if x < at {
			return ""
		}
		if at += ansi.StringWidth(s.Text); x < at {
			return action(s)
		}
	}
	return ""
}

func action(s core.Span) string {
	if a, ok := strings.CutPrefix(s.Link, core.ActionPrefix); ok {
		return a
	}
	return ""
}

// fitBar is what of b shows in w cells: the order in which it gives way is
// that of core.Bar.
func fitBar(b core.Bar, w int) (left, right []core.Span) {
	left, right = b.Left, b.Right
	switch b.Give {
	case core.GiveHide:
		if spansWidth(left)+spansWidth(right) >= w {
			right = nil
		}
	case core.GiveCut:
		fixed := spansWidth(left)
		if b.Shrink >= 0 {
			fixed -= ansi.StringWidth(left[b.Shrink].Text)
		}
		right = cutSpans(right, w-fixed)
	case core.GiveNone:
		// only the left gives way
	}
	room := max(0, w-spansWidth(right))
	shrink := b.Shrink
	if len(left) > 0 && action(left[0]) != "" && ansi.StringWidth(left[0].Text)+ButtonRoom > room {
		left, shrink = left[1:], shrink-1
	}
	if len(b.Short) > 0 && spansWidth(left) > room {
		left = b.Short
	}
	left = slices.Clone(left)
	if shrink >= 0 && spansWidth(left) > room {
		s := &left[shrink]
		others := spansWidth(left) - ansi.StringWidth(s.Text)
		s.Text = ansi.Truncate(s.Text, max(0, room-others), "…")
	}
	return cutSpans(append(left, b.Tail...), room), right
}

// cutSpans is the first w cells of spans. Nothing follows a span that is cut: a
// cell left before a wide character stays free.
func cutSpans(spans []core.Span, w int) []core.Span {
	out := make([]core.Span, 0, len(spans))
	for _, s := range spans {
		full := ansi.StringWidth(s.Text)
		s.Text = ansi.Truncate(s.Text, max(0, w), "")
		if s.Text != "" {
			out = append(out, s)
		}
		if full > w {
			break
		}
		w -= full
	}
	return out
}

func spansWidth(spans []core.Span) int {
	w := 0
	for _, s := range spans {
		w += ansi.StringWidth(s.Text)
	}
	return w
}

// spanOn is how s is drawn on the background bg, which s may have one of its
// own over.
func spanOn(s core.Span, bg core.Style) lipgloss.Style {
	fg := core.StyleColor(s.Style)
	if fg == "" {
		fg = theme.CEditorFg
	}
	if s.Bg != "" {
		bg = s.Bg
	}
	return theme.BgFg(core.StyleColor(bg), fg).Bold(s.Bold).Italic(s.Italic).Underline(s.Underline).Strikethrough(s.Strike)
}

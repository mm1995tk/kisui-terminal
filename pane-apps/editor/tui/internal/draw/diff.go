package draw

import (
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// oldLine draws pl, a line of the base among the lines of the file, or the
// space where this side has no line. The mark of a review thread takes the
// place of the sign.
func (ld LineDrawer) oldLine(pl core.PaneLine) string {
	gw, w := ld.gw, ld.gw+ld.textW
	if pl.Blank {
		return theme.BgFg(theme.CSideBg, theme.CLineNo).Render(core.FitCells("", w))
	}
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
	if mark := markColor(pl, core.MarkThread); mark != "" {
		sc, sign = mark, "●"
	}
	gutter := theme.BgFg(bg, sc).Render(sign) + theme.BgFg(bg, theme.CLineNo).Render(fmt.Sprintf("%*d ", gw-2, pl.No+1))
	return gutter + drawSpans(spans, bg, words, wordBg, ld.textW, ld.scrollCol, ld.tab)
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
// scroll). A tab is tab cells.
func drawSpans(spans []core.Span, bg string, words []core.Cols, wordBg string, w, skip, tab int) string {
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
				ch = strings.Repeat(" ", tab)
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
	return drawSpans(core.LexSpans(text, lex), bg, core.ColsOf(spans), markBg, w, skip, core.UsualTabWidth)
}

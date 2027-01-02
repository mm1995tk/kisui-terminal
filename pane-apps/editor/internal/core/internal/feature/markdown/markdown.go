// Package markdown reads Markdown (Parse) and lays it out in rows of cells
// for a pane of a width (Render): the Markdown preview, the comments of a
// review and the agent panel.
package markdown

import (
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
)

func IsMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdx":
		return true
	}
	return false
}

var (
	mdLinkRe = regexp.MustCompile(`^\[([^\]]*)\]\(([^)\s]*)[^)]*\)`)
)

// inlineSpans parses inline markdown (code, bold, italic, strike, links)
// into runs of styled text.
func inlineSpans(s string, base style.Span) []style.Span {
	var out []style.Span
	var literal strings.Builder
	flush := func() {
		if literal.Len() > 0 {
			sp := base
			sp.Text = literal.String()
			out = append(out, sp)
			literal.Reset()
		}
	}
	add := func(text string, st style.Span) {
		flush()
		st.Text = text
		out = append(out, st)
	}
	// i is a byte offset into s, so rest is not a copy
	for i := 0; i < len(s); {
		rest := s[i:]
		switch {
		case s[i] == '\\' && i+1 < len(s):
			r, size := utf8.DecodeRuneInString(s[i+1:])
			literal.WriteRune(r)
			i += 1 + size
		case s[i] == '`':
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			fence := strings.Repeat("`", n)
			if end := strings.Index(rest[n:], fence); end >= 0 {
				st := base
				st.Style, st.Bg = style.StyleMdCode, style.StyleMdCodeBg
				add(strings.TrimSpace(rest[n:n+end]), st)
				i += n + end + n
				continue
			}
			literal.WriteString(fence)
			i += n
		case strings.HasPrefix(rest, "**") || strings.HasPrefix(rest, "__"):
			if end := strings.Index(rest[2:], rest[:2]); end > 0 {
				st := base
				st.Bold = true
				flush()
				out = append(out, inlineSpans(rest[2:2+end], st)...)
				i += 2 + end + 2
				continue
			}
			literal.WriteString(rest[:2])
			i += 2
		case strings.HasPrefix(rest, "~~"):
			if end := strings.Index(rest[2:], "~~"); end > 0 {
				st := base
				st.Strike = true
				flush()
				out = append(out, inlineSpans(rest[2:2+end], st)...)
				i += 2 + end + 2
				continue
			}
			add("~~", base)
			i += 2
		case (s[i] == '*' || s[i] == '_') && i+1 < len(s) && s[i+1] != ' ' && (i == 0 || s[i] == '*' || s[i-1] == ' '):
			mark := s[i : i+1]
			if end := strings.Index(rest[1:], mark); end > 0 {
				st := base
				st.Italic = true
				flush()
				out = append(out, inlineSpans(rest[1:1+end], st)...)
				i += 1 + end + 1
				continue
			}
			literal.WriteString(mark)
			i++
		case s[i] == '[':
			if m := mdLinkRe.FindStringSubmatch(rest); m != nil {
				st := base
				st.Style, st.Underline = style.StyleMdLink, true
				flush()
				out = append(out, inlineSpans(m[1], st)...)
				i += len(m[0])
				continue
			}
			literal.WriteString("[")
			i++
		case s[i] == '<' && mdTagRe.MatchString(rest):
			// an HTML tag is left out, the text around it kept; a <br> is a
			// span of "\n", which inlineRows breaks the row at and
			// inlineFlat makes a space
			m := mdTagRe.FindString(rest)
			if mdBrRe.MatchString(m) {
				add("\n", base)
			}
			i += len(m)
		case s[i] == '!' && strings.HasPrefix(rest, "!["):
			if m := mdLinkRe.FindStringSubmatch(rest[1:]); m != nil {
				st := base
				st.Style = style.StyleMdImage
				add("🖼 "+m[1], st)
				i += 1 + len(m[0])
				continue
			}
			literal.WriteString("!")
			i++
		default:
			r, size := utf8.DecodeRuneInString(rest)
			literal.WriteRune(r)
			i += size
		}
	}
	flush()
	return out
}

// InlineFlat is inlineSpans with a <br> as a space: for a heading, a cell of
// a table and the alt text of an image.
func InlineFlat(s string, base style.Span) []style.Span {
	spans := inlineSpans(s, base)
	for i := range spans {
		if spans[i].Text == "\n" {
			spans[i].Text = " "
		}
	}
	return spans
}

func inlineText(s string, base style.Span) Text {
	return Graphemes(InlineFlat(s, base))
}

// inlineRows is the inline text of a paragraph or a list item, cut where a
// <br> breaks it. The styles go on across a break: **a<br>b** is bold on
// both rows.
func inlineRows(s string) []Text {
	var rows []Text
	var cur []style.Span
	for _, sp := range inlineSpans(s, style.Span{
		Text:      "",
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}) {
		if sp.Text == "\n" {
			rows = append(rows, Graphemes(cur))
			cur = nil
			continue
		}
		cur = append(cur, sp)
	}
	return append(rows, Graphemes(cur))
}

// Doc is a Markdown document rendered at one width: the lines (what the
// preview Pane carries) and where the images go.
type Doc struct {
	Lines  []style.Line
	Images []PreviewImage
	// Copy says, for each of Lines, what of it copying takes (Sel).
	Copy []Copy
	// Details are the rows of the summaries of the <details>, which a click
	// opens and closes.
	Details []DetailsRow
}

// DetailsRow is a row of the summary of a <details>. ID is its place
// among the <details> of the document, counted from 0 in the order they are
// written (nested ones too).
type DetailsRow struct{ Row, ID int }

// Copy is what copying takes of one row of a rendered document: its text,
// as a browser copies a rendered page. Decoration (bullets, quote bars,
// rules, the borders of tables and code blocks) and images are left out, and
// the rows of a paragraph cut by the width join up again.
type Copy struct {
	Skip bool // the row has no text to copy (a rule, a border, an image)
	// From is the first column of the text: the columns before it are the
	// decoration of a list item or a quote. To, when set, is the column after
	// the last (the hint after the summary of a <details> is left out).
	From int
	// Exact: the columns [From, To) are copied as they are, spaces included
	// (a row of a code block).
	Exact bool
	To    int
	Cont  bool // the row continues the one above, cut by the width
	Space bool // (with Cont) the cut fell on a space, which copying puts back
	// Cells are the columns [from, to) of each cell of a row of a table,
	// which copying separates with tabs. Cont marks the rows of a table row
	// whose cells were wrapped onto more rows; then CellSpace says, for each
	// cell, that the cut above fell on a space.
	Cells     [][2]int
	CellSpace []bool
}

// Media is what Opts.Mermaid and Opts.Image return. Image is nil when
// Lines are the rows to show as they are. Otherwise Lines are the empty rows
// the image fills, and Image names it.
type Media struct {
	Lines []style.Line
	Image *ImageRef
	// Copy, when set, says what copying takes of each of Lines (the source
	// of a diagram not drawn is code); otherwise a row is copied as text.
	Copy []Copy

	// Tight says the last row of the image is left empty (a small image is
	// centered in its rows), so it counts as the empty line after the block.
	Tight bool
}

// Opts supplies the pieces the renderer cannot produce itself.
type Opts struct {
	// mermaid returns the rows for a diagram (each at most w wide), or nil
	// to show the source as a plain code block.
	Mermaid func(code string, w int) *Media
	// Image returns the rows for a paragraph that is a single Image, or nil
	// to show it as text.
	Image func(alt, src string, w int) *Media
	// wrapped, when set, is called for each output row that continues a
	// paragraph or list item cut by the width. space says whether the cut
	// fell on a space. indent is the width of the
	// decoration before its text.
	Wrapped func(row int, space bool, indent int)
	// exact, when set, is called for each row of a code line cut by the
	// width: its text is columns [from, to) as they are, spaces included.
	Exact func(row, from, to int)
	// frontMatter shows a leading block fenced by "---" lines as YAML
	// metadata instead of rules around a paragraph.
	FrontMatter bool
	// DetailsOpen says whether the <details> ID is shown open; def is how it
	// was written (<details open>). Without it every <details> is open: a
	// place that cannot open one (the agent panel) shows what is in it.
	DetailsOpen func(id int, def bool) bool
	// DetailsHint is the hint after a summary, which says a click opens
	// (open false) or closes it; none without it.
	DetailsHint func(open bool) string
	// DetailsName is the summary of a <details> that has none, such as
	// "Details" (a browser shows a word of its language)
	DetailsName string
	seq         *int    // the next ID of a <details>, shared with the inner blocks
	lex         lexFunc // colors the lines of a code block (render)

}

// PlainSpan is text in the editor colors.
func PlainSpan(text string) style.Span {
	return style.Span{
		Text:      text,
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}
}

// Row is a line of the given spans.
func Row(spans ...style.Span) style.Line {
	if spans == nil {
		spans = []style.Span{}
	}
	return style.Line{
		Spans: spans,
		No:    0,
	}
}

// FitSpans makes spans exactly w cells wide: a longer line ends with "…", a
// shorter one is padded in the editor colors.
func FitSpans(spans []style.Span, w int) []style.Span {
	if w <= 0 {
		return nil
	}
	text := Graphemes(spans)
	sw := text.width()
	if sw > w {
		text = text.Prefix(w - 1)
		spans = text.Spans()
		tail := PlainSpan("…")
		if n := len(spans); n > 0 {
			tail = spans[n-1]
			tail.Text = "…"
		}
		spans = append(spans, tail)
		sw = text.width() + 1
	} else {
		spans = text.Spans()
	}
	if sw < w {
		spans = append(spans, PlainSpan(strings.Repeat(" ", w-sw)))
	}
	return spans
}

// Render formats src into lines for a pane w columns wide. The lines
// are not padded to w: the drawing side fills the rest with the editor
// background. Code is colored as the editor colors it. The structure of src is
// Parse's; the widths are here.
func Render(src string, w int, o Opts) Doc { return render(src, w, o, syntax.Spans) }

// render is Render with the lines of code colored by lex.
func render(src string, w int, o Opts, lex lexFunc) Doc {
	o.lex = lex
	return formatMarkdown(Parse(src, o.FrontMatter), w, o)
}

// lexFunc colors text, one line of code, with the lexer of its language (nil
// for none) in the colors of the theme.
type lexFunc func(text string, lex chroma.Lexer) []style.Span

// formatMarkdown lays the blocks of a document out for a pane w columns wide.
func formatMarkdown(blocks []Block, w int, o Opts) Doc {
	if o.seq == nil {
		o.seq = new(int)
	}
	var details []DetailsRow
	var out []style.Line
	var images []PreviewImage
	var cp []Copy          // what copying takes of each row of out
	fill := func(c Copy) { // c for each row added to out since the last call
		for len(cp) < len(out) {
			cp = append(cp, c)
		}
	}
	gapAt := -1 // the index in out of the empty line that separates blocks
	emit := func(prefix style.Span, text Text) {
		pw := ansi.StringWidth(prefix.Text)
		lines := text.wrap(w-pw, true)
		for i, l := range lines {
			p := prefix
			if i > 0 {
				p = PlainSpan(strings.Repeat(" ", pw))
				if o.Wrapped != nil {
					o.Wrapped(len(out), lines[i-1].space, pw)
				}
			}
			var spans []style.Span
			if p.Text != "" {
				spans = append(spans, p)
			}
			out = append(out, Row(append(spans, l.text.Spans()...)...))
			cont, space := false, false
			if i > 0 {
				cont, space = true, lines[i-1].space
			}
			cp = append(cp, Copy{
				From:      pw,
				Skip:      false,
				Exact:     false,
				To:        0,
				Cont:      cont,
				Space:     space,
				Cells:     nil,
				CellSpace: nil,
			})
		}
	}
	// emitBr is emit for a paragraph or a list item, whose <br>s start new
	// rows under its text.
	emitBr := func(prefix style.Span, text string) {
		pw := ansi.StringWidth(prefix.Text)
		rows := inlineRows(text)
		for len(rows) > 1 && rows[len(rows)-1].trim().width() == 0 {
			rows = rows[:len(rows)-1] // a <br> at the end breaks nothing
		}
		for i, row := range rows {
			if i > 0 {
				prefix = PlainSpan(strings.Repeat(" ", pw))
			}
			emit(prefix, row.trim())
		}
	}
	gap := func() {
		if len(out) > 0 && gapAt != len(out)-1 {
			out = append(out, Row())
			cp = append(cp, Copy{
				Skip:      false,
				From:      0,
				Exact:     false,
				To:        0,
				Cont:      false,
				Space:     false,
				Cells:     nil,
				CellSpace: nil,
			})
			gapAt = len(out) - 1
		}
	}
	media := func(m *Media) {
		if m.Image != nil {
			images = append(images, PreviewImage{
				Row:   len(out),
				Rows:  len(m.Lines),
				Image: *m.Image,
				Col:   0,
			})
		}
		out = append(out, m.Lines...)
		if m.Copy != nil && len(m.Copy) == len(m.Lines) {
			cp = append(cp, m.Copy...)
		}
		// the rows of an image have no text; a diagram or an image not
		// drawn yet shows its source or alt text and a note, which are
		fill(Copy{
			Skip:      m.Image != nil,
			From:      0,
			Exact:     false,
			To:        0,
			Cont:      false,
			Space:     false,
			Cells:     nil,
			CellSpace: nil,
		})
		if m.Tight {
			gapAt = len(out) - 1
		}
	}
	rule := func() {
		out = append(out, Row(style.Span{
			Text:      strings.Repeat("─", w),
			Style:     style.StyleBorder,
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		}))
		cp = append(cp, Copy{
			Skip:      true,
			From:      0,
			Exact:     false,
			To:        0,
			Cont:      false,
			Space:     false,
			Cells:     nil,
			CellSpace: nil,
		})
	}

	// nested lays out blocks inside another, each row after bar (two columns).
	nested := func(bar style.Span, inner []Block) {
		qo, base := o, len(out)
		qo.FrontMatter = false
		if o.Wrapped != nil {
			qo.Wrapped = func(row int, space bool, indent int) { o.Wrapped(base+row, space, indent+2) }
		}
		if o.Exact != nil {
			qo.Exact = func(row, from, to int) { o.Exact(base+row, from+2, to+2) }
		}
		doc := formatMarkdown(inner, max(1, w-2), qo)
		for i, l := range doc.Lines {
			l.Spans = append([]style.Span{bar}, l.Spans...)
			out = append(out, l)
			cp = append(cp, doc.Copy[i].shift(2))
		}
		for _, im := range doc.Images {
			im.Row += base
			im.Col += 2
			images = append(images, im)
		}
		for _, d := range doc.Details {
			d.Row += base
			details = append(details, d)
		}
	}

	codeBlock := func(code []string, lang string) {
		rows, pieces, widths := mdCodeRows(code, lang, w, o.lex)
		base := len(out)
		for row, p := range pieces {
			if p.cont && o.Wrapped != nil {
				o.Wrapped(base+row, false, 1)
			}
			if o.Exact != nil {
				o.Exact(base+row, 1, 1+p.width)
			}
		}
		out = append(out, rows...)
		cp = append(cp, codeCopy(rows, pieces, widths)...)
	}

	for _, b := range blocks {
		switch b.Kind {
		case Gap:
			gap()

		case Para:
			if alt, src, ok := soleImage(b.Text); ok && o.Image != nil {
				if rendered := o.Image(alt, src, w); rendered != nil {
					media(rendered)
					gap()
					continue
				}
			}
			emitBr(style.Span{
				Text:      "",
				Style:     "",
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}, b.Text)
			gap()

		case Fence:
			if strings.EqualFold(b.Lang, "mermaid") && o.Mermaid != nil {
				if rendered := o.Mermaid(strings.Join(b.Code, "\n"), w); rendered != nil {
					media(rendered)
					gap()
					continue
				}
			}
			codeBlock(b.Code, b.Lang)
			gap()

		case Rule:
			rule()
			gap()

		case Heading:
			gap()
			fg := map[int]style.Style{1: style.StyleMdH1, 2: style.StyleMdH2}[b.Level]
			if fg == "" {
				fg = style.StyleMdH3
			}
			emit(style.Span{
				Text:      "",
				Style:     "",
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}, inlineText(b.Text, style.Span{
				Style:     fg,
				Bold:      true,
				Text:      "",
				Bg:        "",
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}))
			if b.Level <= 2 {
				rule()
			}
			gap()

		case Quote:
			nested(style.Span{
				Text:      "▎ ",
				Style:     style.StyleMdQuote,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}, b.Inner)
			gap()

		case Details:
			id := *o.seq
			*o.seq++
			open := true
			if o.DetailsOpen != nil {
				open = o.DetailsOpen(id, b.Open)
			}
			mark := "▸ "
			if open {
				mark = "▾ "
			}
			summary := b.Text
			if strings.TrimSpace(summary) == "" {
				summary = o.DetailsName
			}
			row := len(out)
			emit(style.Span{
				Text:      mark,
				Style:     style.StyleMdListMark,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}, inlineText(summary, style.Span{
				Style:     style.StyleMdH3,
				Bold:      true,
				Text:      "",
				Bg:        "",
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}))
			if o.DetailsHint != nil {
				last := len(out) - 1
				cp[last].To = mdLineWidth(out[last]) // the hint is not copied
				if hint := "  " + o.DetailsHint(open); mdLineWidth(out[last])+ansi.StringWidth(hint) <= w {
					out[last].Spans = append(out[last].Spans, style.Span{
						Text:      hint,
						Style:     style.StyleLineNo,
						Bg:        "",
						Bold:      false,
						Italic:    false,
						Underline: false,
						Strike:    false,
						Link:      "",
					})
				}
			}
			for r := row; r < len(out); r++ { // every row of a long summary
				details = append(details, DetailsRow{Row: r, ID: id})
			}
			if open {
				nested(style.Span{
					Text:      "│ ",
					Style:     style.StyleMdListMark,
					Bg:        "",
					Bold:      false,
					Italic:    false,
					Underline: false,
					Strike:    false,
					Link:      "",
				}, b.Inner)
			} else {
				skipDetails(b.Inner, o.seq) // the ones inside keep their IDs
			}
			gap()

		case Table:
			rows, copies := mdTable(b.Rows, b.Aligns, w)
			out = append(out, rows...)
			cp = append(cp, copies...)
			gap()

		case List:
			emitBr(style.Span{
				Text:      b.Prefix,
				Style:     style.StyleMdListMark,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}, b.Text)
			if b.GapAfter {
				gap()
			}
		}
	}
	for len(out) > 0 && gapAt == len(out)-1 {
		out = out[:len(out)-1]
		cp = cp[:len(cp)-1]
		gapAt = -1
	}
	return Doc{Lines: out, Images: images, Copy: cp, Details: details}
}

// skipDetails counts the <details> in blocks that are not shown, so the ones
// after them keep their IDs.
func skipDetails(blocks []Block, seq *int) {
	for _, b := range blocks {
		if b.Kind == Details {
			*seq++
		}
		skipDetails(b.Inner, seq)
	}
}

// mdLineWidth is the width of a row of the preview.
func mdLineWidth(l style.Line) int {
	n := 0
	for _, sp := range l.Spans {
		n += ansi.StringWidth(cells.Visible(sp.Text))
	}
	return n
}

// shift moves the columns of c right by n (the quote bar before them).
func (c Copy) shift(n int) Copy {
	c.From += n
	if c.To > 0 {
		c.To += n
	}
	if c.Cells != nil {
		cells := make([][2]int, len(c.Cells))
		for i, x := range c.Cells {
			cells[i] = [2]int{x[0] + n, x[1] + n}
		}
		c.Cells = cells
	}
	return c
}

// soleImage reports whether a paragraph is one image and nothing else, and
// returns its alt text and source.
func soleImage(text string) (alt, src string, ok bool) {
	if !strings.HasPrefix(text, "![") {
		return "", "", false
	}
	m := mdLinkRe.FindStringSubmatch(text[1:])
	if m == nil || len(m[0]) != len(text)-1 {
		return "", "", false
	}
	return m[1], m[2], true
}

// CodeBlockCopy is mdCodeBlock with what copying takes of each row.
func CodeBlockCopy(code []string, lang string, w int) ([]style.Line, []Copy) {
	rows, pieces, widths := mdCodeRows(code, lang, w, syntax.Spans)
	return rows, codeCopy(rows, pieces, widths)
}

// codeCopy says how the rows of a code block are copied: the code as it is,
// and nothing of the rows above and below it.
func codeCopy(rows []style.Line, pieces map[int]codePiece, widths map[int]int) []Copy {
	cp := make([]Copy, len(rows))
	for row := range rows {
		cp[row] = Copy{
			Skip:      true,
			From:      0,
			Exact:     false,
			To:        0,
			Cont:      false,
			Space:     false,
			Cells:     nil,
			CellSpace: nil,
		}
		if pw, ok := widths[row]; ok {
			cp[row] = Copy{
				Exact:     true,
				From:      1,
				To:        1 + pw,
				Cont:      pieces[row].cont,
				Skip:      false,
				Space:     false,
				Cells:     nil,
				CellSpace: nil,
			}
		}
	}
	return cp
}

// codePiece is one row of a code line cut by the width of its block.
type codePiece struct {
	cont  bool // continues the row above
	width int  // columns of text after the left edge
}

// mdCodeRows makes a code block, wrapping lines longer than the block.
// pieces holds the rows of the lines that were cut, and widths the columns
// of text of every row that holds code.
func mdCodeRows(code []string, lang string, w int, lexSpans lexFunc) (rows []style.Line, pieces map[int]codePiece, widths map[int]int) {
	var lex chroma.Lexer
	if lang != "" {
		lex = lexers.Get(lang)
	}
	if lex != nil {
		lex = chroma.Coalesce(lex)
	}
	// the edge cells and the text are on the side background; the gap right
	// of a short line is on the editor background
	const bg = style.StyleSideBg
	edge := style.Span{
		Text:      " ",
		Style:     bg,
		Bg:        bg,
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}
	blank := Row(style.Span{
		Text:      strings.Repeat(" ", max(0, w)),
		Style:     bg,
		Bg:        bg,
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	})
	var out []style.Line
	if lang != "" {
		out = append(out, Row(style.Span{
			Text:      cells.Fit(" "+lang, w),
			Style:     style.StyleLineNo,
			Bg:        bg,
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		}))
	} else {
		out = append(out, blank)
	}
	pieces = map[int]codePiece{}
	widths = map[int]int{}
	tw := w - 2
	for _, l := range code {
		if tw <= 0 {
			out = append(out, Row(edge, edge))
			continue
		}
		lines := Graphemes(lexSpans(l, lex)).wrap(tw, false)
		for i, line := range lines {
			pw := line.text.width()
			spans := line.text.Spans()
			if pw > tw { // a single grapheme wider than the block
				spans = []style.Span{PlainSpan("…")}
				pw = 1
			}
			if len(lines) > 1 {
				pieces[len(out)] = codePiece{cont: i > 0, width: pw}
			}
			widths[len(out)] = pw
			for j := range spans {
				spans[j].Bg = bg
			}
			row := append([]style.Span{edge}, spans...)
			if pw < tw {
				row = append(row, PlainSpan(strings.Repeat(" ", tw-pw)))
			}
			out = append(out, Row(append(row, edge)...))
		}
	}
	out = append(out, blank)
	return out, pieces, widths
}

// mdTable makes a table, and what copying takes of each of its rows.
func mdTable(rows [][]string, aligns []string, w int) ([]style.Line, []Copy) {
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	cells := make([][]Text, len(rows))
	widths := make([]int, cols)
	for ri, r := range rows {
		cells[ri] = make([]Text, cols)
		for ci := 0; ci < cols; ci++ {
			txt := ""
			if ci < len(r) {
				txt = r[ci]
			}
			bold, fg := false, style.Style("")
			if ri == 0 {
				bold, fg = true, style.StyleMdH3
			}
			st := style.Span{
				Text:      "",
				Style:     fg,
				Bg:        "",
				Bold:      bold,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}
			cells[ri][ci] = inlineText(txt, st)
			widths[ci] = max(widths[ci], cells[ri][ci].width())
		}
	}
	// shrink the widest columns until the table fits
	avail := w - (3*cols + 1)
	for sum(widths) > avail && avail >= cols {
		wi := 0
		for i, v := range widths {
			if v > widths[wi] {
				wi = i
			}
		}
		widths[wi]--
	}
	border := func(s string) style.Span {
		return style.Span{
			Text:      s,
			Style:     style.StyleBorder,
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		}
	}
	rule := func(l, m, r string) style.Line {
		parts := make([]string, cols)
		for i, cw := range widths {
			parts[i] = strings.Repeat("─", cw+2)
		}
		return Row(FitSpans([]style.Span{border(l + strings.Join(parts, m) + r)}, w)...)
	}
	var out []style.Line
	var cp []Copy
	out = append(out, rule("┌", "┬", "┐"))
	cp = append(cp, Copy{
		Skip:      true,
		From:      0,
		Exact:     false,
		To:        0,
		Cont:      false,
		Space:     false,
		Cells:     nil,
		CellSpace: nil,
	})
	for ri := range rows {
		// wrap each cell to its column; the row is as tall as its tallest cell
		wrapped := make([][]mdWrappedLine, cols)
		height := 1
		for ci := 0; ci < cols; ci++ {
			wrapped[ci] = cells[ri][ci].wrap(widths[ci], true)
			height = max(height, len(wrapped[ci]))
		}
		for li := 0; li < height; li++ {
			spans := []style.Span{border("│")}
			x := 1 // the column the next span starts at
			c := Copy{
				Cont:      li > 0,
				Cells:     make([][2]int, cols),
				CellSpace: make([]bool, cols),
				Skip:      false,
				From:      0,
				Exact:     false,
				To:        0,
				Space:     false,
			}
			for ci := 0; ci < cols; ci++ {
				var cs Text
				if li < len(wrapped[ci]) {
					cs = wrapped[ci][li].text
				}
				// A grapheme wider than the column is left blank.
				cs = cs.Prefix(widths[ci])
				padN := widths[ci] - cs.width()
				left := 0
				if ci < len(aligns) {
					a := strings.TrimSpace(aligns[ci])
					switch {
					case strings.HasPrefix(a, ":") && strings.HasSuffix(a, ":"):
						left = padN / 2
					case strings.HasSuffix(a, ":"):
						left = padN
					}
				}
				spans = append(spans, PlainSpan(" "+strings.Repeat(" ", left)))
				spans = append(spans, cs.Spans()...)
				spans = append(spans, PlainSpan(strings.Repeat(" ", padN-left)+" "), border("│"))
				// the cell with its padding, so an empty column is selectable too
				c.Cells[ci] = [2]int{x, x + widths[ci] + 2}
				if li > 0 && li < len(wrapped[ci]) {
					c.CellSpace[ci] = wrapped[ci][li-1].space
				}
				x += widths[ci] + 3
			}
			out = append(out, Row(FitSpans(spans, w)...))
			cp = append(cp, c)
		}
		if ri == 0 {
			out = append(out, rule("├", "┼", "┤"))
			cp = append(cp, Copy{
				Skip:      true,
				From:      0,
				Exact:     false,
				To:        0,
				Cont:      false,
				Space:     false,
				Cells:     nil,
				CellSpace: nil,
			})
		}
	}
	out = append(out, rule("└", "┴", "┘"))
	cp = append(cp, Copy{
		Skip:      true,
		From:      0,
		Exact:     false,
		To:        0,
		Cont:      false,
		Space:     false,
		Cells:     nil,
		CellSpace: nil,
	})
	return out, cp
}

func sum(v []int) int {
	n := 0
	for _, x := range v {
		n += x
	}
	return n
}

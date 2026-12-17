package core

import (
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/screen"
)

func isMarkdown(path string) bool {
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
func inlineSpans(s string, base screen.Span) []screen.Span {
	var out []screen.Span
	var literal strings.Builder
	flush := func() {
		if literal.Len() > 0 {
			sp := base
			sp.Text = literal.String()
			out = append(out, sp)
			literal.Reset()
		}
	}
	add := func(text string, st screen.Span) {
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
				st.Style, st.Bg = screen.StyleMdCode, screen.StyleMdCodeBg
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
				st.Style, st.Underline = screen.StyleMdLink, true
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
				st.Style = screen.StyleMdImage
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

// inlineFlat is inlineSpans with a <br> as a space: for a heading, a cell of
// a table and the alt text of an image.
func inlineFlat(s string, base screen.Span) []screen.Span {
	spans := inlineSpans(s, base)
	for i := range spans {
		if spans[i].Text == "\n" {
			spans[i].Text = " "
		}
	}
	return spans
}

func inlineText(s string, base screen.Span) mdText {
	return mdGraphemes(inlineFlat(s, base))
}

// inlineRows is the inline text of a paragraph or a list item, cut where a
// <br> breaks it. The styles go on across a break: **a<br>b** is bold on
// both rows.
func inlineRows(s string) []mdText {
	var rows []mdText
	var cur []screen.Span
	for _, sp := range inlineSpans(s, screen.Span{}) {
		if sp.Text == "\n" {
			rows = append(rows, mdGraphemes(cur))
			cur = nil
			continue
		}
		cur = append(cur, sp)
	}
	return append(rows, mdGraphemes(cur))
}

// MdDoc is a Markdown document rendered at one width: the lines (what the
// preview Pane carries) and where the images go.
type MdDoc struct {
	Lines  []screen.Line
	Images []screen.PreviewImage
	// Copy says, for each of Lines, what of it copying takes (PreviewSel).
	Copy []MdCopy
	// Details are the rows of the summaries of the <details>, which a click
	// opens and closes.
	Details []MdDetailsRow
}

// MdDetailsRow is a row of the summary of a <details>. ID is its place
// among the <details> of the document, counted from 0 in the order they are
// written (nested ones too).
type MdDetailsRow struct{ Row, ID int }

// MdCopy is what copying takes of one row of a rendered document: its text,
// as a browser copies a rendered page. Decoration (bullets, quote bars,
// rules, the borders of tables and code blocks) and images are left out, and
// the rows of a paragraph cut by the width join up again.
type MdCopy struct {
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

// MdMedia is what MdOpts.mermaid and MdOpts.image return. Image is nil when
// Lines are the rows to show as they are. Otherwise Lines are the empty rows
// the image fills, and Image names it.
type MdMedia struct {
	Lines []screen.Line
	Image *screen.ImageRef
	// Copy, when set, says what copying takes of each of Lines (the source
	// of a diagram not drawn is code); otherwise a row is copied as text.
	Copy []MdCopy

	// Tight says the last row of the image is left empty (a small image is
	// centered in its rows), so it counts as the empty line after the block.
	Tight bool
}

// MdOpts supplies the pieces the renderer cannot produce itself.
type MdOpts struct {
	// mermaid returns the rows for a diagram (each at most w wide), or nil
	// to show the source as a plain code block.
	Mermaid func(code string, w int) *MdMedia
	// image returns the rows for a paragraph that is a single image, or nil
	// to show it as text.
	image func(alt, src string, w int) *MdMedia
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
	seq         *int // the next ID of a <details>, shared with the inner blocks

}

// PlainSpan is text in the editor colors.
func PlainSpan(text string) screen.Span { return screen.Span{Text: text} }

// MdRow is a line of the given spans.
func MdRow(spans ...screen.Span) screen.Line {
	if spans == nil {
		spans = []screen.Span{}
	}
	return screen.Line{Spans: spans}
}

// fitSpans makes spans exactly w cells wide: a longer line ends with "…", a
// shorter one is padded in the editor colors.
func fitSpans(spans []screen.Span, w int) []screen.Span {
	if w <= 0 {
		return nil
	}
	text := mdGraphemes(spans)
	sw := text.width()
	if sw > w {
		text = text.prefix(w - 1)
		spans = text.spans()
		tail := PlainSpan("…")
		if n := len(spans); n > 0 {
			tail = spans[n-1]
			tail.Text = "…"
		}
		spans = append(spans, tail)
		sw = text.width() + 1
	} else {
		spans = text.spans()
	}
	if sw < w {
		spans = append(spans, PlainSpan(strings.Repeat(" ", w-sw)))
	}
	return spans
}

// RenderMarkdown formats src into lines for a pane w columns wide. The lines
// are not padded to w: the drawing side fills the rest with the editor
// background. The structure of src is ParseMarkdown's; the widths are here.
func RenderMarkdown(src string, w int, o MdOpts) MdDoc {
	return formatMarkdown(ParseMarkdown(src, o.FrontMatter), w, o)
}

// formatMarkdown lays the blocks of a document out for a pane w columns wide.
func formatMarkdown(blocks []MdBlock, w int, o MdOpts) MdDoc {
	if o.seq == nil {
		o.seq = new(int)
	}
	var details []MdDetailsRow
	var out []screen.Line
	var images []screen.PreviewImage
	var cp []MdCopy          // what copying takes of each row of out
	fill := func(c MdCopy) { // c for each row added to out since the last call
		for len(cp) < len(out) {
			cp = append(cp, c)
		}
	}
	gapAt := -1 // the index in out of the empty line that separates blocks
	emit := func(prefix screen.Span, text mdText) {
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
			var spans []screen.Span
			if p.Text != "" {
				spans = append(spans, p)
			}
			out = append(out, MdRow(append(spans, l.text.spans()...)...))
			c := MdCopy{From: pw}
			if i > 0 {
				c.Cont, c.Space = true, lines[i-1].space
			}
			cp = append(cp, c)
		}
	}
	// emitBr is emit for a paragraph or a list item, whose <br>s start new
	// rows under its text.
	emitBr := func(prefix screen.Span, text string) {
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
			out = append(out, MdRow())
			cp = append(cp, MdCopy{})
			gapAt = len(out) - 1
		}
	}
	media := func(m *MdMedia) {
		if m.Image != nil {
			images = append(images, screen.PreviewImage{Row: len(out), Rows: len(m.Lines), Image: *m.Image})
		}
		out = append(out, m.Lines...)
		if m.Copy != nil && len(m.Copy) == len(m.Lines) {
			cp = append(cp, m.Copy...)
		}
		// the rows of an image have no text; a diagram or an image not
		// drawn yet shows its source or alt text and a note, which are
		fill(MdCopy{Skip: m.Image != nil})
		if m.Tight {
			gapAt = len(out) - 1
		}
	}
	rule := func() {
		out = append(out, MdRow(screen.Span{Text: strings.Repeat("─", w), Style: screen.StyleBorder}))
		cp = append(cp, MdCopy{Skip: true})
	}

	// nested lays out blocks inside another, each row after bar (two columns).
	nested := func(bar screen.Span, inner []MdBlock) {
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
			l.Spans = append([]screen.Span{bar}, l.Spans...)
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
		rows, pieces, widths := mdCodeRows(code, lang, w)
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
		case MdGap:
			gap()

		case MdPara:
			if alt, src, ok := soleImage(b.Text); ok && o.image != nil {
				if rendered := o.image(alt, src, w); rendered != nil {
					media(rendered)
					gap()
					continue
				}
			}
			emitBr(screen.Span{}, b.Text)
			gap()

		case MdFence:
			if strings.EqualFold(b.Lang, "mermaid") && o.Mermaid != nil {
				if rendered := o.Mermaid(strings.Join(b.Code, "\n"), w); rendered != nil {
					media(rendered)
					gap()
					continue
				}
			}
			codeBlock(b.Code, b.Lang)
			gap()

		case MdRule:
			rule()
			gap()

		case MdHeading:
			gap()
			fg := map[int]screen.Style{1: screen.StyleMdH1, 2: screen.StyleMdH2}[b.Level]
			if fg == "" {
				fg = screen.StyleMdH3
			}
			emit(screen.Span{}, inlineText(b.Text, screen.Span{Style: fg, Bold: true}))
			if b.Level <= 2 {
				rule()
			}
			gap()

		case MdQuote:
			nested(screen.Span{Text: "▎ ", Style: screen.StyleMdQuote}, b.Inner)
			gap()

		case MdDetails:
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
			emit(screen.Span{Text: mark, Style: screen.StyleMdListMark}, inlineText(summary, screen.Span{Style: screen.StyleMdH3, Bold: true}))
			if o.DetailsHint != nil {
				last := len(out) - 1
				cp[last].To = mdLineWidth(out[last]) // the hint is not copied
				if hint := "  " + o.DetailsHint(open); mdLineWidth(out[last])+ansi.StringWidth(hint) <= w {
					out[last].Spans = append(out[last].Spans, screen.Span{Text: hint, Style: screen.StyleLineNo})
				}
			}
			for r := row; r < len(out); r++ { // every row of a long summary
				details = append(details, MdDetailsRow{Row: r, ID: id})
			}
			if open {
				nested(screen.Span{Text: "│ ", Style: screen.StyleMdListMark}, b.Inner)
			} else {
				skipDetails(b.Inner, o.seq) // the ones inside keep their IDs
			}
			gap()

		case MdTableBlock:
			rows, copies := mdTable(b.Rows, b.Aligns, w)
			out = append(out, rows...)
			cp = append(cp, copies...)
			gap()

		case MdList:
			emitBr(screen.Span{Text: b.Prefix, Style: screen.StyleMdListMark}, b.Text)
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
	return MdDoc{Lines: out, Images: images, Copy: cp, Details: details}
}

// skipDetails counts the <details> in blocks that are not shown, so the ones
// after them keep their IDs.
func skipDetails(blocks []MdBlock, seq *int) {
	for _, b := range blocks {
		if b.Kind == MdDetails {
			*seq++
		}
		skipDetails(b.Inner, seq)
	}
}

// mdLineWidth is the width of a row of the preview.
func mdLineWidth(l screen.Line) int {
	n := 0
	for _, sp := range l.Spans {
		n += ansi.StringWidth(Visible(sp.Text))
	}
	return n
}

// shift moves the columns of c right by n (the quote bar before them).
func (c MdCopy) shift(n int) MdCopy {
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

func mdCodeBlock(code []string, lang string, w int) []screen.Line {
	rows, _, _ := mdCodeRows(code, lang, w)
	return rows
}

// mdCodeBlockCopy is mdCodeBlock with what copying takes of each row.
func mdCodeBlockCopy(code []string, lang string, w int) ([]screen.Line, []MdCopy) {
	rows, pieces, widths := mdCodeRows(code, lang, w)
	return rows, codeCopy(rows, pieces, widths)
}

// codeCopy says how the rows of a code block are copied: the code as it is,
// and nothing of the rows above and below it.
func codeCopy(rows []screen.Line, pieces map[int]codePiece, widths map[int]int) []MdCopy {
	cp := make([]MdCopy, len(rows))
	for row := range rows {
		cp[row] = MdCopy{Skip: true}
		if pw, ok := widths[row]; ok {
			cp[row] = MdCopy{Exact: true, From: 1, To: 1 + pw, Cont: pieces[row].cont}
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
func mdCodeRows(code []string, lang string, w int) (rows []screen.Line, pieces map[int]codePiece, widths map[int]int) {
	var lex chroma.Lexer
	if lang != "" {
		lex = lexers.Get(lang)
	}
	if lex != nil {
		lex = chroma.Coalesce(lex)
	}
	// the edge cells and the text are on the side background; the gap right
	// of a short line is on the editor background
	const bg = screen.StyleSideBg
	edge := screen.Span{Text: " ", Style: bg, Bg: bg}
	blank := MdRow(screen.Span{Text: strings.Repeat(" ", max(0, w)), Style: bg, Bg: bg})
	var out []screen.Line
	if lang != "" {
		out = append(out, MdRow(screen.Span{Text: Fit(" "+lang, w), Style: screen.StyleLineNo, Bg: bg}))
	} else {
		out = append(out, blank)
	}
	pieces = map[int]codePiece{}
	widths = map[int]int{}
	tw := w - 2
	for _, l := range code {
		if tw <= 0 {
			out = append(out, MdRow(edge, edge))
			continue
		}
		lines := mdGraphemes(LexSpans(l, lex)).wrap(tw, false)
		for i, line := range lines {
			pw := line.text.width()
			spans := line.text.spans()
			if pw > tw { // a single grapheme wider than the block
				spans = []screen.Span{PlainSpan("…")}
				pw = 1
			}
			if len(lines) > 1 {
				pieces[len(out)] = codePiece{cont: i > 0, width: pw}
			}
			widths[len(out)] = pw
			for j := range spans {
				spans[j].Bg = bg
			}
			row := append([]screen.Span{edge}, spans...)
			if pw < tw {
				row = append(row, PlainSpan(strings.Repeat(" ", tw-pw)))
			}
			out = append(out, MdRow(append(row, edge)...))
		}
	}
	out = append(out, blank)
	return out, pieces, widths
}

// mdTable makes a table, and what copying takes of each of its rows.
func mdTable(rows [][]string, aligns []string, w int) ([]screen.Line, []MdCopy) {
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	cells := make([][]mdText, len(rows))
	widths := make([]int, cols)
	for ri, r := range rows {
		cells[ri] = make([]mdText, cols)
		for ci := 0; ci < cols; ci++ {
			txt := ""
			if ci < len(r) {
				txt = r[ci]
			}
			st := screen.Span{}
			if ri == 0 {
				st.Bold, st.Style = true, screen.StyleMdH3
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
	border := func(s string) screen.Span { return screen.Span{Text: s, Style: screen.StyleBorder} }
	rule := func(l, m, r string) screen.Line {
		parts := make([]string, cols)
		for i, cw := range widths {
			parts[i] = strings.Repeat("─", cw+2)
		}
		return MdRow(fitSpans([]screen.Span{border(l + strings.Join(parts, m) + r)}, w)...)
	}
	var out []screen.Line
	var cp []MdCopy
	out = append(out, rule("┌", "┬", "┐"))
	cp = append(cp, MdCopy{Skip: true})
	for ri := range rows {
		// wrap each cell to its column; the row is as tall as its tallest cell
		wrapped := make([][]mdWrappedLine, cols)
		height := 1
		for ci := 0; ci < cols; ci++ {
			wrapped[ci] = cells[ri][ci].wrap(widths[ci], true)
			height = max(height, len(wrapped[ci]))
		}
		for li := 0; li < height; li++ {
			spans := []screen.Span{border("│")}
			x := 1 // the column the next span starts at
			c := MdCopy{Cont: li > 0, Cells: make([][2]int, cols), CellSpace: make([]bool, cols)}
			for ci := 0; ci < cols; ci++ {
				var cs mdText
				if li < len(wrapped[ci]) {
					cs = wrapped[ci][li].text
				}
				// A grapheme wider than the column is left blank.
				cs = cs.prefix(widths[ci])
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
				spans = append(spans, cs.spans()...)
				spans = append(spans, PlainSpan(strings.Repeat(" ", padN-left)+" "), border("│"))
				// the cell with its padding, so an empty column is selectable too
				c.Cells[ci] = [2]int{x, x + widths[ci] + 2}
				if li > 0 && li < len(wrapped[ci]) {
					c.CellSpace[ci] = wrapped[ci][li-1].space
				}
				x += widths[ci] + 3
			}
			out = append(out, MdRow(fitSpans(spans, w)...))
			cp = append(cp, c)
		}
		if ri == 0 {
			out = append(out, rule("├", "┼", "┤"))
			cp = append(cp, MdCopy{Skip: true})
		}
	}
	out = append(out, rule("└", "┴", "┘"))
	cp = append(cp, MdCopy{Skip: true})
	return out, cp
}

func sum(v []int) int {
	n := 0
	for _, x := range v {
		n += x
	}
	return n
}

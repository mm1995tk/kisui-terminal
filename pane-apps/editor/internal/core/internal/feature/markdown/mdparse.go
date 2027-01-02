package markdown

import (
	"regexp"
	"strings"
)

var (
	mdOrderedRe = regexp.MustCompile(`^(\s*)(\d+)[.)]\s+(.*)$`)
	mdBulletRe  = regexp.MustCompile(`^(\s*)[-*+]\s+(.*)$`)
	mdHeadingRe = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	mdFenceRe   = regexp.MustCompile("^\\s*(```+|~~~+)\\s*([^\\s`]*)")
	mdTableSep  = regexp.MustCompile(`^\s*\|?\s*:?-{1,}:?\s*(\|\s*:?-{1,}:?\s*)*\|?\s*$`)
	// mdTagRe is an HTML tag at the start of the text: <b>, </b>, <br/>, <a href="…">
	// (an attribute value in quotes may hold < and >)
	mdTagRe = regexp.MustCompile(`^</?[A-Za-z][A-Za-z0-9-]*(?:\s+[^\s"'<>=/]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s"'<>=` + "`" + `]+))?)*\s*/?>`)
	// mdDetailsRe is the start of a <details>, with its attributes
	mdDetailsRe     = regexp.MustCompile(`(?i)^<details(\s[^>]*)?>`)
	mdDetailsOpenRe = regexp.MustCompile(`(?i)<details[\s>]`)
	// mdDetailsOpenAtRe and mdDetailsEndAtRe are a <details> and a
	// </details> at the start of the text
	mdDetailsOpenAtRe = regexp.MustCompile(`(?i)^<details[\s>]`)
	mdDetailsEndAtRe  = regexp.MustCompile(`(?i)^</details\s*>`)
	mdSummaryRe       = regexp.MustCompile(`(?is)<summary(?:\s[^>]*)?>(.*?)</summary\s*>`)
	mdAttrValueRe     = regexp.MustCompile(`=\s*(?:"[^"]*"|'[^']*')`) // a quoted attribute value
	// mdBrRe is a line break written in HTML
	mdBrRe = regexp.MustCompile(`(?i)^<br\s*/?>$`)
)

// HTML in Markdown is shown a little as GitHub shows it, without growing into
// an HTML renderer: comments are hidden, <br> breaks the line, and other tags
// are left out with the text between them kept.

// stripComments removes the HTML comments (<!-- … -->) from line. open says a
// comment begun on an earlier line is still open at its start; the result
// says whether one is open at its end. Code spans are left as they are.
func stripComments(line string, open bool) (string, bool) {
	var sb strings.Builder
	for i := 0; i < len(line); {
		if open {
			end := strings.Index(line[i:], "-->")
			if end < 0 {
				return sb.String(), true
			}
			i += end + 3
			open = false
			if strings.HasSuffix(sb.String(), " ") { // "a <!-- x --> b" is "a b"
				for i < len(line) && line[i] == ' ' {
					i++
				}
			}
			continue
		}
		switch {
		case line[i] == '\\' && i+1 < len(line): // an escaped character, such as \<!--
			sb.WriteString(line[i : i+2])
			i += 2
		case line[i] == '`':
			n := 1
			for i+n < len(line) && line[i+n] == '`' {
				n++
			}
			fence := line[i : i+n]
			if end := strings.Index(line[i+n:], fence); end >= 0 {
				sb.WriteString(line[i : i+n+end+n])
				i += n + end + n
				continue
			}
			sb.WriteString(fence)
			i += n
		case strings.HasPrefix(line[i:], "<!--"):
			open = true
			i += 4
		default:
			sb.WriteByte(line[i])
			i++
		}
	}
	return sb.String(), open
}

// dropComments removes the HTML comments from lines, outside fenced code. A
// line that held only a comment, or only the inside of one, is dropped: it
// leaves nothing, not even an empty line. It runs before the blocks are
// found, so the lines a table, a list item or a quote takes are without
// comments too.
func dropComments(lines []string) []string {
	out := make([]string, 0, len(lines))
	open := false // a comment is open
	fence := ""   // the fence of the code block the line is in
	depth := 0    // the quotes the code block is in
	for _, line := range lines {
		if d, _ := unquote(line); fence != "" && d < depth {
			fence = "" // the quote ended, and the code block in it with it
		}
		switch {
		case fence != "":
			d, inner := unquote(line)
			if t := strings.TrimSpace(inner); d == depth && len(t) >= len(fence) && strings.Trim(t, string(fence[0])) == "" {
				fence = ""
			}
		case !open && fenceOpens(line):
			d, inner := unquote(line)
			fence, depth = mdFenceRe.FindStringSubmatch(inner)[1], d
		case open || strings.Contains(line, "<!--"):
			stripped, stillOpen := stripComments(line, open)
			open = stillOpen
			if strings.TrimSpace(stripped) == "" && strings.TrimSpace(line) != "" {
				continue
			}
			if s := strings.TrimSpace(stripped); s == ">" && strings.TrimSpace(line) != ">" {
				continue // a quoted line that held only a comment
			}
			line = stripped
		}
		out = append(out, line)
	}
	return out
}

// parseDetails reads a <details> that starts on line i, whose tag has the
// attributes attrs and is followed by rest on its line. It returns the block,
// the last line it took: the one with its </details> (nested ones are
// counted), or the last line of the document when there is none, and what
// follows the </details> on that line. Tags inside code blocks and code spans
// are text, not tags. The summary is the text of its own <summary> (not of a
// nested <details> or of code); the rest is parsed as Markdown.
func parseDetails(lines []string, i int, attrs, rest string, level int) (Block, int, string) {
	depth, fence, after := 1, "", ""
	quotes := 0 // the quotes the code block is in
	body := []string{}
	masked := []string{}                      // body with the code blanked out, at the same length
	take := func(s string, first bool) bool { // adds s up to the </details> that closes; reports whether it closed
		if !first {
			d, inner := unquote(s)
			if fence != "" && d < quotes {
				fence = "" // the quote ended, and the code block in it with it
			}
			switch {
			case fence != "":
				if c := mdFenceRe.FindStringSubmatch(inner); c != nil && strings.HasPrefix(c[1], fence[:1]) && len(c[1]) >= len(fence) && strings.TrimSpace(inner[len(c[0]):]) == "" {
					fence = ""
				}
				body, masked = append(body, s), append(masked, strings.Repeat(" ", len(s)))
				return false
			case mdFenceRe.MatchString(inner):
				fence, quotes = mdFenceRe.FindStringSubmatch(inner)[1], d
				body, masked = append(body, s), append(masked, strings.Repeat(" ", len(s)))
				return false
			}
		}
		var from, to int
		if from, to, depth = detailsEnd(s, depth); from >= 0 {
			body, masked = append(body, s[:from]), append(masked, maskCode(s[:from]))
			after = s[to:]
			return true
		}
		body, masked = append(body, s), append(masked, maskCode(s))
		return false
	}
	closed := take(rest, true)
	for !closed && i+1 < len(lines) {
		i++
		closed = take(lines[i], false)
	}
	text, mask := strings.Join(body, "\n"), strings.Join(masked, "\n")
	summary := ""
	own := mask // only up to a nested <details>, whose summary is its own
	if loc := mdDetailsOpenRe.FindStringIndex(mask); loc != nil {
		own = mask[:loc[0]]
	}
	if loc := mdSummaryRe.FindStringSubmatchIndex(own); loc != nil {
		summary = strings.Join(strings.Fields(text[loc[2]:loc[3]]), " ")
		text = text[:loc[0]] + text[loc[1]:]
	}
	open := false
	for f := range strings.FieldsSeq(strings.ToLower(mdAttrValueRe.ReplaceAllString(attrs, ""))) {
		open = open || f == "open" || strings.HasPrefix(f, "open=")
	}
	return Block{
		Kind:     Details,
		Text:     summary,
		Inner:    parseMarkdown(text, false, level+1),
		Open:     open,
		Lang:     "",
		Code:     nil,
		Level:    0,
		Prefix:   "",
		GapAfter: false,
		Rows:     nil,
		Aligns:   nil,
	}, i, after
}

// detailsEnd finds, in a line s read inside depth <details>, the </details>
// that closes the outermost one: the bytes [from, to) it takes. It reads s
// from the start and stops there, so the text after it is left for the next
// block. When s does not close it, from is -1 and left is the depth at the
// end of s. Tags inside code spans are text, as in maskCode.
func detailsEnd(s string, depth int) (from, to, left int) {
	for i := 0; i < len(s); {
		j := strings.IndexAny(s[i:], "`<")
		if j < 0 {
			break
		}
		i += j
		if s[i] == '`' {
			n := 0
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			if end := strings.Index(s[i+n:], s[i:i+n]); end >= 0 {
				i += n + end + n
			} else {
				i += n
			}
			continue
		}
		if loc := mdDetailsEndAtRe.FindStringIndex(s[i:]); loc != nil {
			if depth--; depth == 0 {
				return i, i + loc[1], 0
			}
			i += loc[1]
			continue
		}
		if mdDetailsOpenAtRe.MatchString(s[i:]) {
			depth++
		}
		i++
	}
	return -1, -1, depth
}

// maskCode is s with the code spans (`…`) blanked out, at the same length, so
// the tags in them are not found.
func maskCode(s string) string {
	b := []byte(s)
	for i := 0; i < len(b); {
		if b[i] != '`' {
			i++
			continue
		}
		n := 0
		for i+n < len(b) && b[i+n] == '`' {
			n++
		}
		tick := strings.Repeat("`", n)
		end := strings.Index(string(b[i+n:]), tick)
		if end < 0 {
			i += n
			continue
		}
		for j := i; j < i+n+end+n; j++ {
			if b[j] != '\n' {
				b[j] = ' '
			}
		}
		i += n + end + n
	}
	return string(b)
}

// unquote is line without the ">" marks of the quotes it is in, and how
// many there were.
func unquote(line string) (int, string) {
	d := 0
	for {
		t := strings.TrimLeft(line, " ")
		if !strings.HasPrefix(t, ">") {
			return d, line
		}
		line = strings.TrimPrefix(t[1:], " ")
		d++
	}
}

// fenceOpens reports whether line opens a code block, in a quote or not.
func fenceOpens(line string) bool {
	_, inner := unquote(line)
	return mdFenceRe.MatchString(inner)
}

// tagsOnly reports whether line is HTML tags and nothing else, such as
// <div align="center"> or </details> on a line of their own.
func tagsOnly(line string) bool {
	s := strings.TrimSpace(line)
	if s == "" {
		return false
	}
	for s != "" {
		m := mdTagRe.FindString(s)
		if m == "" {
			return false
		}
		s = strings.TrimSpace(s[len(m):])
	}
	return true
}

type listMatch struct {
	indent int
	marker string
	text   string
}

func listItem(line string) *listMatch {
	if m := mdBulletRe.FindStringSubmatch(line); m != nil {
		listMatch2 := listMatch{indent: len(m[1]), marker: "•", text: m[2]}
		return &listMatch2
	}
	if m := mdOrderedRe.FindStringSubmatch(line); m != nil {
		listMatch3 := listMatch{indent: len(m[1]), marker: m[2] + ".", text: m[3]}
		return &listMatch3
	}
	return nil
}

func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// isRule reports whether line is a thematic break (---, ***, ___).
func isRule(line string) bool {
	s := strings.ReplaceAll(strings.TrimSpace(line), " ", "")
	if len(s) < 3 || strings.Trim(s, string(s[0])) != "" {
		return false
	}
	return s[0] == '-' || s[0] == '*' || s[0] == '_'
}

// Kind says what an Block is.
type Kind int

const (
	Gap     Kind = iota // a blank line between blocks
	Para                // Text, the lines of a paragraph joined by spaces
	Fence               // Code and Lang, a fenced block (or YAML front matter)
	Rule                // a thematic break
	Heading             // Level and Text
	Quote               // Inner, the blocks of the quoted text
	Table               // Rows and Aligns
	List                // Prefix (indent, marker, checkbox) and Text
	Details             // Text (the summary), Inner and Open: a <details> of HTML
)

// Block is one block of a Markdown document, before it has a width. Text and
// code are as written; how they wrap, where a table's columns are and how wide
// a rule is belong to the TUI (formatMarkdown). A block other than Gap is
// followed by a gap when it is formatted, except an List, which says so with
// GapAfter, and an Heading, which is preceded by one too.
type Block struct {
	Kind     Kind
	Text     string
	Lang     string
	Code     []string
	Level    int
	Prefix   string
	GapAfter bool
	Rows     [][]string
	Aligns   []string
	Inner    []Block
	Open     bool // an Details written <details open>
}

// Parse splits src into blocks. frontMatter shows a leading block
// fenced by "---" lines as YAML instead of rules around a paragraph.
func Parse(src string, frontMatter bool) []Block {
	return parseMarkdown(src, frontMatter, 0)
}

// mdMaxNesting is how deep quotes and <details> nest. Inside that many, a
// quote or a <details> is not a block of its own any more: its lines are read
// as text at the same level. Every level reads and lays out its text again,
// so the limit keeps the work in proportion to the size of the text.
const mdMaxNesting = 8

// parseMarkdown is Parse for text inside level quotes and <details>.
func parseMarkdown(src string, frontMatter bool, level int) []Block {
	nest := level < mdMaxNesting
	var out []Block
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	start := 0
	if frontMatter && len(lines) > 0 && strings.TrimRight(lines[0], " \t") == "---" {
		for j := 1; j < len(lines); j++ {
			if t := strings.TrimRight(lines[j], " \t"); t == "---" || t == "..." {
				out = append(out, Block{
					Kind:     Fence,
					Code:     lines[1:j],
					Lang:     "yaml",
					Text:     "",
					Level:    0,
					Prefix:   "",
					GapAfter: false,
					Rows:     nil,
					Aligns:   nil,
					Inner:    nil,
					Open:     false,
				})
				start = j + 1
				break
			}
		}
	}
	var para []string
	flushPara := func() {
		if len(para) == 0 {
			return
		}
		out = append(out, Block{
			Kind:     Para,
			Text:     strings.Join(para, " "),
			Lang:     "",
			Code:     nil,
			Level:    0,
			Prefix:   "",
			GapAfter: false,
			Rows:     nil,
			Aligns:   nil,
			Inner:    nil,
			Open:     false,
		})
		para = nil
	}

	lines = append(lines[:start:start], dropComments(lines[start:])...)
	for i := start; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")

		if m := mdFenceRe.FindStringSubmatch(line); m != nil {
			flushPara()
			fence, lang := m[1], m[2]
			var code []string
			for i++; i < len(lines); i++ {
				if t := strings.TrimSpace(lines[i]); len(t) >= len(fence) && strings.Trim(t, string(fence[0])) == "" {
					break
				}
				code = append(code, lines[i])
			}
			out = append(out, Block{
				Kind:     Fence,
				Code:     code,
				Lang:     lang,
				Text:     "",
				Level:    0,
				Prefix:   "",
				GapAfter: false,
				Rows:     nil,
				Aligns:   nil,
				Inner:    nil,
				Open:     false,
			})
			continue
		}

		if m := mdDetailsRe.FindStringSubmatchIndex(strings.TrimSpace(line)); m != nil && nest {
			flushPara()
			t := strings.TrimSpace(line)
			attrs := ""
			if m[2] >= 0 {
				attrs = t[m[2]:m[3]]
			}
			var b Block
			var after string
			b, i, after = parseDetails(lines, i, attrs, t[m[1]:], level)
			out = append(out, b)
			if strings.TrimSpace(after) != "" { // more on the line of the </details>
				lines[i] = after
				i--
			}
			continue
		}

		switch {
		case strings.TrimSpace(line) == "" || tagsOnly(line):
			flushPara()
			out = append(out, Block{
				Kind:     Gap,
				Text:     "",
				Lang:     "",
				Code:     nil,
				Level:    0,
				Prefix:   "",
				GapAfter: false,
				Rows:     nil,
				Aligns:   nil,
				Inner:    nil,
				Open:     false,
			})
			continue
		case isRule(line):
			flushPara()
			out = append(out, Block{
				Kind:     Rule,
				Text:     "",
				Lang:     "",
				Code:     nil,
				Level:    0,
				Prefix:   "",
				GapAfter: false,
				Rows:     nil,
				Aligns:   nil,
				Inner:    nil,
				Open:     false,
			})
			continue
		}

		if m := mdHeadingRe.FindStringSubmatch(line); m != nil {
			flushPara()
			out = append(out, Block{
				Kind:     Heading,
				Level:    len(m[1]),
				Text:     m[2],
				Lang:     "",
				Code:     nil,
				Prefix:   "",
				GapAfter: false,
				Rows:     nil,
				Aligns:   nil,
				Inner:    nil,
				Open:     false,
			})
			continue
		}

		if strings.HasPrefix(strings.TrimSpace(line), ">") && nest {
			flushPara()
			var q []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				q = append(q, strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">"), " "))
			}
			i--
			out = append(out, Block{
				Kind:     Quote,
				Inner:    parseMarkdown(strings.Join(q, "\n"), false, level+1),
				Text:     "",
				Lang:     "",
				Code:     nil,
				Level:    0,
				Prefix:   "",
				GapAfter: false,
				Rows:     nil,
				Aligns:   nil,
				Open:     false,
			})
			continue
		}

		if i+1 < len(lines) && strings.Contains(line, "|") && mdTableSep.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "-") {
			flushPara()
			rows := [][]string{splitRow(line)}
			aligns := splitRow(lines[i+1])
			for i += 2; i < len(lines) && strings.Contains(lines[i], "|") && strings.TrimSpace(lines[i]) != ""; i++ {
				rows = append(rows, splitRow(lines[i]))
			}
			i--
			out = append(out, Block{
				Kind:     Table,
				Rows:     rows,
				Aligns:   aligns,
				Text:     "",
				Lang:     "",
				Code:     nil,
				Level:    0,
				Prefix:   "",
				GapAfter: false,
				Inner:    nil,
				Open:     false,
			})
			continue
		}

		if lm := listItem(line); lm != nil {
			flushPara()
			prefix := strings.Repeat("  ", lm.indent/2) + lm.marker + " "
			// continuation lines belonging to this item
			text := lm.text
			for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" && listItem(lines[i+1]) == nil && strings.HasPrefix(lines[i+1], " ") && !mdFenceRe.MatchString(lines[i+1]) {
				i++
				text += " " + strings.TrimSpace(lines[i])
			}
			if strings.HasPrefix(text, "[ ] ") || strings.HasPrefix(text, "[x] ") || strings.HasPrefix(text, "[X] ") {
				box := "☐ "
				if text[1] != ' ' {
					box = "☑ "
				}
				text = text[4:]
				prefix += box
			}
			out = append(out, Block{
				Kind:     List,
				Prefix:   prefix,
				Text:     text,
				GapAfter: i+1 >= len(lines) || listItem(lines[i+1]) == nil,
				Lang:     "",
				Code:     nil,
				Level:    0,
				Rows:     nil,
				Aligns:   nil,
				Inner:    nil,
				Open:     false,
			})
			continue
		}

		para = append(para, strings.TrimSpace(line))
	}
	flushPara()
	return out
}

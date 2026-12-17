package core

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
	// mdDetailsRe is the start of a <details>: its attributes and what follows
	mdDetailsRe     = regexp.MustCompile(`(?i)^<details(\s[^>]*)?>(.*)$`)
	mdDetailsOpenRe = regexp.MustCompile(`(?i)<details[\s>]`)
	mdDetailsEndRe  = regexp.MustCompile(`(?i)</details\s*>`)
	mdSummaryRe     = regexp.MustCompile(`(?is)<summary(?:\s[^>]*)?>(.*?)</summary\s*>`)
	mdAttrValueRe   = regexp.MustCompile(`=\s*(?:"[^"]*"|'[^']*')`) // a quoted attribute value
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
func parseDetails(lines []string, i int, attrs, rest string) (MdBlock, int, string) {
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
		code := maskCode(s)
		ends := mdDetailsEndRe.FindAllStringIndex(code, -1)
		opens := mdDetailsOpenRe.FindAllStringIndex(code, -1)
		for _, loc := range ends {
			for len(opens) > 0 && opens[0][0] < loc[0] {
				depth++
				opens = opens[1:]
			}
			depth--
			if depth == 0 {
				body, masked = append(body, s[:loc[0]]), append(masked, code[:loc[0]])
				after = s[loc[1]:]
				return true
			}
		}
		depth += len(opens)
		body, masked = append(body, s), append(masked, code)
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
	return MdBlock{Kind: MdDetails, Text: summary, Inner: ParseMarkdown(text, false), Open: open}, i, after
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
		return &listMatch{len(m[1]), "•", m[2]}
	}
	if m := mdOrderedRe.FindStringSubmatch(line); m != nil {
		return &listMatch{len(m[1]), m[2] + ".", m[3]}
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

// MdKind says what an MdBlock is.
type MdKind int

const (
	MdGap        MdKind = iota // a blank line between blocks
	MdPara                     // Text, the lines of a paragraph joined by spaces
	MdFence                    // Code and Lang, a fenced block (or YAML front matter)
	MdRule                     // a thematic break
	MdHeading                  // Level and Text
	MdQuote                    // Inner, the blocks of the quoted text
	MdTableBlock               // Rows and Aligns
	MdList                     // Prefix (indent, marker, checkbox) and Text
	MdDetails                  // Text (the summary), Inner and Open: a <details> of HTML
)

// MdBlock is one block of a Markdown document, before it has a width. Text and
// code are as written; how they wrap, where a table's columns are and how wide
// a rule is belong to the TUI (formatMarkdown). A block other than MdGap is
// followed by a gap when it is formatted, except an MdList, which says so with
// GapAfter, and an MdHeading, which is preceded by one too.
type MdBlock struct {
	Kind     MdKind
	Text     string
	Lang     string
	Code     []string
	Level    int
	Prefix   string
	GapAfter bool
	Rows     [][]string
	Aligns   []string
	Inner    []MdBlock
	Open     bool // an MdDetails written <details open>
}

// ParseMarkdown splits src into blocks. frontMatter shows a leading block
// fenced by "---" lines as YAML instead of rules around a paragraph.
func ParseMarkdown(src string, frontMatter bool) []MdBlock {
	var out []MdBlock
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	start := 0
	if frontMatter && len(lines) > 0 && strings.TrimRight(lines[0], " \t") == "---" {
		for j := 1; j < len(lines); j++ {
			if t := strings.TrimRight(lines[j], " \t"); t == "---" || t == "..." {
				out = append(out, MdBlock{Kind: MdFence, Code: lines[1:j], Lang: "yaml"})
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
		out = append(out, MdBlock{Kind: MdPara, Text: strings.Join(para, " ")})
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
			out = append(out, MdBlock{Kind: MdFence, Code: code, Lang: lang})
			continue
		}

		if m := mdDetailsRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			flushPara()
			var b MdBlock
			var after string
			b, i, after = parseDetails(lines, i, m[1], m[2])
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
			out = append(out, MdBlock{Kind: MdGap})
			continue
		case isRule(line):
			flushPara()
			out = append(out, MdBlock{Kind: MdRule})
			continue
		}

		if m := mdHeadingRe.FindStringSubmatch(line); m != nil {
			flushPara()
			out = append(out, MdBlock{Kind: MdHeading, Level: len(m[1]), Text: m[2]})
			continue
		}

		if strings.HasPrefix(strings.TrimSpace(line), ">") {
			flushPara()
			var q []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				q = append(q, strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">"), " "))
			}
			i--
			out = append(out, MdBlock{Kind: MdQuote, Inner: ParseMarkdown(strings.Join(q, "\n"), false)})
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
			out = append(out, MdBlock{Kind: MdTableBlock, Rows: rows, Aligns: aligns})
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
			out = append(out, MdBlock{Kind: MdList, Prefix: prefix, Text: text, GapAfter: i+1 >= len(lines) || listItem(lines[i+1]) == nil})
			continue
		}

		para = append(para, strings.TrimSpace(line))
	}
	flushPara()
	return out
}

package core

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// HoverCell is one rune with the name of its color (a heading's is bold).
type HoverCell struct {
	R  rune
	St screen.Style
}

// hoverLine is one logical line of the popup. code lines get a darker band.
type hoverLine struct {
	cells []HoverCell
	code  bool
	rule  bool // horizontal rule, drawn at the popup width
}

var mdLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

// textCells styles one markdown text line: headings, `inline code`, links.
func textCells(l string) [][]HoverCell {
	head := false
	if t := strings.TrimLeft(l, "#"); len(t) < len(l) && strings.HasPrefix(t, " ") {
		l, head = strings.TrimSpace(t), true
	}
	l = mdLink.ReplaceAllString(l, "$1")
	var cs []HoverCell
	inCode, escaped := false, false
	for _, r := range l {
		if !inCode && !escaped && r == '\\' {
			escaped = true
			continue
		}
		wasEscaped := escaped
		if escaped {
			escaped = false
			if !isMdPunct(r) { // not an escape: the backslash is text
				cs = append(cs, textCell('\\', head))
			}
		}
		switch {
		case r == '`' && !wasEscaped:
			inCode = !inCode
		case inCode:
			cs = append(cs, HoverCell{R: VisibleRune(r), St: screen.StyleHoverInline})
		default:
			cs = append(cs, textCell(r, head))
		}
	}
	if escaped { // a backslash at the end of the line
		cs = append(cs, textCell('\\', head))
	}
	return [][]HoverCell{cs}
}

func textCell(r rune, head bool) HoverCell {
	if head {
		return HoverCell{R: VisibleRune(r), St: screen.StyleHoverHead}
	}
	return HoverCell{R: VisibleRune(r)}
}

// isMdPunct reports whether a backslash before r is a Markdown escape: in
// CommonMark any ASCII punctuation may be escaped (gopls writes os.Args\[1:]).
func isMdPunct(r rune) bool {
	return r < 0x80 && unicode.IsPunct(r) || strings.ContainsRune("$+<=>^`|~", r)
}

// codeCells syntax-highlights a fenced block, one cell slice per line.
func codeCells(lang string, lines []string) [][]HoverCell {
	out := make([][]HoverCell, len(lines))
	for i, l := range lines {
		for _, r := range l {
			out[i] = append(out[i], HoverCell{R: VisibleRune(r)})
		}
	}
	var lx chroma.Lexer
	if lang != "" {
		lx = lexers.Get(lang)
	}
	if lx == nil {
		return out
	}
	colors := LexColors(chroma.Coalesce(lx), ChromaStyle, lines)
	for i, lc := range colors {
		for j := range out[i] {
			if j < len(lc) {
				out[i][j].St = syntaxStyleOf(lc[j])
			}
		}
	}
	return out
}

func isBlank(l hoverLine) bool { return !l.code && !l.rule && len(l.cells) == 0 }

// parseHover converts hover markdown into logical lines: one per text line and
// one per line of a fenced block, not yet wrapped. Wrapping needs the width of
// the popup, which is the TUI's (wrapHover).
func parseHover(text string) []hoverLine {
	var out []hoverLine
	var fence []string
	fenceLang := ""
	inFence := false
	flush := func() {
		cells := codeCells(fenceLang, fence)
		for _, cs := range cells {
			out = append(out, hoverLine{cells: cs, code: true})
		}
		if len(cells) == 0 {
			out = append(out, hoverLine{code: true})
		}
	}
	for l := range strings.SplitSeq(strings.TrimSpace(strings.ReplaceAll(text, "\r", "")), "\n") {
		l = strings.ReplaceAll(l, "\t", "    ")
		trim := strings.TrimSpace(l)
		if after, ok := strings.CutPrefix(trim, "```"); ok {
			if inFence {
				flush()
				fence = nil
			} else {
				fenceLang = strings.TrimSpace(after)
			}
			inFence = !inFence
			continue
		}
		if inFence {
			fence = append(fence, l)
			continue
		}
		switch trim {
		case "---", "***", "___":
			out = append(out, hoverLine{rule: true})
		case "":
			// One blank line is enough: gopls sends two before its rule.
			if n := len(out); n == 0 || !isBlank(out[n-1]) {
				out = append(out, hoverLine{})
			}
		default:
			out = append(out, hoverLine{cells: textCells(l)[0]})
		}
	}
	if inFence { // unterminated fence
		flush()
	}
	return out
}

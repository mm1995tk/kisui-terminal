package lspui

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
)

// HoverCell is one rune with the name of its color (a heading's is bold).
// Link is the URL it opens when it is part of a link.
type HoverCell struct {
	R    rune
	St   style.Style
	Link string
}

// hoverLine is one line of the popup.
type hoverLine struct {
	cells []HoverCell
	code  bool
	head  int  // a section's heading: the section's index + 1 (0: not a heading)
	rule  bool // the line between two sections, drawn at the popup width
}

// HoverKind is what a section of the hover popup holds.
type HoverKind int

const (
	HoverDiagnostic HoverKind = iota // a diagnostic at the place
	HoverSignature                   // the code block the hover begins with
	HoverDoc                         // the rest of the hover text
)

// HoverDiag is a diagnostic shown in the hover popup.
type HoverDiag struct {
	Severity int // as in LSP: 1 error, 2 warning, 3 information, 4 hint
	Message  string
	Label    string // the server's name for it (source, and code when it has one)
	Href     string // the page that explains it, or ""
}

// hoverSection is one section of the popup, not yet wrapped.
type hoverSection struct {
	kind     HoverKind
	sev      int         // a diagnostic's severity
	sevStyle style.Style // its color (NewHoverView)
	lines    []hoverLine
	copy     string // what y copies
}

var (
	mdLinkAt = regexp.MustCompile(`^\[([^\]]*)\]\(([^)\s]*)[^)]*\)`)
	urlAt    = regexp.MustCompile("^https?://[^\\s<>()\\[\\]\"'`]+")
)

// textCells styles one markdown text line: headings, `inline code`, links
// and bare URLs. A backslash escape shows the character it escapes.
func textCells(l string) []HoverCell {
	head := false
	if t := strings.TrimLeft(l, "#"); len(t) < len(l) && strings.HasPrefix(t, " ") {
		l, head = strings.TrimSpace(t), true
	}
	return inlineCells(l, head, "")
}

func inlineCells(s string, head bool, link string) []HoverCell {
	var cs []HoverCell
	inCode := false
	add := func(r rune) {
		st := style.Style("")
		switch {
		case inCode:
			st = style.StyleHoverInline
		case link != "":
			st = style.StyleMdLink
		case head:
			st = style.StyleHoverHead
		}
		cs = append(cs, HoverCell{R: cells.VisibleRune(r), St: st, Link: link})
	}
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !inCode {
			if r == '\\' && i+size < len(s) {
				if n, nsize := utf8.DecodeRuneInString(s[i+size:]); isMdPunct(n) {
					add(n)
					i += size + nsize
					continue
				}
			}
			if r == '[' && link == "" {
				if m := mdLinkAt.FindStringSubmatch(s[i:]); m != nil {
					cs = append(cs, inlineCells(m[1], head, m[2])...)
					i += len(m[0])
					continue
				}
			}
			if r == 'h' && link == "" && (i == 0 || !isWordByte(s[i-1])) {
				if u := strings.TrimRight(urlAt.FindString(s[i:]), ".,;:!?"); u != "" {
					cs = append(cs, inlineCells(u, head, u)...)
					i += len(u)
					continue
				}
			}
		}
		if r == '`' {
			inCode = !inCode
			i += size
			continue
		}
		add(r)
		i += size
	}
	return cs
}

func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// isMdPunct reports whether a backslash before r is a Markdown escape: in
// CommonMark any ASCII punctuation may be escaped (gopls writes os.Args\[1:]).
func isMdPunct(r rune) bool {
	return r < 0x80 && unicode.IsPunct(r) || strings.ContainsRune("$+<=>^`|~", r)
}

// codeCells makes the cells of a fenced block in the language lang, one slice
// per line. Unless colored they have no colors (for what is only copied).
func codeCells(lang string, lines []string, colored bool) [][]HoverCell {
	out := make([][]HoverCell, len(lines))
	for i, l := range lines {
		for _, r := range l {
			out[i] = append(out[i], HoverCell{R: cells.VisibleRune(r), St: "", Link: ""})
		}
	}
	if lang == "" || !colored {
		return out
	}
	for i, lc := range syntax.Block(lang, lines) {
		for j := range out[i] {
			if j < len(lc) {
				out[i][j].St = lc[j]
			}
		}
	}
	return out
}

func isBlank(l hoverLine) bool { return !l.code && !l.rule && len(l.cells) == 0 }

// parseHover converts hover markdown into logical lines: one per text line and
// one per line of a fenced block, not yet wrapped, its code colored with the
// current theme when colored is set. Wrapping needs the width of the popup, which is the TUI's
// (wrapHover).
func parseHover(text string, colored bool) []hoverLine {
	var out []hoverLine
	var fence []string
	fenceLang := ""
	inFence := false
	flush := func() {
		cells := codeCells(fenceLang, fence, colored)
		for _, cs := range cells {
			out = append(out, hoverLine{
				cells: cs,
				code:  true,
				head:  0,
				rule:  false,
			})
		}
		if len(cells) == 0 {
			out = append(out, hoverLine{
				code:  true,
				cells: nil,
				head:  0,
				rule:  false,
			})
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
			out = append(out, hoverLine{
				rule:  true,
				cells: nil,
				code:  false,
				head:  0,
			})
		case "":
			// One blank line is enough: gopls sends two before its rule.
			if n := len(out); n == 0 || !isBlank(out[n-1]) {
				out = append(out, hoverLine{
					cells: nil,
					code:  false,
					head:  0,
					rule:  false,
				})
			}
		default:
			out = append(out, hoverLine{
				cells: textCells(l),
				code:  false,
				head:  0,
				rule:  false,
			})
		}
	}
	if inFence { // unterminated fence
		flush()
	}
	return out
}

// hoverSections splits a hover into its sections: a diagnostic section for
// each of diags, the signature (the code the text begins with) and the doc
// (the rest). A rule in the text is only a pause: the sections are already
// apart, so it becomes a blank line. The code is colored when colored is
// set; uncolored is enough to know the sections and to copy them.
func hoverSections(text string, diags []HoverDiag, colored bool) []hoverSection {
	var out []hoverSection
	for _, d := range diags {
		var ls []hoverLine
		msgText := strings.TrimSpace(strings.ReplaceAll(d.Message, "\r", ""))
		for l := range strings.SplitSeq(msgText, "\n") {
			ls = append(ls, hoverLine{
				cells: plainCells(strings.ReplaceAll(l, "\t", "    "), ""),
				code:  false,
				head:  0,
				rule:  false,
			})
		}
		if d.Label != "" {
			st := style.StyleHoverRule
			if d.Href != "" {
				st = style.StyleMdLink
			}
			last := &ls[len(ls)-1]
			last.cells = append(last.cells, plainCells("  ", "")...)
			for _, c := range plainCells(d.Label, d.Href) {
				c.St = st
				last.cells = append(last.cells, c)
			}
		}
		out = append(out, hoverSection{kind: HoverDiagnostic, sev: d.Severity, sevStyle: "", lines: ls, copy: msgText})
	}
	lines := parseHover(text, colored)
	for i := range lines {
		if lines[i].rule {
			lines[i] = hoverLine{
				cells: nil,
				code:  false,
				head:  0,
				rule:  false,
			}
		}
	}
	lines = trimBlankLines(lines)
	if len(lines) > 0 && lines[0].code {
		j := 0
		for j < len(lines) && (lines[j].code || isBlank(lines[j])) {
			j++
		}
		sig := trimBlankLines(lines[:j])
		out = append(out, hoverSection{
			kind:     HoverSignature,
			lines:    sig,
			copy:     linesText(sig),
			sev:      0,
			sevStyle: "",
		})
		lines = trimBlankLines(lines[j:])
	}
	if len(lines) > 0 {
		var doc []hoverLine
		for _, l := range lines { // a rule between two blanks leaves two
			if isBlank(l) && len(doc) > 0 && isBlank(doc[len(doc)-1]) {
				continue
			}
			doc = append(doc, l)
		}
		out = append(out, hoverSection{
			kind:     HoverDoc,
			lines:    doc,
			copy:     linesText(doc),
			sev:      0,
			sevStyle: "",
		})
	}
	return out
}

// HoverKinds is what sections a hover has, in order (cheap: no highlighting).
func HoverKinds(text string, diags []HoverDiag) []HoverKind {
	secs := hoverSections(text, diags, false)
	out := make([]HoverKind, len(secs))
	for i, s := range secs {
		out[i] = s.kind
	}
	return out
}

// HoverSectionText is what copying section i of a hover gives: the
// diagnostic's message, the signature's code, or the doc as plain text.
func HoverSectionText(text string, diags []HoverDiag, i int) string {
	secs := hoverSections(text, diags, false)
	if i < 0 || i >= len(secs) {
		return ""
	}
	return secs[i].copy
}

func plainCells(s, link string) []HoverCell {
	var cs []HoverCell
	for _, r := range s {
		cs = append(cs, HoverCell{R: cells.VisibleRune(r), Link: link, St: ""})
	}
	return cs
}

func trimBlankLines(ls []hoverLine) []hoverLine {
	for len(ls) > 0 && isBlank(ls[0]) {
		ls = ls[1:]
	}
	for len(ls) > 0 && isBlank(ls[len(ls)-1]) {
		ls = ls[:len(ls)-1]
	}
	return ls
}

func linesText(ls []hoverLine) string {
	out := make([]string, len(ls))
	for i, l := range ls {
		var sb strings.Builder
		for _, c := range l.cells {
			sb.WriteRune(c.R)
		}
		out[i] = sb.String()
	}
	return strings.Join(out, "\n")
}

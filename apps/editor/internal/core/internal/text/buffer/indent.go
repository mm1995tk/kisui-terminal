package buffer

import (
	"slices"
	"strings"
)

// The indent of a text: the unit the settings name (SetIndentUnit), or else the
// one the text has when it is read from its file (readIndent), or else TabWidth
// spaces. Whatever indents (Tab, a new line, the formatting of a language
// server) uses it, so a file keeps the indent it has.

// IndentUnit is the string inserted for one level of indentation.
func (b *Buffer) IndentUnit() string {
	if b.indentUnit != "" {
		return b.indentUnit
	}
	if b.UseTabs {
		return "\t"
	}
	if b.indentWidth > 0 {
		return strings.Repeat(" ", b.indentWidth)
	}
	return strings.Repeat(" ", TabWidth)
}

// SetIndentUnit overrides the indentation inserted by Tab.
func (b *Buffer) SetIndentUnit(unit string) {
	b.indentUnit = unit
	b.UseTabs = unit == "\t"
}

// IndentLike gives b the indent of o: b is another revision of its file.
func (b *Buffer) IndentLike(o *Buffer) {
	b.indentUnit, b.UseTabs, b.indentWidth = o.indentUnit, o.UseTabs, o.indentWidth
}

// readIndent reads the indent from the text of the file at b.Path.
func (b *Buffer) readIndent() {
	tabs, width := indentOf(b.Lines)
	b.UseTabs = tabs || prefersTabs(b.Path)
	b.indentWidth = width
}

// maxIndentWidth is the widest indent that is taken for one level. A deeper step is the
// alignment of a continued line.
const maxIndentWidth = 8

// indentOf is how lines are indented: with tabs, when at least as many lines start with a
// tab as with spaces, and how many spaces one level is, 0 when no line tells. That is the
// commonest step from a line to a deeper one below it, and the smaller of two that are as
// common. One space is no level: the lines of a block comment (" * ") are one deeper.
func indentOf(lines [][]rune) (tabs bool, width int) {
	var steps [maxIndentWidth + 1]int // by width
	tabbed, spaced, above := 0, 0, 0
	for _, l := range lines {
		n := slices.IndexFunc(l, func(r rune) bool { return r != ' ' })
		switch {
		case n < 0:
			continue // blank
		case l[n] == '\t':
			if n == 0 {
				tabbed++
			}
			continue
		case n > 1:
			spaced++
		}
		if step := n - above; step > 1 && step <= maxIndentWidth {
			steps[step]++
		}
		above = n
	}
	for w, n := range steps {
		if n > steps[width] {
			width = w
		}
	}
	return tabbed > 0 && tabbed >= spaced, width
}

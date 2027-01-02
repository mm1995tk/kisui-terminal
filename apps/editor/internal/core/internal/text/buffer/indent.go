package buffer

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// The indent of a text: the unit the user's settings name (SetIndent), or
// else a tab when the file is written with tabs (readTabs), or else as many spaces
// as a tab is wide (TabWidth). So one width is both how deep a level is and how
// a tab looks. How many spaces the file itself uses does not count: that is for the
// settings to say. Whatever indents (Tab, a new line, the formatting of a language
// server) uses it.

// IndentUnit is the string inserted for one level of indentation.
func (b *Buffer) IndentUnit() string {
	switch {
	case b.indentUnit != "":
		return b.indentUnit
	case b.UseTabs:
		return "\t"
	}
	return strings.Repeat(" ", b.TabWidth())
}

// IndentWidth is the screen width of one level of indentation.
func (b *Buffer) IndentWidth() int {
	if unit := b.IndentUnit(); unit != "\t" {
		return len(unit)
	}
	return b.TabWidth()
}

// TabWidth is how many columns a tab takes at most.
func (b *Buffer) TabWidth() int { return cmp.Or(b.tabWidth, UsualTabWidth) }

// SetIndent sets what the settings say: the unit, "" when they say none, and the width, 0
// when they say none.
func (b *Buffer) SetIndent(unit string, width int) {
	b.indentUnit, b.tabWidth = unit, width
	b.syncWant()
}

// IndentLike gives b the indent of o: b is another revision of its file.
func (b *Buffer) IndentLike(o *Buffer) {
	b.UseTabs = o.UseTabs
	b.SetIndent(o.indentUnit, o.tabWidth)
}

// readTabs reads from the text of the file at b.Path whether it is written with tabs: at
// least as many lines start with a tab as with spaces. One space does not count, as the
// lines of a block comment (" * ") start with it, and neither does a line of nothing but
// whitespace.
func (b *Buffer) readTabs() {
	tabs, spaces := 0, 0
	for _, l := range b.Lines {
		switch {
		case !slices.ContainsFunc(l, func(r rune) bool { return !unicode.IsSpace(r) }):
		case len(l) > 0 && l[0] == '\t':
			tabs++
		case len(l) > 1 && l[0] == ' ' && l[1] == ' ':
			spaces++
		}
	}
	b.UseTabs = prefersTabs(b.Path) || tabs > 0 && tabs >= spaces
}

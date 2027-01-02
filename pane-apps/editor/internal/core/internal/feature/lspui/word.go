package lspui

import (
	"unicode"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// WordStart is where the word that the cursor of b is in, or right after,
// begins: the cursor itself when there is none.
func WordStart(b *buffer.Buffer) buffer.Pos {
	p := b.Cur
	line := b.Lines[p.Row]
	for p.Col > 0 && isIdent(line[p.Col-1]) {
		p.Col--
	}
	return p
}

// WordAt is the word that the cursor of b is in or next to, or "".
func WordAt(b *buffer.Buffer) string {
	s := WordStart(b)
	e := s
	for line := b.Lines[s.Row]; e.Col < len(line) && isIdent(line[e.Col]); e.Col++ {
	}
	return b.TextRange(s, e)
}

// WordBegun reports whether r, just typed in b, makes a word long enough to
// ask for completions: it is asked once, at the second character.
func WordBegun(b *buffer.Buffer, r rune) bool {
	return isIdent(r) && b.Cur.Col-WordStart(b).Col == 2
}

func isIdent(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// covers reports whether p is in r; the end counts, so that the character
// right after a range of width 0 (and the last one of a word) has it.
func covers(r lspdata.Range, p lspdata.Position) bool {
	after := func(a, b lspdata.Position) bool {
		return a.Line > b.Line || a.Line == b.Line && a.Character >= b.Character
	}
	return after(p, r.Start) && after(r.End, p)
}

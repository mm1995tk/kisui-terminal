package buffer

import (
	"strings"
	"unicode"
)

// SelectTextObject selects the Helix text object named by kind around the
// cursor: "w" word, "W" WORD, "p" paragraph, a bracket (either side of the
// pair) or a quote. With around it includes the surrounding whitespace,
// blank lines or delimiters (Helix "ma"); otherwise only the inside ("mi").
// It reports false, leaving the selection unchanged, when there is no such
// object at the cursor. The selection replaces the current one.
func (b *Buffer) SelectTextObject(kind rune, around bool) bool {
	var s, e Pos
	var ok bool
	switch kind {
	case 'w', 'W':
		s, e, ok = b.wordObject(kind == 'W', around)
	case 'p':
		s, e, ok = b.paragraphObject(around)
	case '\'', '"', '`':
		s, e, ok = b.quoteObject(kind, around)
	default:
		s, e, ok = b.bracketObject(kind, around)
	}
	if !ok {
		return false
	}
	b.lineSel = nil
	pos := Pos{Row: s.Row, Col: s.Col}
	b.Anchor = &pos
	b.Cur = e
	b.lastEdit = editOther
	b.syncWant()
	return true
}

// objectClass groups characters the way Helix's word objects do: 0 is
// whitespace, and for a short word letters/digits/_ and punctuation are
// different classes. For a long WORD everything but whitespace is one class.
func objectClass(r rune, long bool) int {
	switch {
	case unicode.IsSpace(r):
		return 0
	case long || isWord(r):
		return 1
	}
	return 2
}

func (b *Buffer) wordObject(long, around bool) (Pos, Pos, bool) {
	l := b.Lines[b.Cur.Row]
	c := b.Cur.Col
	if c >= len(l) {
		return Pos{Row: 0, Col: 0}, Pos{Row: 0, Col: 0}, false
	}
	cls := objectClass(l[c], long)
	run := func(from int, class int) (int, int) {
		s, e := from, from
		for s > 0 && objectClass(l[s-1], long) == class {
			s--
		}
		for e < len(l) && objectClass(l[e], long) == class {
			e++
		}
		return s, e
	}
	s, e := run(c, cls)
	if around {
		if cls == 0 {
			// whitespace plus the word that follows it
			if e < len(l) {
				_, e = run(e, objectClass(l[e], long))
			}
		} else if e < len(l) && objectClass(l[e], long) == 0 {
			_, e = run(e, 0)
		} else if s > 0 && objectClass(l[s-1], long) == 0 {
			s, _ = run(s-1, 0) // no trailing space: take the leading space
		}
	}
	return Pos{Row: b.Cur.Row, Col: startCol(l, s)}, Pos{Row: b.Cur.Row, Col: endCol(l, e)}, true
}

func (b *Buffer) blankRow(row int) bool {
	return strings.TrimSpace(string(b.Lines[row])) == ""
}

func (b *Buffer) paragraphObject(around bool) (Pos, Pos, bool) {
	row := b.Cur.Row
	blank := b.blankRow(row)
	s, e := row, row
	for s > 0 && b.blankRow(s-1) == blank {
		s--
	}
	for e+1 < len(b.Lines) && b.blankRow(e+1) == blank {
		e++
	}
	if around {
		if blank {
			// blank lines plus the paragraph that follows them
			if e+1 < len(b.Lines) {
				e++
				for e+1 < len(b.Lines) && !b.blankRow(e+1) {
					e++
				}
			}
		} else if e+1 < len(b.Lines) {
			e++ // the next row is blank
			for e+1 < len(b.Lines) && b.blankRow(e+1) {
				e++
			}
		} else {
			for s > 0 && b.blankRow(s-1) {
				s--
			}
		}
	}
	return Pos{Row: s, Col: 0}, b.lineEndPos(e), true
}

func (b *Buffer) quoteObject(q rune, around bool) (Pos, Pos, bool) {
	l := b.Lines[b.Cur.Row]
	open := -1
	for i := 0; i < len(l); i++ {
		switch {
		case l[i] == '\\':
			i++
		case l[i] == q && open < 0:
			open = i
		case l[i] == q:
			if b.Cur.Col >= open && b.Cur.Col <= i {
				s, e := open+1, i
				if around {
					s, e = open, i+1
				}
				return Pos{Row: b.Cur.Row, Col: s}, Pos{Row: b.Cur.Row, Col: e}, true
			}
			open = -1
		}
	}
	return Pos{Row: 0, Col: 0}, Pos{Row: 0, Col: 0}, false
}

func bracketPair(k rune) (open, close rune, ok bool) {
	switch k {
	case '(', ')':
		return '(', ')', true
	case '[', ']':
		return '[', ']', true
	case '{', '}':
		return '{', '}', true
	case '<', '>':
		return '<', '>', true
	}
	return 0, 0, false
}

// prevPos returns the position of the character before p, crossing lines.
func (b *Buffer) prevPos(p Pos) (Pos, bool) {
	p.Col--
	for p.Col < 0 {
		p.Row--
		if p.Row < 0 {
			return p, false
		}
		p.Col = len(b.Lines[p.Row]) - 1
	}
	return p, true
}

// nextPos returns the position of the character after p, crossing lines.
func (b *Buffer) nextPos(p Pos) (Pos, bool) {
	p.Col++
	for p.Col >= len(b.Lines[p.Row]) {
		p.Row++
		p.Col = 0
		if p.Row >= len(b.Lines) {
			return p, false
		}
	}
	return p, true
}

func (b *Buffer) runeAt(p Pos) rune { return b.Lines[p.Row][p.Col] }

// findOpenBracket returns the opening bracket at the cursor, or the nearest
// unmatched one before it.
func (b *Buffer) findOpenBracket(open, close rune) (Pos, bool) {
	p := b.Cur
	if p.Col < len(b.Lines[p.Row]) && b.runeAt(p) == open {
		return p, true
	}
	depth := 0
	for q, ok := b.prevPos(p); ok; q, ok = b.prevPos(q) {
		switch b.runeAt(q) {
		case close:
			depth++
		case open:
			if depth == 0 {
				return q, true
			}
			depth--
		}
	}
	return Pos{Row: 0, Col: 0}, false
}

// findCloseBracket returns the bracket closing the one at from.
func (b *Buffer) findCloseBracket(from Pos, open, close rune) (Pos, bool) {
	depth := 0
	for q, ok := b.nextPos(from); ok; q, ok = b.nextPos(q) {
		switch b.runeAt(q) {
		case open:
			depth++
		case close:
			if depth == 0 {
				return q, true
			}
			depth--
		}
	}
	return Pos{Row: 0, Col: 0}, false
}

func (b *Buffer) bracketObject(k rune, around bool) (Pos, Pos, bool) {
	open, close, ok := bracketPair(k)
	if !ok {
		return Pos{Row: 0, Col: 0}, Pos{Row: 0, Col: 0}, false
	}
	s, ok := b.findOpenBracket(open, close)
	if !ok {
		return Pos{Row: 0, Col: 0}, Pos{Row: 0, Col: 0}, false
	}
	e, ok := b.findCloseBracket(s, open, close)
	if !ok || e.Less(b.Cur) { // the pair must contain the cursor
		return Pos{Row: 0, Col: 0}, Pos{Row: 0, Col: 0}, false
	}
	if around {
		return s, Pos{Row: e.Row, Col: e.Col + 1}, true
	}
	in := Pos{Row: s.Row, Col: s.Col + 1}
	if in == e {
		return Pos{Row: 0, Col: 0}, Pos{Row: 0, Col: 0}, false
	}
	return in, e, true
}

// Package snippet is the snippets a language server completes with: the text
// one expands to, and moving between its tab stops while it is filled in.
package snippet

import (
	"sort"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// State is the snippet being filled in, if there is one.
type State struct{ open *session }

// session is a snippet being filled in: Tab and Shift+Tab move
// between its tab stops. A stop's start and end marks follow the edits made
// while it is selected.
type session struct {
	buf    *buffer.Buffer
	groups [][]span // stops that share a number, in visiting order
	cur    int
}

type span struct{ start, end *buffer.Mark }

// Open reports whether a snippet is being filled in, as far as is known: Key
// finds out whether the cursor has left it.
func (s *State) Open() bool { return s.open != nil }

// Start replaces the text of b from start to the cursor with the snippet text
// and begins to fill it in when it has tab stops to visit.
func (s *State) Start(b *buffer.Buffer, start buffer.Pos, text string) {
	s.End()
	body, stops := parse(text)
	b.SelectRange(start, b.Cur)
	b.InsertBlock(body)
	runes := []rune(body)
	at := func(off int) buffer.Pos {
		p := start
		for _, r := range runes[:off] {
			if r == '\n' {
				p = buffer.Pos{Row: p.Row + 1, Col: 0}
			} else {
				p.Col++
			}
		}
		return p
	}
	byN := map[int][]stop{}
	var nums []int
	for _, st := range stops {
		if _, ok := byN[st.n]; !ok && st.n > 0 {
			nums = append(nums, st.n)
		}
		byN[st.n] = append(byN[st.n], st)
	}
	sort.Ints(nums)
	end := []stop{{n: 0, start: len(runes), end: len(runes)}}
	if z, ok := byN[0]; ok {
		end = z
	}
	if len(nums) == 0 {
		b.SelectRanges([][2]buffer.Pos{{at(end[0].start), at(end[0].end)}})
		return
	}
	byN[0] = end
	var groups [][]span
	for _, n := range append(nums, 0) {
		var spans []span
		for _, st := range byN[n] {
			from := buffer.Mark{Pos: at(st.start), Right: false}
			to := buffer.Mark{Pos: at(st.end), Right: true}
			sp := span{start: &from, end: &to}
			b.AddMark(sp.start)
			b.AddMark(sp.end)
			spans = append(spans, sp)
		}
		groups = append(groups, spans)
	}
	o := session{buf: b, groups: groups, cur: 0}
	s.open = &o
	s.selectStop(0)
}

// selectStop selects every placeholder of stop i; the last stop ends the
// session.
func (s *State) selectStop(i int) {
	o := s.open
	o.cur = i
	// Text typed at a boundary belongs to the selected stop. Which side a
	// mark of another stop falls on is decided by where it sits in the
	// document, not by the order the stops are visited in.
	cur := o.groups[i]
	for g, spans := range o.groups {
		for _, sp := range spans {
			if g == i {
				sp.start.Right, sp.end.Right = false, true
				continue
			}
			baseStart, baseEnd := nearest(cur, sp.start.Pos), nearest(cur, sp.end.Pos)
			if sp.start.Pos == baseStart && sp.end.Pos == baseStart {
				// an empty stop at the insertion point: keep the visiting order
				sp.start.Right, sp.end.Right = g > i, g > i
				continue
			}
			sp.start.Right = !sp.start.Pos.Less(baseStart)
			sp.end.Right = baseEnd.Less(sp.end.Pos)
		}
	}
	var pairs [][2]buffer.Pos
	for _, sp := range o.groups[i] {
		pairs = append(pairs, [2]buffer.Pos{sp.start.Pos, sp.end.Pos})
	}
	o.buf.SelectRanges(pairs)
	if i == len(o.groups)-1 {
		s.End()
	}
}

// End ends the filling in; the text stays as it is.
func (s *State) End() {
	if s.open != nil {
		s.open.buf.ClearMarks()
		s.open = nil
	}
}

// active reports whether the session still owns the cursor; it ends
// the session when the cursor left the selected stop. b is the file text is
// being typed into (nil: none).
func (s *State) active(b *buffer.Buffer) bool {
	o := s.open
	if o == nil {
		return false
	}
	if b != o.buf || !b.HasMarks() {
		s.End()
		return false
	}
	sp := o.groups[o.cur][0]
	if c := b.Cur; c.Less(sp.start.Pos) || sp.end.Pos.Less(c) {
		s.End()
		return false
	}
	return true
}

// Key moves between tab stops at a key pressed while text is typed into b
// (nil: into none), and reports whether it did. Any other key is not the
// snippet's.
func (s *State) Key(key string, b *buffer.Buffer) (moved bool) {
	if !s.active(b) {
		return false
	}
	switch key {
	case "tab":
		s.selectStop(s.open.cur + 1)
		return true
	case "shift+tab":
		s.selectStop(max(0, s.open.cur-1))
		return true
	case "esc":
		s.End()
	}
	return false
}

// nearest returns the start of the span in spans that is closest in front of
// p (or at it), or the first span's start when none is.
func nearest(spans []span, p buffer.Pos) buffer.Pos {
	base := spans[0].start.Pos
	for _, c := range spans {
		if !p.Less(c.start.Pos) {
			base = c.start.Pos
		}
	}
	return base
}

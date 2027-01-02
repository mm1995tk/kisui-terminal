package match

import (
	"sort"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Hit is a match in a text: the runes [Start, End) of the line Row.
type Hit struct{ Row, Start, End int }

// From and To are the ends of h.
func (h Hit) From() buffer.Pos { return buffer.Pos{Row: h.Row, Col: h.Start} }
func (h Hit) To() buffer.Pos   { return buffer.Pos{Row: h.Row, Col: h.End} }

// Search is a condition looked for in texts. It keeps what it found in the last
// text, until that changes.
type Search struct {
	Cond Cond
	Err  error // the regular expression is not one

	find finder
	doc  *buffer.Doc // the text that hits are of
	ver  int         // and its version
	hits []Hit
}

// New is a search for c.
func New(c Cond) *Search {
	find, err := newFinder(c)
	s := Search{Cond: c, Err: err, find: find, doc: nil, ver: 0, hits: nil}
	return &s
}

// Hits is every match in the text of b, from its start to its end.
func (s *Search) Hits(b *buffer.Buffer) []Hit {
	if s.Err != nil || s.Cond.Text == "" {
		return nil
	}
	if s.doc != b.Doc || s.ver != b.Version {
		s.doc, s.ver, s.hits = b.Doc, b.Version, nil
		for row, line := range b.Lines {
			s.find.in(line, func(start, end int) { s.hits = append(s.hits, Hit{Row: row, Start: start, End: end}) })
		}
	}
	return s.hits
}

// On is the matches on the lines [from, to) of the text of b.
func (s *Search) On(b *buffer.Buffer, from, to int) []Hit {
	hits := s.Hits(b)
	return hits[firstOn(hits, from):firstOn(hits, to)]
}

// firstOn is the first of hits that is on row or below it.
func firstOn(hits []Hit, row int) int {
	return sort.Search(len(hits), func(i int) bool { return hits[i].Row >= row })
}

// Next is the place among Hits of the match that begins at from or after it, or with
// backward of the last one that begins before it. Past the end of the text it goes on
// from the start. It is -1 when nothing matches.
func (s *Search) Next(b *buffer.Buffer, from buffer.Pos, backward bool) int {
	hits := s.Hits(b)
	n := len(hits)
	if n == 0 {
		return -1
	}
	i := sort.Search(n, func(i int) bool { return !hits[i].From().Less(from) })
	if backward {
		i += n - 1
	}
	return i % n
}

// Selected is the place among Hits of the match that b has selected, or has extended
// its selection to; -1 when there is none.
func (s *Search) Selected(b *buffer.Buffer) int {
	if b.Anchor == nil {
		return -1
	}
	hits := s.Hits(b)
	i := sort.Search(len(hits), func(i int) bool { return !hits[i].To().Less(b.Cur) })
	if i < len(hits) && hits[i].To() == b.Cur && !hits[i].From().Less(*b.Anchor) {
		return i
	}
	return -1
}

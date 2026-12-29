package editkeys

import (
	"regexp"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/match"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// lit is the text whose matches are shown, as it was then: an edit puts them out.
type lit struct {
	doc *buffer.Doc
	ver int
}

// SearchFor sets what n and N look for, and the direction n goes in.
func (s *State) SearchFor(what *match.Search, backward bool) {
	s.Search, s.searchBackward = what, backward
}

// Lit is what n and N look for while its matches in b are shown, nil while they are
// not: from a search on, until Esc or an edit.
func (s *State) Lit(b *buffer.Buffer) *match.Search {
	if s.Search == nil || s.lit.doc != b.Doc || s.lit.ver != b.Version {
		return nil
	}
	return s.Search
}

// Found shows the matches in b of what n and N look for, and says which one the
// text is at.
func (s *State) Found(b *buffer.Buffer) []Outcome {
	s.lit = lit{doc: b.Doc, ver: b.Version}
	if at := s.Search.Selected(b); at >= 0 {
		return said(msg.T3(dict.Dict.EditingFound, s.Search.Cond.Text, at+1, len(s.Search.Hits(b))))
	}
	return said(msg.T1(dict.Dict.EditingSearch, s.Search.Cond.Text))
}

// Next goes to the next match in b of the last search, or with opposite to the
// one in the other direction.
func (s *State) Next(b *buffer.Buffer, opposite bool) []Outcome {
	if s.Search == nil || s.Search.Cond.Text == "" {
		return nil
	}
	backward := opposite != s.searchBackward
	from := b.Cur
	if start, _, ok := b.Selection(); ok && backward {
		from = start
	}
	at := s.Search.Next(b, from, backward)
	if at < 0 {
		return []Outcome{Notice{Msg: msg.T(dict.Dict.NotFound).Add(s.Search.Cond.Text), Bad: true}}
	}
	s.Reach(b, s.Search.Hits(b)[at])
	return append(s.Found(b), Follow{Cursor: true})
}

// Reach selects h in b, or in select mode extends the selection to it.
func (s *State) Reach(b *buffer.Buffer, h match.Hit) {
	if s.Mode == Select && b.Anchor != nil {
		b.Cur = h.To()
	} else {
		b.SelectRange(h.From(), h.To())
	}
}

// SelectMatches turns the selections of b into one cursor per match of the
// regular expression pattern (Helix "s").
func (s *State) SelectMatches(b *buffer.Buffer, pattern string) []Outcome {
	if pattern == "" {
		return nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return failed(err)
	}
	if err := b.SelectMatches(re); err != nil {
		return failed(err)
	}
	s.Mode = Normal
	return []Outcome{Follow{Cursor: true}, Notice{Msg: msg.T1(dict.Dict.EditingCursors, len(b.Extra())+1), Bad: false}}
}

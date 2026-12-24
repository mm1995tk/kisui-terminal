package helix

import (
	"regexp"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
)

// SearchFor sets what n and N look for, and the direction n goes in.
func (s *State) SearchFor(text string, backward bool) {
	s.LastSearch, s.searchBackward = text, backward
}

// Next goes to the next match in b of the last search, or with opposite to the
// one in the other direction.
func (s *State) Next(b *buffer.Buffer, opposite bool) []Outcome {
	if s.LastSearch == "" {
		return nil
	}
	backward := opposite != s.searchBackward
	from := b.Cur
	if start, _, ok := b.Selection(); ok && backward {
		from = start
	}
	p, ok := b.Find(s.LastSearch, from, backward)
	if !ok {
		return []Outcome{Notice{Msg: msg.T("app.notfound").Add(s.LastSearch), Bad: true}}
	}
	end := buffer.Pos{Row: p.Row, Col: p.Col + len([]rune(s.LastSearch))}
	if s.Mode == Select && b.Anchor != nil {
		b.Cur = end
	} else {
		b.SelectRange(p, end)
	}
	return []Outcome{Follow{Cursor: true}}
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
	return []Outcome{Follow{Cursor: true}, Notice{Msg: msg.T("helix.cursors", len(b.Extra())+1), Bad: false}}
}

package palette

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
)

// MaxItems is the most rows the palette shows at once.
const MaxItems = 12

// head is the palette's heading and the mark after it: a question asks with
// ":", the rest search or pick with ">".
func (s *State) head() (title msg.Msg, prefix string) {
	switch {
	case !s.Prompt.IsZero():
		return s.Prompt, ":"
	case s.picking:
		return s.title, ">"
	}
	return msg.Msg{Key: "", Args: nil}, ">"
}

// Label is what precedes the input: the heading and the mark after it.
func (s *State) Label() string {
	title, prefix := s.head()
	switch name := cells.Visible(s.text(title)); {
	case prefix == ":":
		return " " + name + ": "
	case name != "":
		return " " + name + " > "
	}
	return " > "
}

// InView is the rows shown: MaxItems at most, from top on, so that the selected
// one is among them. total is how many match what is typed.
func (s *State) InView() (top int, items []Item, total int) {
	top = max(0, s.Sel-MaxItems+1)
	return top, s.items[min(top, len(s.items)):min(top+MaxItems, len(s.items))], len(s.items)
}

// Matched is the positions (runes, small to large) of what matched in label, the
// words of it.Label.
func (it Item) Matched(label string) []int { return runeIndexes(label, it.matched) }

// runeIndexes turns byte offsets into s (small to large, each at the start of
// a rune) into the positions of those runes.
func runeIndexes(s string, byteOffsets []int) []int {
	var out []int
	n, j := 0, 0
	for b := range s {
		if j >= len(byteOffsets) {
			break
		}
		if b == byteOffsets[j] {
			out = append(out, n)
			j++
		}
		n++
	}
	return out
}

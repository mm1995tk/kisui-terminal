package editkeys

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// picked is the selection the person made on purpose: in select mode, with a
// command that selects, or with the pointer. In Helix a motion such as "w" selects
// what it goes over too, which is not one.
type picked struct{ from, to buffer.Pos }

// Pick takes the selection of b as one the person made.
func (s *State) Pick(b *buffer.Buffer) {
	from, to, _ := b.Selection()
	s.picked = picked{from: from, to: to}
}

// Picked is the selection of b, when it is one the person made.
func (s *State) Picked(b *buffer.Buffer) (from, to buffer.Pos, ok bool) {
	from, to, ok = b.Selection()
	return from, to, ok && (s.mode != Normal || s.picked == picked{from: from, to: to})
}

// picks reports whether the command called name selects, and does nothing else.
func picks(name string) bool { return name == "select_all" || strings.HasPrefix(name, "extend_") }

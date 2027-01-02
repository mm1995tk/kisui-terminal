// Package jumplist is the positions the person jumped from, and going back and
// forward among them (Ctrl+O and Ctrl+I).
package jumplist

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Max caps the list.
const Max = 100

// Loc is a file and a cursor position in it.
type Loc struct {
	Path     string
	Row, Col int
}

// List is the positions jumped from, and where in them the user is (at the end
// = at the newest).
type List struct {
	locs []Loc
	at   int
}

// Outcome is something that follows from moving in the list and that the rest
// of the editor acts on. The list opens no file and writes no status line. Nil
// means nothing is.
//
//sumtype:decl
type Outcome interface{ isOutcome() }

// Show is the position to go to. Once the cursor is there, give it to
// List.Shown; when the file cannot be shown any more, to List.Gone, which says
// what follows.
type Show struct {
	To     Loc
	i, dir int
}

// Notice is a line for the person.
type Notice struct{ Msg msg.Msg }

func (Show) isOutcome()   {}
func (Notice) isOutcome() {}

// Push records l, the position before a far jump. Going somewhere
// new drops the "forward" part of the list; a position equal to the last one
// is not added twice.
func (jl *List) Push(l Loc) {
	jl.locs = jl.locs[:min(jl.at, len(jl.locs))]
	if n := len(jl.locs); n == 0 || jl.locs[n-1] != l {
		jl.locs = append(jl.locs, l)
	}
	if len(jl.locs) > Max {
		jl.locs = jl.locs[len(jl.locs)-Max:]
	}
	jl.at = len(jl.locs)
}

// Len is the number of positions in the list.
func (jl *List) Len() int { return len(jl.locs) }

// Move goes back (dir -1) or forward (dir +1) from here, where the cursor is
// now; nil when it is at no position of a file.
func (jl *List) Move(dir int, here *Loc) []Outcome {
	i := jl.at
	if dir < 0 && i >= len(jl.locs) {
		i = len(jl.locs)
		if here != nil {
			// Leaving the newest position: remember it so that "forward" returns.
			jl.Push(*here)
			i = len(jl.locs) - 1
		}
	}
	return jl.show(i+dir, dir)
}

func (jl *List) show(i, dir int) []Outcome {
	switch {
	case i >= 0 && i < len(jl.locs):
		return []Outcome{Show{To: jl.locs[i], i: i, dir: dir}}
	case dir < 0:
		return []Outcome{Notice{Msg: msg.T(dict.Dict.JumpNoBack)}}
	default:
		return []Outcome{Notice{Msg: msg.T(dict.Dict.JumpNoForward)}}
	}
}

// Shown records that the position of s is the one shown.
func (jl *List) Shown(s Show) { jl.at = s.i }

// Gone takes the position of s out of the list, as its file is gone, and goes
// on to the next one.
func (jl *List) Gone(s Show) []Outcome {
	jl.locs = append(jl.locs[:s.i], jl.locs[s.i+1:]...)
	if s.dir > 0 {
		return jl.show(s.i, s.dir) // the next one has moved into its place
	}
	return jl.show(s.i-1, s.dir)
}

package gitdiff

import (
	"slices"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/diff"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/prline"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"
)

// Review is the review state of the pull request shown.
type Review struct {
	Num     int              // the pull request this state belongs to
	Threads []*prhost.Thread // from GitHub
	Pending []*prhost.Thread // written here, sent with the review
	Viewed  map[string]bool
	Sync    prhost.Sync
	Seq     int // bumped on every load; older answers are dropped
}

// ThreadsIn returns the threads of file p, sent ones first.
func (rv *Review) ThreadsIn(p string) []*prhost.Thread {
	var out []*prhost.Thread
	for _, ts := range [][]*prhost.Thread{rv.Threads, rv.Pending} {
		for _, t := range ts {
			if t.Path == p {
				out = append(out, t)
			}
		}
	}
	return out
}

// MarkedAt returns the threads of file p whose mark is shown at one of
// lines, each a line of one side of the diff.
func (rv *Review) MarkedAt(p string, lines ...prline.Range) []*prhost.Thread {
	var out []*prhost.Thread
	for _, t := range rv.ThreadsIn(p) {
		if slices.ContainsFunc(lines, t.MarkAt) {
			out = append(out, t)
		}
	}
	return out
}

// FileThreads returns the comments on file p as a whole.
func (rv *Review) FileThreads(p string) []*prhost.Thread {
	var out []*prhost.Thread
	for _, t := range rv.ThreadsIn(p) {
		if t.File {
			out = append(out, t)
		}
	}
	return out
}

func (rv *Review) ViewedCount(files []*diff.File) int {
	n := 0
	for _, f := range files {
		if rv.Viewed[f.Path()] {
			n++
		}
	}
	return n
}

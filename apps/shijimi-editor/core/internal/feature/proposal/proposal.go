// Package proposal is the changes an agent asks to make, which wait for the
// user's decision: what each would change, drawn as a diff, and the queue they
// wait in. It does not answer the agent: core does, to the one each proposal
// is from.
package proposal

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/diff"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// diffContext is how many unchanged lines surround each change.
const diffContext = 3

// Line is a line of a proposal's diff.
type Line struct {
	Kind byte // ' ', '+', '-' or '@'
	Text msg.Msg
}

// Proposal is a change the agent asked to apply. From is who asked and waits
// for the decision; only the caller knows what to do with it.
type Proposal[From comparable] struct {
	Name             string
	OldPath, NewPath string
	NewText          string
	Lines            []Line
	From             From
}

// New is the proposal of newText for newPath, whose old contents are oldText,
// asked by from.
func New[From comparable](name, oldPath, newPath, oldText, newText string, from From) *Proposal[From] {
	p := Proposal[From]{
		Name: name, OldPath: oldPath, NewPath: newPath, NewText: newText,
		Lines: UnifiedDiff(oldText, newText), From: from,
	}
	return &p
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// UnifiedDiff renders the change from oldText to newText as hunks.
func UnifiedDiff(oldText, newText string) []Line {
	old, cur := splitLines(oldText), splitLines(newText)
	blocks := diff.Lines(old, cur)
	var out []Line
	for i := 0; i < len(blocks); {
		// group blocks whose context windows touch
		j := i
		for j+1 < len(blocks) && blocks[j+1].OldStart-blocks[j].OldEnd <= 2*diffContext {
			j++
		}
		first, last := blocks[i], blocks[j]
		oStart := max(0, first.OldStart-diffContext)
		oEnd := min(len(old), last.OldEnd+diffContext)
		nStart := first.NewStart - (first.OldStart - oStart)
		nEnd := last.NewEnd + (oEnd - last.OldEnd)
		out = append(out, Line{Kind: '@', Text: msg.S(fmt.Sprintf("@@ -%d,%d +%d,%d @@", oStart+1, oEnd-oStart, nStart+1, nEnd-nStart))})
		o := oStart
		for _, b := range blocks[i : j+1] {
			for ; o < b.OldStart; o++ {
				out = append(out, Line{Kind: ' ', Text: msg.S(old[o])})
			}
			for ; o < b.OldEnd; o++ {
				out = append(out, Line{Kind: '-', Text: msg.S(old[o])})
			}
			for n := b.NewStart; n < b.NewEnd; n++ {
				out = append(out, Line{Kind: '+', Text: msg.S(cur[n])})
			}
		}
		for ; o < oEnd; o++ {
			out = append(out, Line{Kind: ' ', Text: msg.S(old[o])})
		}
		i = j + 1
	}
	if len(out) == 0 {
		out = append(out, Line{Kind: ' ', Text: msg.T("idep.nochange")})
	}
	return out
}

// Queue is the changes waiting for the user's decision, oldest first. The
// first is the one the user is asked about.
type Queue[From comparable] struct{ list []*Proposal[From] }

// Len is how many proposals are waiting.
func (q *Queue[From]) Len() int { return len(q.list) }

// First is the proposal being asked about, or nil.
func (q *Queue[From]) First() *Proposal[From] {
	if len(q.list) == 0 {
		return nil
	}
	return q.list[0]
}

// Add queues p after the ones already waiting.
func (q *Queue[From]) Add(p *Proposal[From]) { q.list = append(q.list, p) }

// Drop takes p out of the queue.
func (q *Queue[From]) Drop(p *Proposal[From]) {
	q.list = slices.DeleteFunc(q.list, func(x *Proposal[From]) bool { return x == p })
}

// DropFrom takes the proposals of from out of the queue.
func (q *Queue[From]) DropFrom(from From) {
	q.list = slices.DeleteFunc(q.list, func(p *Proposal[From]) bool { return p.From == from })
}

// Named is the proposals called name, in order.
func (q *Queue[From]) Named(name string) []*Proposal[From] {
	var out []*Proposal[From]
	for _, p := range q.list {
		if p.Name == name {
			out = append(out, p)
		}
	}
	return out
}

// All is a copy of the waiting proposals.
func (q *Queue[From]) All() []*Proposal[From] { return slices.Clone(q.list) }

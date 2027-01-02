// Package held is what the window has of the texts and the trees of the panes, so
// that a change sends only what it has not.
package held

import (
	"encoding/json"
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/backend/internal/shapes"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/gui/schema"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// Lines is the lines of a text that the window has. The zero value has none.
type Lines struct {
	told  bool // the window was sent something
	from  int
	rows  []Row
	total int
	wide  int
}

// Row is a line: what it says apart from its number, and the number.
type Row struct {
	body string
	no   int
}

// Take makes lines, the rows from from on of the total rows of the text id, what
// the window holds of the text key; rows is RowOf each of them. It returns the message that does it, nil when
// the window holds just that.
func (h *Lines) Take(key, id string, from, total int, lines []schema.Line, rows []Row) *schema.LinesMsg {
	wide := h.wide
	for _, l := range lines {
		wide = max(wide, l.W)
	}
	if h.told && h.from == from && h.total == total && h.wide == wide && slices.Equal(h.rows, rows) {
		return nil
	}
	parts := []schema.LinePart{}
	for _, r := range runs(rows, h.rows, from-h.from, func(now, was Row) alike {
		return alike{ok: now.body == was.body && (now.no < 0) == (was.no < 0), numbered: now.no >= 0, shift: now.no - was.no}
	}) {
		if r.old < 0 {
			parts = append(parts, schema.LinePart{Lines: lines[r.at : r.at+r.n], Row: 0, N: 0, Shift: 0})
		} else {
			parts = append(parts, schema.LinePart{Lines: nil, Row: h.from + r.old, N: r.n, Shift: r.shift})
		}
	}
	h.told, h.from, h.rows, h.total, h.wide = true, from, rows, total, wide
	m := schema.LinesMsg{T: "lines", Key: key, ID: id, Total: total, Wide: wide, From: from, Parts: parts}
	return &m
}

// Relaid says that the lines are laid out for another width: the widest of those
// before says nothing.
func (h *Lines) Relaid() { h.wide = 0 }

// RowOf is l as Take compares it.
func RowOf(l schema.Line) Row {
	no := l.No
	l.No = 0
	b, err := json.Marshal(l)
	if err != nil {
		panic(err) // a line is plain data
	}
	return Row{body: string(b), no: no}
}

// run is n items in a row: new ones from at on, or when old is not -1, the ones
// that were there from old on, their number shift more.
type run struct{ at, n, old, shift int }

// alike is how two items compare: whether they are the same but for their
// number, and how much more the number of the first is, when they have one.
type alike struct {
	ok       bool
	numbered bool
	shift    int
}

// runs says how to make now of was: each item of now is new, or the same as one of
// was. The numbered items of a run have one shift.
// moved is where an item of now would be in was if nothing but the window over
// them had moved.
func runs[T any](now, was []T, moved int, same func(now, was T) alike) []run {
	var out []run
	delta := moved // of the last run: old - at
	for i := 0; i < len(now); {
		old, n, shift := -1, 0, 0
		try := func(j int) {
			if k, sh := matching(now[i:], was, j, same); k > n {
				old, n, shift = j, k, sh
			}
		}
		// What follows the last run, what was in the same place, and what was
		// near it: an edit moves the lines after it by a few.
		try(i + delta)
		if n == 0 {
			try(i + moved)
		}
		for d := 1; n < 3 && d <= nearby; d++ {
			try(i + delta + d)
			try(i + delta - d)
		}
		if old < 0 {
			if k := len(out) - 1; k >= 0 && out[k].old < 0 {
				out[k].n++
			} else {
				out = append(out, run{at: i, n: 1, old: -1, shift: 0})
			}
			i++
			continue
		}
		out = append(out, run{at: i, n: n, old: old, shift: shift})
		delta = old - i
		i += n
	}
	return out
}

// nearby is how far from its place an item that moved is looked for.
const nearby = 64

// matching is how many items of now are those of was from j on, in one run.
func matching[T any](now, was []T, j int, same func(now, was T) alike) (n, shift int) {
	fixed := false
	for j >= 0 && n < len(now) && j+n < len(was) {
		a := same(now[n], was[j+n])
		if !a.ok || a.numbered && fixed && a.shift != shift {
			break
		}
		if a.numbered && !fixed {
			shift, fixed = a.shift, true
		}
		n++
	}
	return n, shift
}

// ---- trees ----

// Tree is the nodes of a tree that the window has. The zero value has none.
type Tree struct {
	told  bool
	nodes []core.TreeNode
}

// Take is Lines.Take for the nodes of the tree key.
func (t *Tree) Take(key string, nodes []core.TreeNode) *schema.NodesMsg {
	// A folder can move the rest of the tree by any number of rows.
	// Keep the unchanged ends, even when they moved farther than nearby.
	old := t.nodes
	first := 0
	for first < min(len(old), len(nodes)) && sameNode(old[first], nodes[first]) {
		first++
	}
	if t.told && first == len(nodes) && first == len(old) {
		return nil
	}
	end, prev := len(nodes), len(old)
	for end > first && prev > first && sameNode(old[prev-1], nodes[end-1]) {
		end--
		prev--
	}
	parts := []schema.NodePart{}
	if first > 0 {
		parts = append(parts, schema.NodePart{Nodes: nil, Row: 0, N: first})
	}
	mid := nodes[first:end]
	for _, r := range runs(mid, old[first:prev], 0, func(a, b core.TreeNode) alike {
		return alike{ok: sameNode(a, b), numbered: false, shift: 0}
	}) {
		if r.old < 0 {
			items := make([]schema.TreeNode, r.n)
			for i := range items {
				items[i] = shapes.NodeOf(mid[r.at+i])
			}
			parts = append(parts, schema.NodePart{Nodes: items, Row: 0, N: 0})
		} else {
			parts = append(parts, schema.NodePart{Nodes: nil, Row: first + r.old, N: r.n})
		}
	}
	if end < len(nodes) {
		parts = append(parts, schema.NodePart{Nodes: nil, Row: prev, N: len(nodes) - end})
	}
	t.told, t.nodes = true, nodes
	m := schema.NodesMsg{T: "nodes", Key: key, Parts: parts}
	return &m
}

func sameNode(a, b core.TreeNode) bool {
	return a.ID == b.ID && a.Depth == b.Depth && a.Fold == b.Fold && a.Mark == b.Mark && a.Icon == b.Icon && a.Label == b.Label &&
		a.Selected == b.Selected && a.Current == b.Current && slices.Equal(a.Right, b.Right)
}

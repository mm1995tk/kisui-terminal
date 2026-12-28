package backend

import (
	"encoding/json"
	"slices"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

// held is the lines of a text that the window has, so that a change sends only
// those it has not.
type held struct {
	told  bool // the window was sent something
	from  int
	rows  []heldRow
	total int
	wide  int
}

// heldRow is a line: what it says apart from its number, and the number.
type heldRow struct {
	body string
	no   int
}

// take makes lines, the rows from from on of the total rows of the text id, what
// the window holds of the text key; rows is rowOf each of them. It returns the message that does it, nil when
// the window holds just that.
func (h *held) take(key, id string, from, total int, lines []schema.Line, rows []heldRow) *schema.LinesMsg {
	wide := h.wide
	for _, l := range lines {
		wide = max(wide, l.W)
	}
	if h.told && h.from == from && h.total == total && h.wide == wide && slices.Equal(h.rows, rows) {
		return nil
	}
	parts := []schema.LinePart{}
	for _, r := range runs(rows, h.rows, from-h.from, func(now, was heldRow) alike {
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

func rowOf(l schema.Line) heldRow {
	no := l.No
	l.No = 0
	b, err := json.Marshal(l)
	if err != nil {
		panic(err) // a line is plain data
	}
	return heldRow{body: string(b), no: no}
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

// tree is the nodes of a tree that the window has.
type tree struct {
	told  bool
	nodes []core.TreeNode
	rows  []string
}

// take is held.take for the nodes of the tree key.
func (t *tree) take(key string, nodes []core.TreeNode) *schema.NodesMsg {
	if t.told && slices.EqualFunc(t.nodes, nodes, sameNode) {
		return nil
	}
	items := make([]schema.TreeNode, len(nodes))
	rows := make([]string, len(nodes))
	for i, n := range nodes {
		items[i] = nodeOf(n)
		b, err := json.Marshal(items[i])
		if err != nil {
			panic(err) // a node is plain data
		}
		rows[i] = string(b)
	}
	parts := []schema.NodePart{}
	for _, r := range runs(rows, t.rows, 0, func(now, was string) alike { return alike{ok: now == was, numbered: false, shift: 0} }) {
		if r.old < 0 {
			parts = append(parts, schema.NodePart{Nodes: items[r.at : r.at+r.n], Row: 0, N: 0})
		} else {
			parts = append(parts, schema.NodePart{Nodes: nil, Row: r.old, N: r.n})
		}
	}
	t.told, t.nodes, t.rows = true, nodes, rows
	m := schema.NodesMsg{T: "nodes", Key: key, Parts: parts}
	return &m
}

func sameNode(a, b core.TreeNode) bool {
	return a.Depth == b.Depth && a.Fold == b.Fold && a.Mark == b.Mark && a.Icon == b.Icon && a.Label == b.Label &&
		a.Selected == b.Selected && a.Current == b.Current && slices.Equal(a.Right, b.Right)
}

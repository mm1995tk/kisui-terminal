// Package spacemenu is the menu of Space: which keys follow it, what each is called, when it
// can be used and the name of what it does. What an operation with a name does is the
// editor's to know.
package spacemenu

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Node is a row of the menu: a leaf, or a group with the rows of the next level. The guide
// and the keys accepted both come from it, so a row added to it is shown and works, and a
// key that is not in it does nothing there.
type Node struct {
	Key   string
	Also  []string      // other keys that do the same, not shown in the guide
	Label dict.Sentence // the label in the guide
	when  when          // a row in a group also needs the group to be usable
	// Cmd is the name of what a leaf does, a command that [keys.*] of config.toml can bind
	// (Helix's name when Helix has the operation). Ex is in its place the ":" command that
	// does it, without the colon: those can be bound already. A leaf has one of the two.
	Cmd, Ex string
	Title   dict.Sentence // the heading of the guide of a group
	Rows    []Node        // of a group
}

// when is the states a row is usable in. A row with no bit is usable in any state except
// while the Markdown preview fills the editor area (its key could act on a text that cannot
// be seen); inFull lets it work there too, and each other bit narrows the states.
type when uint8

const (
	textTab    when = 1 << iota // only when the current tab is a text
	diffMode                    // only in diff mode
	prShown                     // only while comparing with a pull request
	inFull                      // also while the Markdown preview fills the editor area
	notSingle                   // not in single-file mode
	inField                     // also in a field of another App
	canRestart                  // only when the UI can start the editor again
)

// Now is what the editor is at, for whether a row is usable.
type Now struct {
	Single      bool // single-file mode
	Field       bool // a field of another App
	Text        bool // the current tab is a text
	FullPreview bool // the Markdown preview of the current tab fills the editor area
	Diff        bool // diff mode is on
	PullRequest bool // it compares with a pull request
	Restarts    bool // the UI can start the editor again
}

// allows reports whether now is one of the states w.
func (now Now) allows(w when) bool {
	needs := func(bit when, here bool) bool { return w&bit == 0 || here }
	return needs(textTab, now.Text) && needs(diffMode, now.Diff) && needs(prShown, now.PullRequest) &&
		needs(notSingle, !now.Single) && needs(canRestart, now.Restarts) &&
		(!now.FullPreview || w&inFull != 0) && (!now.Field || w&inField != 0)
}

// Usable reports whether n can be used now: whether the guide shows it and its key runs it.
// A group is usable when one of its rows is.
func (n *Node) Usable(now Now) bool {
	if !now.allows(n.when) {
		return false
	}
	return n.Rows == nil || slices.ContainsFunc(n.Rows, func(r Node) bool { return r.Usable(now) })
}

// Find is the row of rows that key picks, or nil.
func Find(rows []Node, key string) *Node {
	for i := range rows {
		if rows[i].Key == key || slices.Contains(rows[i].Also, key) {
			return &rows[i]
		}
	}
	return nil
}

// Level is the rows that the next key picks from in the group with the key group, and that
// group: "" is the first level, which is in none.
func Level(group string) (rows []Node, in *Node) {
	if group == "" {
		return Tree, nil
	}
	in = Find(Tree, group)
	if in == nil || in.Rows == nil {
		return nil, nil
	}
	return in.Rows, in
}

// Press is the row that key picks in group, or nil when there is none that can be used now.
func Press(group, key string, now Now) *Node {
	rows, in := Level(group)
	if in != nil && !in.Usable(now) {
		return nil
	}
	if n := Find(rows, key); n != nil && n.Usable(now) {
		return n
	}
	return nil
}

// IsCommand reports whether a leaf has the command name.
func IsCommand(name string) bool {
	_, ok := commands[name]
	return ok
}

// CanRun reports whether the leaf with the command name can be used now, as its key could.
func CanRun(name string, now Now) bool {
	chain, ok := commands[name]
	return ok && !slices.ContainsFunc(chain, func(n *Node) bool { return !n.Usable(now) })
}

// commands is the leaves with a name, each after the group it is in.
var commands = func() map[string][]*Node {
	m := map[string][]*Node{}
	add := func(name string, chain ...*Node) {
		if name == "" {
			return
		}
		if m[name] != nil {
			panic("duplicate command name " + name)
		}
		m[name] = chain
	}
	for i := range Tree {
		n := &Tree[i]
		add(n.Cmd, n)
		for j := range n.Rows {
			add(n.Rows[j].Cmd, n, &n.Rows[j])
		}
	}
	return m
}()

// cmd is a leaf that does the command name, and ex one that does the ":" command line.
func cmd(key string, label dict.Sentence, w when, name string, also ...string) Node {
	return Node{Key: key, Also: also, Label: label, when: w, Cmd: name, Ex: "", Title: nil, Rows: nil}
}

func ex(key string, label dict.Sentence, w when, line string, also ...string) Node {
	return Node{Key: key, Also: also, Label: label, when: w, Cmd: "", Ex: line, Title: nil, Rows: nil}
}

// group is the rows under key, whose guide has the heading title.
func group(key string, label dict.Sentence, w when, title dict.Sentence, rows ...Node) Node {
	return Node{Key: key, Also: nil, Label: label, when: w, Cmd: "", Ex: "", Title: title, Rows: rows}
}

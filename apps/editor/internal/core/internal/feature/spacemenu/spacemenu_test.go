package spacemenu

import (
	"slices"
	"testing"
)

// editing is the editor with a text shown and nothing else.
var editing = Now{Single: false, Field: false, Text: true, FullPreview: false, Diff: false, PullRequest: false, Restarts: false}

func keysOf(rows []Node, now Now) []string {
	var out []string
	for i := range rows {
		if rows[i].Usable(now) {
			out = append(out, rows[i].Key)
		}
	}
	return out
}

// No level has the same key twice, every row has a label, a leaf does one thing, and a group
// has rows and a heading.
func TestTreeIsWellFormed(t *testing.T) {
	var walk func(path string, rows []Node)
	walk = func(path string, rows []Node) {
		seen := map[string]bool{}
		for _, n := range rows {
			for _, k := range append([]string{n.Key}, n.Also...) {
				if seen[k] {
					t.Errorf("%s%s: key used twice", path, k)
				}
				seen[k] = true
			}
			if n.Label == nil {
				t.Errorf("%s%s: no label", path, n.Key)
			}
			if n.Rows == nil {
				if (n.Cmd == "") == (n.Ex == "") || n.Title != nil {
					t.Errorf("%s%s: a leaf needs a command name or a : command, and no heading", path, n.Key)
				}
				continue
			}
			if n.Cmd != "" || n.Ex != "" || n.Title == nil || len(n.Rows) == 0 {
				t.Errorf("%s%s: a group needs rows and a heading, and does nothing itself", path, n.Key)
			}
			walk(path+n.Key+" ", n.Rows)
		}
	}
	walk("Space ", Tree)
}

// What the menu shows depends on what the editor is at.
func TestUsable(t *testing.T) {
	at := func(change func(now *Now)) Now { now := editing; change(&now); return now }
	for _, c := range []struct {
		what  string
		group string
		now   Now
		want  []string
	}{
		{what: "editing", group: "", now: editing, want: []string{"f", "b", "/", "e", "t", "m", "a", "y", "p", "P", "r", "l", "k", "g", "w", "o", "q", "?"}},
		{what: "a pull request", group: "", now: at(func(n *Now) { n.Diff, n.PullRequest = true, true }), want: []string{"f", "b", "/", "e", "t", "m", "a", "y", "p", "P", "r", "l", "k", "g", "v", "w", "o", "q", "?"}},
		{what: "a field", group: "", now: at(func(n *Now) { n.Field, n.Single = true, true }), want: []string{"y", "p", "P", "r"}},
		{what: "the full preview", group: "l", now: at(func(n *Now) { n.FullPreview = true }), want: []string{"d", "R"}},
		{what: "no text", group: "l", now: at(func(n *Now) { n.Text = false }), want: []string{"d", "R"}},
		{what: "no diff", group: "g", now: editing, want: []string{"p", "h"}},
		{what: "a pane of kisui-terminal", group: "q", now: at(func(n *Now) { n.Restarts = true }), want: []string{"q", "Q", "w", "r"}},
	} {
		rows, _ := Level(c.group)
		if got := keysOf(rows, c.now); !slices.Equal(got, c.want) {
			t.Errorf("%s: Space %s shows %v, want %v", c.what, c.group, got, c.want)
		}
	}
}

// A key bound to a leaf runs it only when its group can be used too.
func TestCanRunAsksTheGroup(t *testing.T) {
	if n := Press("v", "c", editing); n != nil {
		t.Errorf("Space v c picks %s without a pull request", n.Cmd)
	}
	if CanRun("review_comment", editing) || !CanRun("file_picker", editing) || CanRun("no_such", editing) {
		t.Error("a bound key and the menu differ")
	}
	reviewing := editing
	reviewing.Diff, reviewing.PullRequest = true, true
	if n := Press("v", "c", reviewing); n == nil || n.Cmd != "review_comment" || !CanRun("review_comment", reviewing) {
		t.Errorf("Space v c picks %v while reviewing", n)
	}
}

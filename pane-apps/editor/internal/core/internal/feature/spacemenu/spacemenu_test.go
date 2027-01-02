package spacemenu_test

import (
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/spacemenu"
)

// editing is the editor with a text shown and nothing else.
var editing = spacemenu.Now{Single: false, Field: false, Text: true, FullPreview: false, Diff: false, PullRequest: false, Restarts: false}

func keysOf(rows []spacemenu.Node, now spacemenu.Now) []string {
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
	var walk func(path string, rows []spacemenu.Node)
	walk = func(path string, rows []spacemenu.Node) {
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
	walk("Space ", spacemenu.Tree)
}

// What the menu shows depends on what the editor is at.
func TestUsable(t *testing.T) {
	at := func(change func(now *spacemenu.Now)) spacemenu.Now { now := editing; change(&now); return now }
	for _, c := range []struct {
		what  string
		group string
		now   spacemenu.Now
		want  []string
	}{
		{what: "editing", group: "", now: editing, want: []string{"f", "b", "/", "e", "t", "m", "a", "y", "p", "P", "r", "l", "k", "g", "w", "o", "q", "?"}},
		{what: "a pull request", group: "", now: at(func(n *spacemenu.Now) { n.Diff, n.PullRequest = true, true }), want: []string{"f", "b", "/", "e", "t", "m", "a", "y", "p", "P", "r", "l", "k", "g", "v", "w", "o", "q", "?"}},
		{what: "a field", group: "", now: at(func(n *spacemenu.Now) { n.Field, n.Single = true, true }), want: []string{"y", "p", "P", "r"}},
		{what: "the full preview", group: "l", now: at(func(n *spacemenu.Now) { n.FullPreview = true }), want: []string{"d", "R"}},
		{what: "no text", group: "l", now: at(func(n *spacemenu.Now) { n.Text = false }), want: []string{"d", "R"}},
		{what: "no diff", group: "g", now: editing, want: []string{"p", "h"}},
		{what: "a pane of kisui-terminal", group: "q", now: at(func(n *spacemenu.Now) { n.Restarts = true }), want: []string{"q", "Q", "w", "r"}},
	} {
		rows, _ := spacemenu.Level(c.group)
		if got := keysOf(rows, c.now); !slices.Equal(got, c.want) {
			t.Errorf("%s: Space %s shows %v, want %v", c.what, c.group, got, c.want)
		}
	}
}

// A key bound to a leaf runs it only when its group can be used too.
func TestCanRunAsksTheGroup(t *testing.T) {
	if n := spacemenu.Press("v", "c", editing); n != nil {
		t.Errorf("Space v c picks %s without a pull request", n.Cmd)
	}
	if spacemenu.CanRun("review_comment", editing) || !spacemenu.CanRun("file_picker", editing) || spacemenu.CanRun("no_such", editing) {
		t.Error("a bound key and the menu differ")
	}
	reviewing := editing
	reviewing.Diff, reviewing.PullRequest = true, true
	if n := spacemenu.Press("v", "c", reviewing); n == nil || n.Cmd != "review_comment" || !spacemenu.CanRun("review_comment", reviewing) {
		t.Errorf("Space v c picks %v while reviewing", n)
	}
}

package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The menu of Space, the palette and the operations go together: each row does an operation
// that is there or a ":" command that is there, and no operation is out of reach.
func TestRowsAndOperationsGoTogether(t *testing.T) {
	reached := map[string]bool{}
	check := func(row, name, line string) {
		switch {
		case (name == "") == (line == ""):
			t.Errorf("%s does %q and %q: a row has a name or a : command", row, name, line)
		case name != "" && named[name] == nil:
			t.Errorf("%s: there is no operation %q", row, name)
		case line != "" && excmd.Parse(line).Command == excmd.Command(excmd.Unknown{}):
			t.Errorf("%s: there is no command :%s", row, line)
		}
		reached[name] = true
	}
	var walk func(path string, rows []spacemenu.Node)
	walk = func(path string, rows []spacemenu.Node) {
		for _, n := range rows {
			if n.Rows != nil {
				walk(path+n.Key+" ", n.Rows)
				continue
			}
			check(path+n.Key, n.Cmd, n.Ex)
			if editkeys.IsCommand(n.Cmd) {
				t.Errorf("%s%s: %q is a command of the modal editing too, which [keys.*] would take", path, n.Key, n.Cmd)
			}
		}
	}
	walk("Space ", spacemenu.Tree)
	for _, c := range palette.Commands() {
		check(c.Name.String(), c.Cmd, c.Ex)
	}
	for name := range named {
		if !reached[name] {
			t.Errorf("no row does the operation %q", name)
		}
	}
}

// Without a pull request, the palette says where reviewing works.
func TestReviewOperationsNeedAPullRequest(t *testing.T) {
	a, _ := gitDiffApp(t)
	for name := range reviewOperations {
		a.status.Clear()
		if effs := a.operate(name, ""); effs != nil || !dicttest.Is(a.status.Msg(), dict.Dict.ReviewNeedPR) {
			t.Errorf("%s: %v, %q", name, effs, a.status.Msg())
		}
	}
}

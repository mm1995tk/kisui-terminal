package state_test

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Each row of the menu of Space and of the palette does one thing: an operation, or a ":"
// command that is there. That the operations are there, and that none is out of reach, is
// checked where they are put together.
func TestRowsDoOneThing(t *testing.T) {
	check := func(row, name, line string) {
		switch {
		case (name == "") == (line == ""):
			t.Errorf("%s does %q and %q: a row has a name or a : command", row, name, line)
		case line != "" && excmd.Parse(line).What == excmd.Command(excmd.Unknown{}):
			t.Errorf("%s: there is no command :%s", row, line)
		}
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
}

// Without a pull request, the palette says where reviewing works.
func TestReviewOperationsNeedAPullRequest(t *testing.T) {
	a, _ := gitDiffApp(t)
	reviewing := map[string]bool{}
	for _, n := range spacemenu.Find(spacemenu.Tree, "v").Rows {
		reviewing[n.Cmd] = true
	}
	for _, c := range palette.Commands() {
		if !reviewing[c.Cmd] {
			continue
		}
		delete(reviewing, c.Cmd)
		name := c.Name.String()
		inside(a).Status.Clear()
		if effs := fromPalette(a, name); effs != nil || !dicttest.Is(inside(a).Status.Msg(), dict.Dict.ReviewNeedPR) {
			t.Errorf("%s: %v, %q", name, effs, inside(a).Status.Msg())
		}
	}
	if len(reviewing) != 0 {
		t.Errorf("not in the palette: %v", reviewing)
	}
}

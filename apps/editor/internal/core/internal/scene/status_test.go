package scene

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/worktree"
)

// The status line has room for one message: a question is before what was said last, and
// that is before the keys of the marks, which diff mode has in another row.
func TestMessageOfTheStatusLine(t *testing.T) {
	x, _ := shown(t, "one\n")
	pulls := pullreq.New(x.desk.Top(), worktree.Repo{Top: "", Branch: ""})
	said := statusline.State{}
	line := StatusLine{
		Texts: x, Keys: nil, Lang: nil, Trust: nil, Pulls: &pulls, Line: &said,
		Focus: regions.FocusEditor, Asking: false, Mark: msg.S("m:mark"), Version: "",
	}
	check := func(when, want string, wantBad, wantKeys bool) {
		t.Helper()
		if m, bad, keys := line.message(); m.String() != want || bad != wantBad || keys != wantKeys {
			t.Errorf("%s: %q, bad %v, keys %v", when, m.String(), bad, keys)
		}
	}
	check("on a mark", "m:mark", false, true)
	said.Say(msg.S("no"), true)
	check("after an error", "no", true, false)
	line.Asking = true
	check("while a question is asked", "", false, false)
	line.Asking = false
	said.Clear()
	compared(t, x, "zero\n")
	check("in diff mode", "", false, false)
}

package scene_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/worktree"
)

// The status line has room for one message: a question is before what was said last, and
// that is before the keys of the marks, which diff mode has in another row.
func TestMessageOfTheStatusLine(t *testing.T) {
	x, _ := shown(t, "one\n")
	from, pulls := partsOf(x), pullreq.New(x.desk.Top(), worktree.Repo{Top: "", Branch: ""})
	said := statusline.State{}
	line := scene.StatusLine{
		Texts: x.Texts, Keys: from.Keys, Lang: from.Lang, Trust: new(trust.State), Pulls: &pulls, Line: &said,
		Focus: regions.FocusEditor, Asking: false, Mark: msg.S("m:mark"), Version: "",
	}
	check := func(when, want string, wantBad, wantKeys bool) {
		t.Helper()
		if s := line.Status(); s.Msg.String() != want || s.MsgErr != wantBad || s.Keys != wantKeys {
			t.Errorf("%s: %q, bad %v, keys %v", when, s.Msg, s.MsgErr, s.Keys)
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

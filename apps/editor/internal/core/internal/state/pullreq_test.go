package state

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
)

// readChanges reads the changes of base (or of the pull request pr) against right into the
// diff mode of a, as the Run that diff mode asks for does.
func readChanges(a *State, base, right string, pr *prdata.Info) {
	a.HandleEvent(PullReply{Reply: pullreq.Changes(gitdiff.Load(a.desk.Diff().Gen(), a.root, base, right, pr))})
}

// pullReply is the reply of a pull request that effs run for.
func pullReply(t *testing.T, effs []Effect) pullreq.Reply {
	t.Helper()
	ev, ok := runOf(t, effs).(PullReply)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	return ev.Reply
}

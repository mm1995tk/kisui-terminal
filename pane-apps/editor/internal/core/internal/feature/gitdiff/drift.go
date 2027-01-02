package gitdiff

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// HeadDrift is how the local HEAD stands against its remote: the branch's
// upstream or, for a pull request whose branch is not the one checked out,
// the pull request's head commit. Nothing is fetched; it is the remote as
// this repository last saw it.
type HeadDrift struct {
	Ref  string      // the remote, as the band names it ("origin/feature", "PR #7")
	PR   bool        // Ref is a pull request's head, which only checking out its branch brings HEAD to
	Sync prdata.Sync // Known is false without a remote (no upstream): not drifted
}

// noDrift is HEAD without a remote to differ from.
func noDrift() HeadDrift {
	return HeadDrift{
		Ref: "",
		PR:  false,
		Sync: prdata.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		},
	}
}

// Drifted reports whether HEAD and the remote are on different commits (HEAD
// ahead, behind or both).
func (d HeadDrift) Drifted() bool { return d.Sync.Known && (d.Sync.Ahead > 0 || d.Sync.Behind > 0) }

// Text is the reason the band gives, or the zero Msg when HEAD agrees.
func (d HeadDrift) Text() msg.Msg {
	switch {
	case !d.Drifted():
		return msg.S("")
	case d.PR:
		return msg.T3(dict.Dict.DiffDriftPR, d.Ref, d.Sync.Ahead, d.Sync.Behind)
	case d.Sync.Ahead > 0 && d.Sync.Behind > 0:
		return msg.T3(dict.Dict.DiffDriftDiverged, d.Ref, d.Sync.Ahead, d.Sync.Behind)
	case d.Sync.Behind > 0:
		return msg.T2(dict.Dict.DiffDriftBehind, d.Ref, d.Sync.Behind)
	}
	return msg.T2(dict.Dict.DiffDriftAhead, d.Ref, d.Sync.Ahead)
}

// DriftOf finds how HEAD stands against its remote. Without a pull
// request the remote is the upstream of the branch checked out; with one it
// is that too while the pull request's branch is the one checked out (so a
// push shows at once), and otherwise the pull request's head commit. A branch
// without an upstream has no remote to differ from.
func DriftOf(root string, pr *prdata.Info) HeadDrift {
	if pr != nil {
		cur, _ := extcmd.Run(root, nil, "git", "rev-parse", "--abbrev-ref", "HEAD")
		if strings.TrimSpace(string(cur)) != pr.HeadRefName {
			return HeadDrift{Ref: fmt.Sprintf("PR #%d", pr.Number), PR: true, Sync: prdata.SyncWith(root, pr.HeadRefOid)}
		}
	}
	out, err := extcmd.Run(root, nil, "git", "rev-parse", "--abbrev-ref", "@{upstream}")
	if err != nil {
		return noDrift()
	}
	ref := strings.TrimSpace(string(out))
	return HeadDrift{Ref: ref, Sync: prdata.SyncWith(root, ref), PR: false}
}

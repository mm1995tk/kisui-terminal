package prdata

import (
	"fmt"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Sync is how the local HEAD stands against the pull request's head commit.
type Sync struct {
	Known  bool // the head commit is available locally
	Ahead  int  // local commits not in the pull request
	Behind int  // pull request commits not in HEAD
	// NotFetched: the pull request was not fetched (the folder is not
	// trusted), so the comparison uses what the repository had: the base may
	// be old, and the head may be missing (Known false)
	NotFetched bool
}

// Text is the status line note for the state, or "" when they agree. Not
// fetching comes first: the list of changes itself may differ from the pull
// request's, and r does not pull until the folder is trusted.
func (s Sync) Text() msg.Msg {
	switch {
	case s.NotFetched && !s.Known:
		return msg.T(dict.Dict.GitHubNotFetchedNoHead)
	case s.NotFetched:
		return msg.T(dict.Dict.GitHubNotFetchedStale)
	case !s.Known:
		return msg.S("")
	case s.Ahead > 0 && s.Behind > 0:
		return msg.T(dict.Dict.GitHubDiverged)
	case s.Behind > 0:
		return msg.T(dict.Dict.GitHubPRUpdated)
	case s.Ahead > 0:
		return msg.T1(dict.Dict.GitHubUnpushed, s.Ahead)
	}
	return msg.S("")
}

// SyncWith compares HEAD with the pull request's head commit oid.
func SyncWith(root, oid string) Sync {
	if _, err := extcmd.Run(root, nil, "git", "cat-file", "-e", oid+"^{commit}"); err != nil {
		return Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		}
	}
	out, err := extcmd.Run(root, nil, "git", "rev-list", "--left-right", "--count", "HEAD..."+oid)
	if err != nil {
		return Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		}
	}
	var ahead, behind int
	if _, err := fmt.Sscan(string(out), &ahead, &behind); err != nil {
		return Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		}
	}
	return Sync{
		Known:      true,
		Ahead:      ahead,
		Behind:     behind,
		NotFetched: false,
	}
}

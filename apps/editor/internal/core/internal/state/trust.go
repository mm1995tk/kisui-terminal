package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// FolderTrust is the trust of the folder (internal/core/internal/feature/trust) in the
// editor: what is read and started again once it is answered whether the folder is trusted.
type FolderTrust struct {
	State   *trust.State
	Config  Configuration // the folder may have settings of its own
	Servers stage.Servers
	Search  *search.Panel
	Tree    *explorer.Tree
	Desk    *desk.State
	Pulls   *pullreq.State // a pull request may wait for the answer
	Status  *statusline.State
	Root    string
}

// folderTrust is the trust of the folder with what follows from the answers about it.
func (a *State) folderTrust() FolderTrust {
	return FolderTrust{
		State: &a.trust, Config: a.configuration(), Servers: a.servers(), Search: a.search, Tree: a.explorer, Desk: &a.desk,
		Pulls: &a.pulls, Status: &a.status, Root: a.root,
	}
}

// did does what the outcomes of the trust of the folder ask of the editor. It gives back
// what is left to do for the pull request that waited for the answer (comparing.pullDid).
func (f FolderTrust) did(outcomes []trust.Outcome) []pullreq.Outcome {
	var pulls []pullreq.Outcome
	for _, o := range outcomes {
		switch o := o.(type) {
		case trust.Restricted:
			f.Config.reload()
		case trust.Trusted:
			f.useTrusted(o)
		case trust.OpenPR:
			pulls = append(pulls, f.Pulls.OpenWaiting(f.Desk)...)
		case trust.FetchPR:
			pulls = append(pulls, f.Pulls.ReadUnfetched(f.Desk)...)
		case trust.Notice:
			f.Status.Say(o.Msg, false)
		}
	}
	return pulls
}

// useTrusted reads and starts what was left out while the folder was not
// trusted, and says so.
func (f FolderTrust) useTrusted(t trust.Trusted) {
	status := f.Status
	status.Clear()
	f.Config.reload()
	// the mistake in the project's settings, if any, stays on the status line
	reloadMsg, reloadErr := status.Msg(), status.Bad()
	// the search starts with the project's include and exclude (nothing has
	// been typed into it: every key went to the question)
	f.Search.SetDefaults(f.Config.InUse.cfg.Search)
	f.Servers.Restart(f.Desk.All())
	f.Tree.LoadGitStatus()
	switch {
	case t.Err != nil:
		status.Fail(t.Err)
	case reloadErr:
		status.Say(reloadMsg, true)
	default:
		status.Info(msg.T1(dict.Dict.TrustTrusted, t.Dir))
	}
}

// key takes the keys while the question is open.
func (f FolderTrust) key(key string) []pullreq.Outcome {
	return f.did(f.State.Key(f.Config.Build, f.Root, key))
}

// command is :trust.
func (f FolderTrust) command() []pullreq.Outcome {
	if f.Config.Single {
		return nil
	}
	return f.did(f.State.Command(f.Config.Build, f.Root))
}

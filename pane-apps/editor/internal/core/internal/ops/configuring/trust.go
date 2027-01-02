package configuring

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/pullreq"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// FolderTrust is the trust of the folder (internal/core/internal/feature/trust) in the
// editor: what is read and started again once it is answered whether the folder is trusted.
type FolderTrust struct {
	state   *trust.State
	config  Configuration // the folder may have settings of its own
	servers stage.Servers
	search  *search.Panel
	tree    *explorer.Tree
	desk    *desk.State
	pulls   *pullreq.State // a pull request may wait for the answer
	status  *statusline.State
	root    string
}

// NewFolderTrust is the trust of the folder with what follows from the answers about it.
func NewFolderTrust(
	state *trust.State, config Configuration, servers stage.Servers, search *search.Panel, tree *explorer.Tree,
	desk *desk.State, pulls *pullreq.State, status *statusline.State, root string,
) FolderTrust {
	return FolderTrust{
		state: state, config: config, servers: servers, search: search, tree: tree, desk: desk, pulls: pulls,
		status: status, root: root,
	}
}

// did does what the outcomes of the trust of the folder ask of the editor. It gives back
// what is left to do for the pull request that waited for the answer (comparing.Followup.PullDid).
func (f FolderTrust) did(outcomes []trust.Outcome) []pullreq.Outcome {
	var pulls []pullreq.Outcome
	for _, o := range outcomes {
		switch o := o.(type) {
		case trust.Restricted:
			f.config.Reload()
		case trust.Trusted:
			f.useTrusted(o)
		case trust.OpenPR:
			pulls = append(pulls, f.pulls.OpenWaiting(f.desk)...)
		case trust.FetchPR:
			pulls = append(pulls, f.pulls.ReadUnfetched(f.desk)...)
		case trust.Notice:
			f.status.Say(o.Msg, false)
		}
	}
	return pulls
}

// useTrusted reads and starts what was left out while the folder was not
// trusted, and says so.
func (f FolderTrust) useTrusted(t trust.Trusted) {
	status := f.status
	status.Clear()
	f.config.Reload()
	// the mistake in the project's settings, if any, stays on the status line
	reloadMsg, reloadErr := status.Msg(), status.Bad()
	// the search starts with the project's include and exclude (nothing has
	// been typed into it: every key went to the question)
	f.search.SetDefaults(f.config.inUse.Config.Search)
	f.servers.Restart(f.desk.All())
	f.tree.LoadGitStatus()
	switch {
	case t.Err != nil:
		status.Fail(t.Err)
	case reloadErr:
		status.Say(reloadMsg, true)
	default:
		status.Info(msg.T1(dict.Dict.TrustTrusted, t.Dir))
	}
}

// Key takes the keys while the question is open.
func (f FolderTrust) Key(key string) []pullreq.Outcome {
	return f.did(f.state.Key(f.config.build, f.root, key))
}

// Command is :trust.
func (f FolderTrust) Command() []pullreq.Outcome {
	if f.config.single {
		return nil
	}
	return f.did(f.state.Command(f.config.build, f.root))
}

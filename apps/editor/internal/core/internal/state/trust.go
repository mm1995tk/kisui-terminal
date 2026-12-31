package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// FolderTrust is the trust of the folder (internal/core/internal/feature/trust) in the
// editor: what is read and started again once it is answered whether the folder is trusted.
type FolderTrust struct {
	State     *trust.State
	Files     stage.Files
	Config    Configuration
	Servers   Language
	Search    *search.Panel
	comparing comparing // a pull request may wait for the answer
}

// folderTrust is the trust of the folder with what follows from the answers about it.
func (a *State) folderTrust() FolderTrust {
	return FolderTrust{
		State: &a.trust, Files: a.files(), Config: a.configuration(), Servers: a.language(), Search: a.search, comparing: a.comparing(),
	}
}

// did does what the outcomes of the trust of the folder ask of the editor.
func (f FolderTrust) did(outcomes []trust.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case trust.Restricted:
			f.Config.reload()
		case trust.Trusted:
			f.useTrusted(o)
		case trust.OpenPR:
			effs = append(effs, f.comparing.pullDid(f.comparing.pulls.OpenWaiting(f.Files.Desk))...)
		case trust.FetchPR:
			effs = append(effs, f.comparing.pullDid(f.comparing.pulls.ReadUnfetched(f.Files.Desk))...)
		case trust.Notice:
			f.Files.Status.Say(o.Msg, false)
		}
	}
	return effs
}

// useTrusted reads and starts what was left out while the folder was not
// trusted, and says so.
func (f FolderTrust) useTrusted(t trust.Trusted) {
	status := f.Files.Status
	status.Clear()
	f.Config.reload()
	// the mistake in the project's settings, if any, stays on the status line
	reloadMsg, reloadErr := status.Msg(), status.Bad()
	// the search starts with the project's include and exclude (nothing has
	// been typed into it: every key went to the question)
	f.Search.SetDefaults((*f.Config.Current).Search)
	f.Servers.restart()
	f.Files.Tree.LoadGitStatus()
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
func (f FolderTrust) key(key string) []Effect {
	return f.did(f.State.Key(f.Config.Build, f.Files.Root, key))
}

// command is :trust.
func (f FolderTrust) command() []Effect {
	if f.Files.Stage.Single {
		return nil
	}
	return f.did(f.State.Command(f.Config.Build, f.Files.Root))
}

package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The trust of the folder (internal/core/internal/feature/trust) in the editor: what is
// read and started again once it is answered whether the folder is trusted.

// folderTrust is the trust of the folder that is open, and the pull request that
// waits for the answer.
type folderTrust struct {
	trust.State
	pr waitingPR
}

// waitingPR is a pull request to open once the question whether to trust the
// folder is answered, either way. seq is the lookup of pull requests it came
// from (gitdiff.State.PrSeq): a later one, or closing diff mode, leaves it behind.
type waitingPR struct {
	open func() []Effect
	seq  int
}

// trustDid does what the outcomes of the trust of the folder ask of the editor.
func (a *State) trustDid(outcomes []trust.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case trust.Restricted:
			effs = append(effs, a.ExecCommand("config-reload")...)
		case trust.Trusted:
			effs = append(effs, a.useTrusted(o)...)
		case trust.OpenPR:
			pr := a.trust.pr
			a.trust.pr = waitingPR{open: nil, seq: 0}
			if pr.seq == a.gd.PrSeq {
				effs = append(effs, pr.open()...)
			}
		case trust.FetchPR:
			if a.gd.PrShown() && a.review.Sync.NotFetched {
				effs = append(effs, a.loadReview()...)
			}
		case trust.Notice:
			a.status.Msg, a.status.Err = o.Msg, false
		}
	}
	return effs
}

// useTrusted reads and starts what was left out while the folder was not
// trusted, and says so.
func (a *State) useTrusted(t trust.Trusted) []Effect {
	a.status.Msg, a.status.Err = msg.S(""), false
	effects := a.ExecCommand("config-reload")
	// the mistake in the project's settings, if any, stays on the status line
	reloadMsg, reloadErr := a.status.Msg, a.status.Err
	// the search starts with the project's include and exclude (nothing has
	// been typed into it: every key went to the question)
	a.search.SetDefaults(a.cfg.Search)
	effects = append(effects, a.ExecCommand("lsp-restart")...)
	a.explorer.LoadGitStatus()
	switch {
	case t.Err != nil:
		a.status.Fail(t.Err)
	case reloadErr:
		a.status.Msg, a.status.Err = reloadMsg, true
	default:
		a.status.Info(msg.T1(dict.Dict.TrustTrusted, t.Dir))
	}
	return effects
}

// configOptions are the options the settings of the folder are read with: in
// restricted mode, without the project's.
func (a *State) configOptions() config.Options {
	o := a.build().Config
	o.NoProject = a.trust.Restricted
	return o
}

// handleTrustKey takes the keys while the question is open.
func (a *State) handleTrustKey(key string) []Effect {
	return a.trustDid(a.trust.Key(a.build().Config, a.root, key))
}

// askTrustForPR asks whether to trust the folder before a pull request is
// fetched. open opens it once that is answered, in place of an older one that
// waited.
func (a *State) askTrustForPR(open func() []Effect) {
	a.trust.AskForPR()
	a.trust.pr = waitingPR{open: open, seq: a.gd.PrSeq}
}

// trustCommand is :trust.
func (a *State) trustCommand() []Effect {
	if a.single {
		return nil
	}
	return a.trustDid(a.trust.Command(a.build().Config, a.root))
}

// gitRestricted reports whether the git of the folder runs restricted: then
// only the git that reads runs.
func (a *State) gitRestricted() bool { return trust.GitRestricted(a.root) }

package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/trust"
)

// The trust of the folder (core/internal/feature/trust) in the editor: what is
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
func (a *Core) trustDid(outcomes []trust.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case trust.Restricted:
			effs = append(effs, a.ExecCommand("config-reload")...)
		case trust.Trusted:
			effs = append(effs, a.useTrusted(o)...)
		case trust.OpenPR:
			pr := a.Trust.pr
			a.Trust.pr = waitingPR{open: nil, seq: 0}
			if pr.seq == a.Gd.PrSeq {
				effs = append(effs, pr.open()...)
			}
		case trust.FetchPR:
			if a.Gd.PrShown() && a.Review.Sync.NotFetched {
				effs = append(effs, a.loadReview()...)
			}
		case trust.Notice:
			a.Status.Msg, a.Status.Err = o.Msg, false
		}
	}
	return effs
}

// useTrusted reads and starts what was left out while the folder was not
// trusted, and says so.
func (a *Core) useTrusted(t trust.Trusted) []Effect {
	a.Status.Msg, a.Status.Err = msg.Msg{Key: "", Args: nil}, false
	effects := a.ExecCommand("config-reload")
	// the mistake in the project's settings, if any, stays on the status line
	reloadMsg, reloadErr := a.Status.Msg, a.Status.Err
	// the search starts with the project's include and exclude (nothing has
	// been typed into it: every key went to the question)
	a.Search.SetDefaults(a.Cfg.Search)
	effects = append(effects, a.ExecCommand("lsp-restart")...)
	a.Explorer.LoadGitStatus()
	switch {
	case t.Err != nil:
		a.Status.Fail(t.Err)
	case reloadErr:
		a.Status.Msg, a.Status.Err = reloadMsg, true
	default:
		a.Status.Info("trust.trusted", t.Dir)
	}
	return effects
}

// configOptions are the options the settings of the folder are read with: in
// restricted mode, without the project's.
func (a *Core) configOptions() config.Options {
	o := a.build().Config
	o.NoProject = a.Trust.Restricted
	return o
}

// handleTrustKey takes the keys while the question is open.
func (a *Core) handleTrustKey(key string) []Effect {
	return a.trustDid(a.Trust.Key(a.build().Config, a.Root, key))
}

// askTrustForPR asks whether to trust the folder before a pull request is
// fetched. open opens it once that is answered, in place of an older one that
// waited.
func (a *Core) askTrustForPR(open func() []Effect) {
	a.Trust.AskForPR()
	a.Trust.pr = waitingPR{open: open, seq: a.Gd.PrSeq}
}

// trustCommand is :trust.
func (a *Core) trustCommand() []Effect {
	if a.single {
		return nil
	}
	return a.trustDid(a.Trust.Command(a.build().Config, a.Root))
}

// TrustOverlay is the question whether to trust the folder.
func (a *Core) TrustOverlay() popup.Overlay { return a.Trust.Overlay(a.Root, a.text) }

// gitRestricted reports whether the git of the folder runs restricted: then
// only the git that reads runs.
func (a *Core) gitRestricted() bool { return trust.GitRestricted(a.Root) }

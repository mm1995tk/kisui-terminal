package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The trust of the folder (internal/core/internal/feature/trust) in the editor: what is
// read and started again once it is answered whether the folder is trusted.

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
			effs = append(effs, a.pullDid(a.pulls.OpenWaiting(&a.desk))...)
		case trust.FetchPR:
			effs = append(effs, a.pullDid(a.pulls.ReadUnfetched(&a.desk))...)
		case trust.Notice:
			a.status.Say(o.Msg, false)
		}
	}
	return effs
}

// useTrusted reads and starts what was left out while the folder was not
// trusted, and says so.
func (a *State) useTrusted(t trust.Trusted) []Effect {
	a.status.Clear()
	effects := a.ExecCommand("config-reload")
	// the mistake in the project's settings, if any, stays on the status line
	reloadMsg, reloadErr := a.status.Msg(), a.status.Bad()
	// the search starts with the project's include and exclude (nothing has
	// been typed into it: every key went to the question)
	a.search.SetDefaults(a.cfg.Search)
	effects = append(effects, a.ExecCommand("lsp-restart")...)
	a.explorer.LoadGitStatus()
	switch {
	case t.Err != nil:
		a.status.Fail(t.Err)
	case reloadErr:
		a.status.Say(reloadMsg, true)
	default:
		a.status.Info(msg.T1(dict.Dict.TrustTrusted, t.Dir))
	}
	return effects
}

// configOptions are the options the settings of the folder are read with: in
// restricted mode, without the project's.
func (a *State) configOptions() config.Options {
	o := a.build().Config
	o.NoProject = a.trust.Restricted()
	return o
}

// handleTrustKey takes the keys while the question is open.
func (a *State) handleTrustKey(key string) []Effect {
	return a.trustDid(a.trust.Key(a.build().Config, a.root, key))
}

// trustCommand is :trust.
func (a *State) trustCommand() []Effect {
	if a.single {
		return nil
	}
	return a.trustDid(a.trust.Command(a.build().Config, a.root))
}

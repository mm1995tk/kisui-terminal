package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/saving"
)

// shown is the Effects of a save whose caller does not ask how it went.
func shown(effs []event.Effect, _ error) []event.Effect { return effs }

// saves is what writes the texts to their files.
func (a *State) saves() saving.Saves {
	return saving.NewSaves(a.disk(), a.pal, &a.ask, &a.settings.Config.Editor)
}

// settleSaves does what follows from the files written in this round: the marks keep the
// lines they are on now (agentlink.State.SettleMarks), and the list of changes is read
// again.
func (a *State) settleSaves() []event.Effect {
	written := a.desk.TakeWritten()
	if len(written) == 0 {
		return nil
	}
	var effs []event.Effect
	for _, t := range written {
		effs = event.Batch(effs, a.Agents().Did(a.link.SettleMarks(t)))
	}
	if a.desk.Diff().On() {
		effs = event.Batch(effs, a.Diffs().Reload())
	}
	return effs
}

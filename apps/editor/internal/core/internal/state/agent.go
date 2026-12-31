package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/agents"
)

// Agents is the coding agents with what follows from what they do.
func (a *State) Agents() agents.Agents {
	return agents.NewAgents(
		&a.link, &a.desk, a.files(), a.disk(), a.explorer, a.stage(), &a.lang, &a.snip, a.pal, &a.status, a.root,
	)
}

// tourHasKeys reports whether the tour takes n, p, q and ? now: a tour is
// shown and the editor has the keys in Normal mode, with no key sequence
// begun and the find box closed.
func (a *State) tourHasKeys() bool {
	return a.link.Agent().Tour() != nil && a.regions.Focus() == regions.FocusEditor && a.desk.CurText() != nil &&
		a.editKeys.Mode() == editkeys.Normal && !a.editKeys.Begun() && !a.find.Open()
}

// agentOperations is the operations on what the agents show and are told.
var agentOperations = operations{
	"send_to_agent":     func(a *State) []event.Effect { return a.Agents().SendContext() },
	"goto_next_mark":    func(a *State) []event.Effect { return a.Agents().StepMark(a.desk.CurText(), 1) },
	"goto_prev_mark":    func(a *State) []event.Effect { return a.Agents().StepMark(a.desk.CurText(), -1) },
	"remove_mark":       func(a *State) []event.Effect { return a.Agents().Did(a.link.RemoveMark(&a.desk)) },
	"remove_file_marks": func(a *State) []event.Effect { return a.Agents().Did(a.link.RemoveFileMarks(&a.desk)) },
	"mark_picker":       func(a *State) []event.Effect { return a.Agents().Did(a.link.PickMark(&a.desk)) },
}

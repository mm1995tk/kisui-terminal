package editor

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
)

// What an agent shows in the editor through the control socket: the place it
// points at (point.go), its tour (tour.go) and its marks (mark.go); and the
// context that is sent to one (context.go). The state
// and what follows from it are agent's (internal/core/internal/feature/agent); these
// files hand it the lines of the files and do what it asks for in return.

// MarksSaved is the end of a write of the marks file.
type MarksSaved struct{ agent.MarksWrite }

func (MarksSaved) isEvent() {}

// agentDid does what the outcomes of the agent's feature ask of the editor.
func (a *State) agentDid(outcomes []agent.Outcome) []Effect { return a.agentDidIn(a.Cur(), outcomes) }

// agentDidIn is agentDid for a key that acts on t.
func (a *State) agentDidIn(t *Tab, outcomes []agent.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case agent.Save:
			effs = append(effs, async(func() Event { return MarksSaved{MarksWrite: o.Write()} })...)
		case agent.Goto:
			effs = append(effs, a.showMark(t, o.Mark)...)
		case agent.Pick:
			effs = append(effs, a.pickMark(o.Marks)...)
		case agent.Visit:
			m, shown := a.pointAt(o.Pointer, 0)
			if m.IsZero() {
				a.agent.Visited(o)
			} else {
				a.status.Fail(msg.ErrOf(m))
			}
			effs = append(effs, shown...)
		case agent.Paste:
			if !a.TermInPane() {
				a.SetTerm(true)
				a.SetFocus(FocusTerminal)
			}
			a.out.ui.TermPaste(o.Text)
		case agent.Notice:
			a.status.Msg, a.status.Err = o.Msg, o.Bad
		}
	}
	return effs
}

// marks is the marks of the folder open now.
func (a *State) marks() *agent.Marks {
	a.agent.Marks.Read(a.root, a.single, func() config.Options { return a.build().Config })
	return &a.agent.Marks
}

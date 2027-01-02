package agentlink

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
)

// State is what agents show in the editor, and the Claude Code connected to it.
type State struct {
	root    string
	single  bool             // single-file mode, which has no marks
	options settings.Options // where the marks file is

	agent agent.State // the lines pointed at, the tour, the marks, and the context to send

	server    *ide.Server // nil until the program has made one
	sel       ide.SelectionTracker
	proposals proposal.State                   // the changes Claude Code asks to make
	asked     map[proposal.ID]chan<- ide.Reply // who gets the answer to each of them
}

// New is no agent yet, in the folder root.
func New(root string, single bool, o settings.Options) State {
	return State{
		root: root, single: single, options: o,
		agent:  agent.State{},
		server: nil, sel: ide.SelectionTracker{},
		proposals: proposal.State{}, asked: map[proposal.ID]chan<- ide.Reply{},
	}
}

// Agent is what agents show in the editor now, and what is about to be sent to one.
func (s *State) Agent() *agent.State { return &s.agent }

// Proposals is the changes waiting for the person's decision.
func (s *State) Proposals() *proposal.State { return &s.proposals }

func (s *State) rel(p string) string { return paths.RelTo(s.root, p) }

// did is what is left of outs to the rest of the editor, for what moves nowhere.
func (s *State) did(outs []agent.Outcome) []Outcome {
	var left []Outcome
	for _, o := range outs {
		switch o := o.(type) {
		case agent.Save:
			left = append(left, Run{Do: func() Reply { return Written{MarksWrite: o.Write()} }})
		case agent.Pick:
			left = append(left, Pick{Marks: o.Marks})
		case agent.Paste:
			left = append(left, Paste{Text: o.Text})
		case agent.Notice:
			left = append(left, Notice{Msg: o.Msg, Bad: o.Bad})
		case agent.Goto, agent.Visit:
			// done by moved
		}
	}
	return left
}

// moved is did for what may move to another place, from the tab from (nil: none is open).
func (s *State) moved(d *desk.State, sz frame.Sizes, from *desk.Tab, outs []agent.Outcome) []Outcome {
	var left []Outcome
	for _, o := range outs {
		switch o := o.(type) {
		case agent.Goto:
			left = append(left, s.OpenMark(d, sz, from, o.Mark)...)
		case agent.Visit:
			why, shown := s.show(d, sz, o.Pointer, 0)
			left = append(left, shown...)
			if why.IsZero() {
				s.agent.Visited(o)
			} else {
				left = append(left, failed(why))
			}
		case agent.Save, agent.Pick, agent.Paste, agent.Notice:
			left = append(left, s.did([]agent.Outcome{o})...)
		}
	}
	return left
}

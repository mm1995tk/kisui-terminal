package agents

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Asked does what a request of the control socket has an agent show.
func (x Agents) Asked(r ctl.Request) (agentlink.Answer, []event.Effect) {
	var answer agentlink.Answer
	var outs []agentlink.Outcome
	switch r.Cmd {
	case "open":
		// Open the file (an absolute path) and give the keys to the editor.
		if !filepath.IsAbs(r.Path) || !x.files.GoTo(r.Path, nil) {
			return agentlink.CantOpen(r.Path), nil
		}
		return agentlink.Done(msg.S("")), nil
	case "point":
		answer, outs = x.link.Point(x.desk, x.sizes(), r)
	case "tour":
		answer, outs = x.link.BeginTour(x.desk, x.sizes(), r)
	case "mark":
		answer, outs = x.link.Mark(x.desk, r)
	default:
		answer = agentlink.Refused(msg.T(dict.Dict.ControlUnknownCmd).Add(r.Cmd))
	}
	return answer, x.Did(outs)
}

package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// handleCtl runs a control-socket request. The answer goes out as a ReplyCtl
// Effect, followed by whatever the command itself asked for.
func (a *State) handleCtl(m event.CtlCall) []event.Effect {
	var answer agentlink.Answer
	var effs []event.Effect
	switch m.Req.Cmd {
	case "diff":
		answer, effs = a.comparing().asked(m.Req.Path)
	case "exec":
		answer, effs = a.ctlExec(m.Req.Line)
	default:
		answer, effs = a.Agents().asked(m.Req)
	}
	return append([]event.Effect{event.ReplyCtl{To: m.Reply, Resp: answer}}, effs...)
}

// asked opens diff mode against HEAD for the control socket, and the file path in it unless
// that is "".
func (c comparing) asked(path string) (agentlink.Answer, []event.Effect) {
	effs := c.diffDid(c.desk.Diff().Open(gitdiff.BaseHead))
	if path != "" && !c.files.Show(path, nil) {
		return agentlink.CantOpen(path), effs
	}
	return agentlink.Done(msg.S("")), effs
}

// asked does what a request of the control socket has an agent show.
func (x Agents) asked(r ctl.Request) (agentlink.Answer, []event.Effect) {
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
	return answer, x.did(outs)
}

// ctlExec runs a ":" command for the control socket and reports how it went.
// The command is the same one a person types; failures that exec only
// shows in the status line are turned into the reply.
func (a *State) ctlExec(line string) (agentlink.Answer, []event.Effect) {
	t := a.desk.CurTab()
	c, why := agentlink.Command(line, t != nil && t.Dirty())
	if !why.IsZero() {
		return agentlink.Refused(why), nil
	}
	needsHuman := agentlink.Refused(msg.Cat(":", c.Name, msg.T(dict.Dict.ControlNeedHuman)))
	a.status.Clear()
	before := a.ask.Mark()
	cmd := a.exec(c)
	a.files().Did(a.desk.TakeRefused()) // now, not at the end of the round: the answer says it
	if a.ask.Withdraw(before) {
		return needsHuman, cmd
	}
	if a.pal.Open() || a.cmd.IsOpen() {
		a.pal.Close()
		a.cmd.Close()
		return needsHuman, cmd
	}
	if a.status.Bad() {
		return agentlink.Refused(a.status.Msg()), cmd
	}
	return agentlink.Done(a.status.Msg()), cmd
}

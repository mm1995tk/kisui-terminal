package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// handleCtl runs a control-socket request. The answer goes out as a ReplyCtl
// Effect, followed by whatever the command itself asked for.
func (a *State) handleCtl(m CtlCall) []Effect {
	answer, effs := a.ctl(m.Req)
	return append([]Effect{ReplyCtl{To: m.Reply, Resp: answer}}, effs...)
}

func (a *State) ctl(r ctl.Request) (agentlink.Answer, []Effect) {
	var answer agentlink.Answer
	var outs []agentlink.Outcome
	switch r.Cmd {
	case "diff":
		effs := a.diffWithHead()
		if r.Path == "" {
			return agentlink.Done(msg.S("")), effs
		}
		if !a.OpenFile(r.Path) {
			return agentlink.CantOpen(r.Path), effs
		}
		return agentlink.Done(msg.S("")), Batch(effs, a.SetFocus(regions.FocusEditor))
	case "open":
		// Open the file (an absolute path) and give the keys to the editor.
		if !filepath.IsAbs(r.Path) {
			return agentlink.CantOpen(r.Path), nil
		}
		a.desk.MarkJump(a.desk.Cur())
		if !a.OpenFile(r.Path) {
			return agentlink.CantOpen(r.Path), nil
		}
		return agentlink.Done(msg.S("")), a.SetFocus(regions.FocusEditor)
	case "exec":
		return a.ctlExec(r.Line)
	case "point":
		answer, outs = a.link.Point(&a.desk, a.regions.Sizes(), r)
	case "tour":
		answer, outs = a.link.BeginTour(&a.desk, a.regions.Sizes(), r)
	case "mark":
		answer, outs = a.link.Mark(&a.desk, r)
	default:
		answer = agentlink.Refused(msg.T(dict.Dict.ControlUnknownCmd).Add(r.Cmd))
	}
	return answer, a.linkDid(outs)
}

// ctlExec runs a ":" command for the control socket and reports how it went.
// The command is the same one a person types; failures that ExecCommand only
// shows in the status line are turned into the reply.
func (a *State) ctlExec(line string) (agentlink.Answer, []Effect) {
	t := a.desk.CurTab()
	command, name, why := agentlink.Command(line, t != nil && t.Dirty())
	if !why.IsZero() {
		return agentlink.Refused(why), nil
	}
	needsHuman := agentlink.Refused(msg.Cat(":", name, msg.T(dict.Dict.ControlNeedHuman)))
	a.status.Clear()
	before := a.ask.Mark()
	cmd := a.ExecCommand(command)
	a.deskDid(a.desk.TakeRefused()) // now, not at the end of the round: the answer says it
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

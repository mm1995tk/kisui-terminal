package state

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// handleCtl runs a control-socket request. The answer goes out as a ReplyCtl
// Effect, followed by whatever the command itself asked for.
func (a *State) handleCtl(m CtlCall) []Effect {
	var cmd []Effect
	var resp CtlAnswer
	switch m.Req.Cmd {
	case "diff":
		resp = CtlAnswer{OK: true, Error: msg.S(""), Message: msg.S("")}
		cmd = a.diffWithHead()
		if m.Req.Path != "" {
			if !a.OpenFile(m.Req.Path) {
				resp = CtlAnswer{Error: msg.T(dict.Dict.ControlCantOpen).Add(m.Req.Path), OK: false, Message: msg.S("")}
				break
			}
			cmd = Batch(cmd, a.SetFocus(FocusEditor))
		}
	case "open":
		// Open the file (an absolute path) and give the keys to the editor.
		if !filepath.IsAbs(m.Req.Path) {
			resp = CtlAnswer{Error: msg.T(dict.Dict.ControlCantOpen).Add(m.Req.Path), OK: false, Message: msg.S("")}
			break
		}
		a.pushJump()
		if !a.OpenFile(m.Req.Path) {
			resp = CtlAnswer{Error: msg.T(dict.Dict.ControlCantOpen).Add(m.Req.Path), OK: false, Message: msg.S("")}
			break
		}
		resp = CtlAnswer{OK: true, Error: msg.S(""), Message: msg.S("")}
		cmd = a.SetFocus(FocusEditor)
	case "exec":
		resp, cmd = a.ctlExec(m.Req.Line)
	case "point":
		resp, cmd = a.ctlPoint(m.Req)
	case "tour":
		resp, cmd = a.ctlTour(m.Req)
	case "mark":
		resp, cmd = a.ctlMark(m.Req)
	default:
		resp = CtlAnswer{Error: msg.T(dict.Dict.ControlUnknownCmd).Add(m.Req.Cmd), OK: false, Message: msg.S("")}
	}
	return append([]Effect{ReplyCtl{To: m.Reply, Resp: resp}}, cmd...)
}

// ReviewToRoot turns a repository-relative review path into one relative to
// the editor root, which is the terminal's working directory.
func (a *State) ReviewToRoot(p string) string {
	return a.Rel(filepath.Join(a.GitTopDir(), p))
}

// agentForbidden lists ":" commands that an agent may not run: quitting would
// end the agent's own session, and the "!" forms throw away unsaved work.
var agentForbidden = map[string]bool{
	"q": true, "quit": true, "qa": true, "quit-all": true,
	"q!": true, "quit!": true, "qa!": true, "quit-all!": true,
	"wq": true, "x": true, "write-quit": true, "x!": true, "wq!": true,
	"wqa": true, "xa": true, "write-quit-all": true,
	"bc!": true, "bclose!": true, "buffer-close!": true,
	"bca!": true, "bclose-all!": true, "buffer-close-all!": true,
	"bco!": true, "bclose-others!": true, "buffer-close-others!": true,
}

// agentNeedsHuman reports whether the command, written like this, would stop
// at a picker that only a person can answer.
func agentNeedsHuman(name, arg string) bool {
	switch name {
	case "o", "open", "e", "edit", "theme", "grep", "rg", "replace", "rep":
		return arg == ""
	case "pr":
		_, err := strconv.Atoi(strings.TrimPrefix(arg, "#"))
		return err != nil
	case "symbol", "sym", "symbol-all", "sym-all", "action", "code-action", "ca":
		return true
	}
	return false
}

// ctlExec runs a ":" command for the control socket and reports how it went.
// The command is the same one a person types; failures that ExecCommand only
// shows in the status line are turned into the reply.
func (a *State) ctlExec(line string) (CtlAnswer, []Effect) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ":"))
	if line == "" {
		return CtlAnswer{Error: msg.T(dict.Dict.ControlEmptyCmd), OK: false, Message: msg.S("")}, nil
	}
	name, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	if agentForbidden[name] {
		return CtlAnswer{Error: msg.Cat(":", name, msg.T(dict.Dict.ControlNoAgent)), OK: false, Message: msg.S("")}, nil
	}
	switch name {
	case "reload", "rl", "bc", "bclose", "buffer-close":
		if t := a.curTab(); t != nil && t.dirty() {
			return CtlAnswer{Error: msg.Cat(msg.T(dict.Dict.ControlUnsavedBefore), name, msg.T(dict.Dict.ControlUnsavedAfter)), OK: false, Message: msg.S("")}, nil
		}
	}
	if agentNeedsHuman(name, arg) {
		return CtlAnswer{Error: msg.Cat(":", name, msg.T(dict.Dict.ControlNeedArg)), OK: false, Message: msg.S("")}, nil
	}
	a.status.Msg, a.status.Err = msg.S(""), false
	before, refused := a.yesNo(), a.closing.refused
	cmd := a.ExecCommand(line)
	a.tellRefused()             // now, not at the end of the round: the answer says it
	a.closing.refused = refused // an agent that is refused is not a person who chooses
	if q := a.yesNo(); q != nil && q != before {
		// a question that the person did not ask for: an answer to it would be
		// taken for theirs
		a.answered()
		return CtlAnswer{Error: msg.Cat(":", name, msg.T(dict.Dict.ControlNeedHuman)), OK: false, Message: msg.S("")}, cmd
	}
	if a.pal.Open || a.cmd.Open {
		a.pal.Close()
		a.cmd.close()
		return CtlAnswer{Error: msg.Cat(":", name, msg.T(dict.Dict.ControlNeedHuman)), OK: false, Message: msg.S("")}, cmd
	}
	if a.status.Err {
		return CtlAnswer{Error: a.status.Msg, OK: false, Message: msg.S("")}, cmd
	}
	return CtlAnswer{OK: true, Message: a.status.Msg, Error: msg.S("")}, cmd
}

// CtlAnswer is the answer to a control-socket request. Its texts are
// messages; the adapter of the socket turns them into text with Wire.
type CtlAnswer struct {
	OK      bool
	Error   msg.Msg
	Message msg.Msg // exec: the status line after the command
}

// Wire is r as the control socket carries it.
func (r CtlAnswer) Wire() ctl.Response {
	return ctl.Response{OK: r.OK, Error: r.Error.String(), Message: r.Message.String()}
}

// ControlHandler adapts the control socket to a running front end: each
// request is sent to the front end's Update loop (through send) as a
// CtlCall and the reply is awaited.
func ControlHandler(send func(any)) ctl.Handler {
	return func(req ctl.Request) ctl.Response {
		reply := make(chan CtlAnswer, 1)
		send(CtlCall{Req: req, Reply: reply})
		return (<-reply).Wire()
	}
}

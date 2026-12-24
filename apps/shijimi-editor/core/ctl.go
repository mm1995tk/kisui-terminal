package core

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
)

// handleCtl runs a control-socket request. The answer goes out as a ReplyCtl
// Effect, followed by whatever the command itself asked for.
func (a *Core) handleCtl(m CtlCall) []Effect {
	var cmd []Effect
	var resp CtlAnswer
	switch m.Req.Cmd {
	case "diff":
		resp = CtlAnswer{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: msg.Msg{Key: "", Args: nil}}
		f := a.Gd.ByAbs[m.Req.Path]
		if m.Req.Path != "" && a.ChangesListInGUI() && !a.Gd.Loading && f != nil {
			// A file of the list (the GUI sidebar shows it): open it as the list does,
			// also when it is deleted (nothing to open then). The mode stays, the PR
			// one too; any other request (shj diff) is a diff against HEAD.
			if a.Gd.Base == BaseHead {
				cmd = a.diffWithHead() // refreshes, as before
			}
			cmd = Batch(cmd, a.OpenChange(f))
			break
		}
		cmd = a.diffWithHead()
		if m.Req.Path != "" {
			if !a.OpenFile(m.Req.Path) {
				resp = CtlAnswer{Error: msg.T("ctl.cantopen").Add(m.Req.Path), OK: false, Message: msg.Msg{Key: "", Args: nil}}
				break
			}
			cmd = Batch(cmd, a.SetFocus(FocusEditor))
		}
	case "open":
		// What the GUI file tree asks for when a file is pressed: open the file
		// (an absolute path) and give the keys to the editor.
		if !filepath.IsAbs(m.Req.Path) {
			resp = CtlAnswer{Error: msg.T("ctl.cantopen").Add(m.Req.Path), OK: false, Message: msg.Msg{Key: "", Args: nil}}
			break
		}
		a.pushJump()
		if !a.OpenFile(m.Req.Path) {
			resp = CtlAnswer{Error: msg.T("ctl.cantopen").Add(m.Req.Path), OK: false, Message: msg.Msg{Key: "", Args: nil}}
			break
		}
		resp = CtlAnswer{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: msg.Msg{Key: "", Args: nil}}
		cmd = a.SetFocus(FocusEditor)
	case "exec":
		resp, cmd = a.ctlExec(m.Req.Line)
	case "changes-key":
		resp, cmd = a.ctlChangesKey(m.Req.Line)
	case "point":
		resp, cmd = a.ctlPoint(m.Req)
	case "tour":
		resp, cmd = a.ctlTour(m.Req)
	case "mark":
		resp, cmd = a.ctlMark(m.Req)
	default:
		resp = CtlAnswer{Error: msg.T("ctl.unknowncmd").Add(m.Req.Cmd), OK: false, Message: msg.Msg{Key: "", Args: nil}}
	}
	return append([]Effect{ReplyCtl{To: m.Reply, Resp: resp}}, cmd...)
}

// ctlChangesKey handles a key the GUI pressed in its CHANGES list that only
// the shj can act on (s, r, R, x, Space and ":"): it is handled as if it was
// pressed with the focus on our own list. It is refused unless the GUI shows
// the list (the diff mode, with the GUI listing the changes of its base).
func (a *Core) ctlChangesKey(line string) (CtlAnswer, []Effect) {
	var k keys.Key
	switch line {
	case "s", "r", "R", "x", ":":
		k = keys.Key{
			Code:        rune(line[0]),
			Text:        line,
			ShiftedCode: 0,
			BaseCode:    0,
			Mod:         0,
			Repeat:      false,
		}
	case "space":
	default:
		return CtlAnswer{Error: msg.T("ctl.unknowncmd").Add("changes-key " + line), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	if !a.ChangesListInGUI() {
		return CtlAnswer{Error: msg.T("ctl.nochangeslist"), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	a.GUI.changesSpace = false
	if line == "space" {
		a.GUI.changesSpace = true
		return CtlAnswer{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	return CtlAnswer{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: msg.Msg{Key: "", Args: nil}}, a.handleChangesKey(k)
}

// ReviewToRoot turns a repository-relative review path into one relative to
// the editor root, which is the terminal's working directory.
func (a *Core) ReviewToRoot(p string) string {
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
func (a *Core) ctlExec(line string) (CtlAnswer, []Effect) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ":"))
	if line == "" {
		return CtlAnswer{Error: msg.T("ctl.emptycmd"), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	name, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	if agentForbidden[name] {
		return CtlAnswer{Error: msg.Cat(":", name, msg.T("ctl.noagent")), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	switch name {
	case "reload", "rl", "bc", "bclose", "buffer-close":
		if t := a.curTab(); t != nil && t.dirty() {
			return CtlAnswer{Error: msg.Cat(msg.T("ctl.unsaved1"), name, msg.T("ctl.unsaved2")), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
		}
	}
	if agentNeedsHuman(name, arg) {
		return CtlAnswer{Error: msg.Cat(":", name, msg.T("ctl.needarg")), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	a.Status.Msg, a.Status.Err = msg.Msg{Key: "", Args: nil}, false
	cmd := a.ExecCommand(line)
	a.tellRefused() // now, not at the end of the round: the answer says it
	// Only a key press clears this, so it must not carry over to a person.
	a.closing.tab = false
	if a.Pal.Open || a.Cmd.Open {
		a.Pal.Close()
		a.Cmd.close()
		return CtlAnswer{Error: msg.Cat(":", name, msg.T("ctl.needhuman")), OK: false, Message: msg.Msg{Key: "", Args: nil}}, cmd
	}
	if a.Status.Err {
		return CtlAnswer{Error: a.Status.Msg, OK: false, Message: msg.Msg{Key: "", Args: nil}}, cmd
	}
	return CtlAnswer{OK: true, Message: a.Status.Msg, Error: msg.Msg{Key: "", Args: nil}}, cmd
}

// CtlAnswer is the answer to a control-socket request. Its texts are
// messages; the adapter of the socket turns them into text with Wire.
type CtlAnswer struct {
	OK      bool
	Error   msg.Msg
	Message msg.Msg // exec: the status line after the command
}

// Wire is r as the control socket carries it, with text translated by text.
func (r CtlAnswer) Wire(text func(msg.Msg) string) ctl.Response {
	return ctl.Response{OK: r.OK, Error: text(r.Error), Message: text(r.Message)}
}

// ControlHandler adapts the control socket to a running front end: each
// request is sent to the front end's Update loop (through send) as a
// CtlCall and the reply is awaited; text turns its messages into the UI's language.
func ControlHandler(send func(any), text func(msg.Msg) string) ctl.Handler {
	return func(req ctl.Request) ctl.Response {
		reply := make(chan CtlAnswer, 1)
		send(CtlCall{Req: req, Reply: reply})
		return (<-reply).Wire(text)
	}
}

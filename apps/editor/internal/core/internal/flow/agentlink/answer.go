package agentlink

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Answer is the answer to a request of the control socket. Its texts are messages; the
// adapter of the socket turns them into text with Wire.
type Answer struct {
	OK      bool
	Error   msg.Msg
	Message msg.Msg // what the request asked to be told; exec: the status line after the command
}

// Done is the answer to a request that was carried out, with what there is to tell.
func Done(message msg.Msg) Answer { return Answer{OK: true, Error: msg.S(""), Message: message} }

// Refused is the answer to a request that was not, with the reason.
func Refused(why msg.Msg) Answer { return Answer{OK: false, Error: why, Message: msg.S("")} }

// CantOpen refuses a request about the file at path, which cannot be shown.
func CantOpen(path string) Answer { return Refused(cantOpen(path)) }

func cantOpen(path string) msg.Msg { return msg.T(dict.Dict.ControlCantOpen).Add(path) }

// Wire is r as the control socket carries it.
func (r Answer) Wire() ctl.Response {
	return ctl.Response{OK: r.OK, Error: r.Error.String(), Message: r.Message.String()}
}

// ---- the ":" commands an agent may run ----

// Command is the ":" command that an agent wrote as line, with or without the ":". why is
// the reason it may not be run, zero when it may. unsaved says that the file shown has
// unsaved changes.
func Command(line string, unsaved bool) (c excmd.Command, why msg.Msg) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ":"))
	c = excmd.Parse(line)
	if line == "" {
		return c, msg.T(dict.Dict.ControlEmptyCmd)
	}
	forbidden := msg.Cat(":", c.Name, msg.T(dict.Dict.ControlNoAgent))
	needsArg := msg.Cat(":", c.Name, msg.T(dict.Dict.ControlNeedArg)) // it would stop at a picker, which only a person can answer
	switch c.Do {
	case excmd.Quit, excmd.SaveQuit, excmd.SaveAllQuit: // it would end the agent's own session
		return c, forbidden
	case excmd.Close, excmd.CloseAll, excmd.CloseOthers:
		if c.Force { // it throws away unsaved work
			return c, forbidden
		}
		if c.Do == excmd.Close && unsaved {
			return c, losesChanges(c)
		}
	case excmd.Reload:
		if unsaved {
			return c, losesChanges(c)
		}
	case excmd.Open, excmd.Theme, excmd.Grep, excmd.Replace:
		if c.Arg == "" {
			return c, needsArg
		}
	case excmd.PullRequest:
		if _, ok := c.Number(); !ok {
			return c, needsArg
		}
	case excmd.Symbols, excmd.AllSymbols, excmd.CodeAction:
		return c, needsArg
	case excmd.Unknown, excmd.GoToLine, excmd.Save, excmd.SaveAll, excmd.New, excmd.Format, excmd.Signature, excmd.CopyRel, excmd.CopyAbs, excmd.Shell,
		excmd.Preview, excmd.Split, excmd.Unsplit, excmd.Diff, excmd.RestartLSP, excmd.Trust, excmd.ReloadConfig, excmd.Tree:
		// as a person runs it, who is told of an unknown one too
	}
	return c, msg.S("")
}

// losesChanges refuses c, which would lose the changes of the file shown.
func losesChanges(c excmd.Command) msg.Msg {
	return msg.Cat(msg.T(dict.Dict.ControlUnsavedBefore), c.Name, msg.T(dict.Dict.ControlUnsavedAfter))
}

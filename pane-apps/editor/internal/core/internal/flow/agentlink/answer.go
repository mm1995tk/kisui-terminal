package agentlink

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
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
func Command(line string, unsaved bool) (w excmd.Written, why msg.Msg) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ":"))
	w = excmd.Parse(line)
	if line == "" {
		return w, msg.T(dict.Dict.ControlEmptyCmd)
	}
	switch bar(w.What, unsaved) {
	case allowed:
	case forbidden:
		return w, msg.Cat(":", w.Name, msg.T(dict.Dict.ControlNoAgent))
	case needsArg:
		return w, msg.Cat(":", w.Name, msg.T(dict.Dict.ControlNeedArg))
	case losesChanges:
		return w, msg.Cat(msg.T(dict.Dict.ControlUnsavedBefore), w.Name, msg.T(dict.Dict.ControlUnsavedAfter))
	}
	return w, msg.S("")
}

// barred is why an agent may not run a command.
type barred int

const (
	allowed      barred = iota // it may: as a person runs it, who is told of an unknown one too
	forbidden                  // it would end the agent's own session, or throw away unsaved work
	needsArg                   // it would stop at a picker, which only a person can answer
	losesChanges               // it would lose the changes of the file shown
)

// bar is what keeps an agent from running c.
func bar(c excmd.Command, unsaved bool) barred {
	when := func(yes bool, b barred) barred {
		if yes {
			return b
		}
		return allowed
	}
	switch c := c.(type) {
	case excmd.Leave:
		return forbidden
	case excmd.Files:
		return barFiles(c, unsaved)
	case excmd.Language:
		switch c.Do {
		case excmd.Symbols, excmd.AllSymbols, excmd.CodeAction:
			return needsArg
		case excmd.Format, excmd.Signature, excmd.RestartLSP:
		}
	case excmd.PullRequest:
		_, ok := c.Number()
		return when(!ok, needsArg)
	case excmd.Search:
		return when(c.Arg == "", needsArg)
	case excmd.Settings:
		return when(c.Do == excmd.Theme && c.Arg == "", needsArg)
	case excmd.Unknown, excmd.GoTo, excmd.Diff, excmd.Layout:
	}
	return allowed
}

func barFiles(c excmd.Files, unsaved bool) barred {
	switch c.Do {
	case excmd.Close, excmd.CloseAll, excmd.CloseOthers:
		if c.Force {
			return forbidden
		}
		if c.Do == excmd.Close && unsaved {
			return losesChanges
		}
	case excmd.Reload:
		if unsaved {
			return losesChanges
		}
	case excmd.Open:
		if c.Arg == "" {
			return needsArg
		}
	case excmd.Save, excmd.SaveAll, excmd.New, excmd.CopyRel, excmd.CopyAbs:
	}
	return allowed
}

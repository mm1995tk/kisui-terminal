package agentlink

import (
	"strconv"
	"strings"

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

// forbidden lists ":" commands that an agent may not run: quitting would end the agent's
// own session, and the "!" forms throw away unsaved work.
var forbidden = map[string]bool{
	"q": true, "quit": true, "qa": true, "quit-all": true,
	"q!": true, "quit!": true, "qa!": true, "quit-all!": true,
	"wq": true, "x": true, "write-quit": true, "x!": true, "wq!": true,
	"wqa": true, "xa": true, "write-quit-all": true,
	"bc!": true, "bclose!": true, "buffer-close!": true,
	"bca!": true, "bclose-all!": true, "buffer-close-all!": true,
	"bco!": true, "bclose-others!": true, "buffer-close-others!": true,
}

// needsHuman reports whether the command, written like this, would stop at a picker that
// only a person can answer.
func needsHuman(name, arg string) bool {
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

// Command is the ":" command that an agent wrote as line, without the ":", and its name.
// why is the reason it may not be run, zero when it may. unsaved says that the file shown
// has unsaved changes.
func Command(line string, unsaved bool) (command, name string, why msg.Msg) {
	command = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ":"))
	if command == "" {
		return command, "", msg.T(dict.Dict.ControlEmptyCmd)
	}
	name, arg, _ := strings.Cut(command, " ")
	if forbidden[name] {
		return command, name, msg.Cat(":", name, msg.T(dict.Dict.ControlNoAgent))
	}
	switch name {
	case "reload", "rl", "bc", "bclose", "buffer-close":
		if unsaved {
			return command, name, msg.Cat(msg.T(dict.Dict.ControlUnsavedBefore), name, msg.T(dict.Dict.ControlUnsavedAfter))
		}
	}
	if needsHuman(name, strings.TrimSpace(arg)) {
		return command, name, msg.Cat(":", name, msg.T(dict.Dict.ControlNeedArg))
	}
	return command, name, msg.S("")
}

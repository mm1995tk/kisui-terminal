package servertest

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

var errIdle = errors.New("no program runs in the terminals of servertest")

// idleTerminals は、何も動かさず、閉じるまで動いているように見えるターミナル。ペインの中のコマンドの役（Pane）は、
// テストがする。
func idleTerminals() *apphost.TerminalSpec {
	return &apphost.TerminalSpec{
		New:     func(apphost.TerminalHost) apphost.Terminals { return idle{} },
		Prepare: func() {},
	}
}

type idle struct{}

func (idle) Start(_ string, o apphost.TerminalOptions) (apphost.Terminal, error) {
	return idleTerminal{dir: o.Dir, cols: o.Cols, rows: o.Rows}, nil
}

func (idle) Adopt(string, apphost.TerminalHandover) (apphost.Terminal, error) { return nil, errIdle }
func (idle) Request(string, json.RawMessage) (any, error)                     { return nil, errIdle }
func (idle) Ack(json.RawMessage)                                              {}
func (idle) Wait()                                                            {}

type idleTerminal struct {
	dir        string
	cols, rows int
}

func (i idleTerminal) State() apphost.TerminalState {
	return apphost.TerminalState{Alive: true, PID: os.Getpid(), Cwd: i.dir, Title: "", Cols: i.cols, Rows: i.rows}
}

func (i idleTerminal) ReadCwd() (cwd string, now bool) { return i.dir, true }
func (idleTerminal) Busy() bool                        { return false }
func (idleTerminal) ReadScreen(int) (string, error)    { return "", errIdle }
func (idleTerminal) SendText(string) error             { return errIdle }
func (idleTerminal) SendKeys([]string) error           { return errIdle }
func (idleTerminal) End()                              {}
func (idleTerminal) Discard()                          {}
func (idleTerminal) Freeze(func(func())) error         { return errIdle }
func (idleTerminal) Resume()                           {}
func (idleTerminal) Release()                          {}
func (idleTerminal) Reap()                             {}

func (idleTerminal) Restart(apphost.TerminalOptions) (apphost.TerminalState, error) {
	return apphost.TerminalState{}, errIdle
}

func (i idleTerminal) Collect() apphost.TerminalHandover {
	return apphost.TerminalHandover{TerminalState: i.State(), PTY: nil, RingStart: 0, Ring: nil, Sent: 0, Acked: 0, Screen: nil}
}

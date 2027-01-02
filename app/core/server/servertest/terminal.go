package servertest

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/mm1995tk/kisui-terminal/app/core/apphost"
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

func (idle) Start(_ string, o apphost.TerminalOptions) (*apphost.Program, error) {
	return &apphost.Program{
		State: func() apphost.State {
			return apphost.State{Alive: true, PID: os.Getpid(), Title: "", Folder: o.Dir, Loses: apphost.LosesNothing}
		},
		ReadFolder: func() (string, bool) { return o.Dir, true },
		End:        func() {},
		Discard:    func() {},
		Screen:     nil, Input: nil, Restart: nil, Handover: nil,
	}, nil
}

func (idle) AskedShell(asked string) (string, error)                          { return asked, nil }
func (idle) RememberedShell(v string) string                                  { return v }
func (idle) Adopt(string, apphost.TerminalHandover) (*apphost.Program, error) { return nil, errIdle }
func (idle) Request(string, json.RawMessage) (any, error)                     { return nil, errIdle }
func (idle) Ack(json.RawMessage)                                              {}
func (idle) Wait()                                                            {}

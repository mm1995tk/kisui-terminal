package state

import (
	"context"
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
)

// The servers that agents talk to, adapted to a running front end: each request becomes an
// Event, which the front end's own way of handing it a message (send) delivers, and the
// answer is waited for.

// ControlHandler adapts the control socket to a running front end: each
// request is sent to the front end's Update loop (through send) as a
// CtlCall and the reply is awaited.
func ControlHandler(send func(any)) ctl.Handler {
	return func(req ctl.Request) ctl.Response {
		reply := make(chan agentlink.Answer, 1)
		send(event.CtlCall{Req: req, Reply: reply})
		return (<-reply).Wire()
	}
}

// IDEHandler adapts the MCP server to a running program: each call is
// delivered to the core as an IDECall through send (the program's own way of
// handing it a message: tea.Program.Send for the TUI) and the reply is
// awaited. Most calls are answered at once; OpenDiff is answered when the user
// decides. IDE integration does not depend on the UI, so it lives here.
func IDEHandler(send func(msg any)) ide.Handler {
	return func(ctx context.Context, tool string, args json.RawMessage) ([]ide.Content, error) {
		reply := make(chan ide.Reply, 1)
		send(event.IDECall{Tool: tool, Args: args, Reply: reply})
		select {
		case r := <-reply:
			return r.Content, r.Err
		case <-ctx.Done():
			send(event.IDECancel{Reply: reply})
			return nil, ctx.Err()
		}
	}
}

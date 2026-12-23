package core

import (
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/ctlserver"
)

// CtlServer is the control socket.
type CtlServer = ctlserver.Server

// ListenCtl opens the control socket at path, answering through h. text turns
// a message of the server's own into the UI's language.
func ListenCtl(path string, h ctl.Handler, text func(msg.Msg) string) (*CtlServer, error) {
	return ctlserver.Listen(path, h, text)
}

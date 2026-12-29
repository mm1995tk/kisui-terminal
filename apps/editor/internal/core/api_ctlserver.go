package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ctlserver"
)

// CtlServer is the control socket.
type CtlServer = ctlserver.Server

// ListenCtl opens the control socket at path, answering through h. text turns
// a message of the server's own into the UI's language.
func ListenCtl(path string, h CtlHandler, text func(msg.Msg) string) (*CtlServer, error) {
	return ctlserver.Listen(path, h, text)
}

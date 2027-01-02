package core

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ctlserver"
)

// CtlServer is the control socket.
type CtlServer = ctlserver.Server

// ListenCtl opens the control socket at path, answering through h.
func ListenCtl(path string, h CtlHandler) (*CtlServer, error) {
	return ctlserver.Listen(path, h)
}

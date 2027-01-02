package agentlink

import (
	"context"
	"encoding/json"
	"os"
	"strconv"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
)

// reach.go is how an agent finds the editor: the IDE server, and the environment that names
// it and the control socket.

// EnvKeys are the environment variables that point a Claude Code at the
// IDE server; a terminal started for a shell clears them.
func EnvKeys() []string {
	return []string{ide.EnvPort, ide.EnvEnable, ide.EnvForceTerminal}
}

// StartServer starts the IDE server for the workspace folder root with the tools
// of ide.Tools, answering through h.
func StartServer(root string, h func(ctx context.Context, tool string, args json.RawMessage) ([]ide.Content, error)) (*ide.Server, error) {
	return ide.Start(root, ide.Tools(), h)
}

// SetEnv makes a Claude Code started from this process connect to the IDE
// server on port.
func SetEnv(port int) {
	os.Setenv(ide.EnvPort, strconv.Itoa(port))
	os.Setenv(ide.EnvEnable, "true")
	os.Setenv(ide.EnvForceTerminal, "true")
}

// ReachEnv is the environment ("NAME=value") that lets the programs of a
// terminal beside the editor reach it: the IDE server and the control socket
// of this process, as far as it has them.
func ReachEnv() []string {
	var env []string
	for _, k := range append([]string{ctl.EnvSocket}, EnvKeys()...) {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

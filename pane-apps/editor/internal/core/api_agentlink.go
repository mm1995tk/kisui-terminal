package core

import (
	"context"
	"encoding/json"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
)

// CtlAnswer is the answer to a CtlCall.
type CtlAnswer = agentlink.Answer

// StartIDE starts the IDE server for the workspace folder root, answering through
// h.
func StartIDE(root string, h func(ctx context.Context, tool string, args json.RawMessage) ([]ide.Content, error)) (*ide.Server, error) {
	return agentlink.StartServer(root, h)
}

// IDEEnvKeys are the environment variables that point a Claude Code at the IDE
// server.
func IDEEnvKeys() []string { return agentlink.EnvKeys() }

// ReachEnv is the environment ("NAME=value") that lets the programs of a terminal
// beside the editor reach it.
func ReachEnv() []string { return agentlink.ReachEnv() }

// SetIDEEnv makes a Claude Code started from this process connect to the IDE
// server on port.
func SetIDEEnv(port int) { agentlink.SetEnv(port) }

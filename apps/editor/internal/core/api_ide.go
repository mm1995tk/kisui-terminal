package core

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/port/ide"

// The server Claude Code connects to, and what its tools answer with.
type (
	IDEServer  = ide.Server
	IDEContent = ide.Content
	IDETool    = ide.Tool
)

// IDEAuthHeader carries the token from the lock file.
const IDEAuthHeader = ide.AuthHeader

// IDEText returns a text block of an IDE tool result.
func IDEText(s string) IDEContent { return ide.Text(s) }

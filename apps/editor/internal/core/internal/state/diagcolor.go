package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
)

// DiagColor is the color of a diagnostic of severity sev.
func DiagColor(sev int) string {
	return theme.Color(lspdata.DiagStyle(lspdata.SeverityOf(sev)))
}

package editor

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"

// outside is what a State reaches outside itself. The rest of State is what the
// editor knows: values that say what is shown.
type outside struct {
	ui  Port         // the UI's side of what the editor cannot do itself (New)
	lsp *lsp.Manager // the language servers
	ide ideLink      // the Claude Code IDE integration (idecall.go)
	app FieldHost    // the App a field is in; nil = not a field (field.go)
}

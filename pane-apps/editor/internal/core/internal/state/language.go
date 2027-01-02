package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/langserver"
)

// language is the language servers with what follows from their answers.
func (a *State) language() langserver.Language {
	return langserver.NewLanguage(
		&a.lang, &a.desk, a.files(), a.disk(), a.completions(), a.pal, &a.status, a.edits(), a.hoverCopies(),
		a.webPages(),
	)
}

// hoverCopies is what copies from the hover popup.
func (a *State) hoverCopies() langserver.HoverCopies {
	return langserver.NewHoverCopies(a.Copies(), a.out.ui, &a.status)
}

// completions is what puts an accepted candidate into the text.
func (a *State) completions() ops.Completions {
	return ops.NewCompletions(&a.desk, &a.editKeys, &a.snip)
}

// completion asks what can be typed at the cursor of t: the language server, or for a
// field the App it is in.
func (a *State) completion(t *desk.Tab) []event.Effect {
	if a.embedded != nil && t.IsText() {
		a.Field().Ask(true)
		return nil
	}
	return a.language().Did(a.lang.Completion(&a.desk, t))
}

// languageOperations is the operations that ask the language servers.
var languageOperations = operations{
	"hover":                   func(a *State) []event.Effect { return a.language().Did(a.lang.Hover(&a.desk, a.desk.Cur())) },
	"goto_definition":         func(a *State) []event.Effect { return a.language().Did(a.lang.Definition(&a.desk, a.desk.Cur())) },
	"goto_reference":          func(a *State) []event.Effect { return a.language().Did(a.lang.References(&a.desk, a.desk.Cur())) },
	"rename_symbol":           func(a *State) []event.Effect { return a.language().Rename(a.desk.Editable()) },
	"code_action":             func(a *State) []event.Effect { return a.language().CodeAction() },
	"symbol_picker":           func(a *State) []event.Effect { return a.language().Did(a.lang.DocumentSymbols(&a.desk, a.desk.Cur())) },
	"workspace_symbol_picker": func(a *State) []event.Effect { return a.language().WorkspaceSymbols() },
	"diagnostics_picker":      func(a *State) []event.Effect { return a.language().Did(a.lang.ListDiagnostics()) },
}

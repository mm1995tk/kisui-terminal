package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
)

// The values of the language servers that appear in the state the UIs read.
type (
	CompletionItem = lspdata.CompletionItem
	SignatureHelp  = lspdata.SignatureHelp
	// Severity is how serious a diagnostic is.
	Severity = lspdata.Severity
)

// SeverityError is the most serious Severity.
const SeverityError = lspdata.SeverityError

// DiagStyle is the name of the color of a diagnostic of severity sev.
func DiagStyle(sev Severity) Style { return lspdata.DiagStyle(sev) }

// SymbolKindName is the name of an LSP SymbolKind, as a message.
func SymbolKindName(kind int) msg.Msg { return lspdata.SymbolKindName(kind) }

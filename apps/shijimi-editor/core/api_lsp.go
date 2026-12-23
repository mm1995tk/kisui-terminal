package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
)

// The values of the language servers that appear in the state the UIs read.
type (
	Diagnostic     = lsp.Diagnostic
	CompletionItem = lsp.CompletionItem
	SignatureHelp  = lsp.SignatureHelp
)

// SymbolKindName is the name of an LSP SymbolKind, as a message.
func SymbolKindName(kind int) msg.Msg { return lsp.SymbolKindName(kind) }

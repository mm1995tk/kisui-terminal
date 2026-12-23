package core

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// The values of the language servers that appear in the state the UIs read.
type (
	Diagnostic     = lspdata.Diagnostic
	CompletionItem = lspdata.CompletionItem
	SignatureHelp  = lspdata.SignatureHelp
)

// SymbolKindName is the name of an LSP SymbolKind, as a message.
func SymbolKindName(kind int) msg.Msg { return lspdata.SymbolKindName(kind) }

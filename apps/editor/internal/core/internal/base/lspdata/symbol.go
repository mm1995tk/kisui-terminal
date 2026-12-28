package lspdata

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"

// Symbol is one entry of a document or workspace symbol list. Range is the
// part to jump to (the name, for a document symbol).
type Symbol struct {
	Name      string
	Kind      int
	Container string
	URI       string
	Range     Range
}

var symbolKinds = [...]string{
	1: "sym.file", 2: "sym.module", 3: "sym.namespace", 4: "sym.package", 5: "sym.class",
	6: "sym.method", 7: "sym.property", 8: "sym.field", 9: "sym.constructor", 10: "sym.enum",
	11: "sym.interface", 12: "sym.function", 13: "sym.variable", 14: "sym.constant", 15: "sym.string",
	16: "sym.number", 17: "sym.boolean", 18: "sym.array", 19: "sym.object", 20: "sym.key",
	21: "sym.null", 22: "sym.enummember", 23: "sym.struct", 24: "sym.event", 25: "sym.operator", 26: "sym.typeparam",
}

// SymbolKindName is the name of an LSP SymbolKind, as a message.
func SymbolKindName(kind int) msg.Msg {
	if kind > 0 && kind < len(symbolKinds) {
		return msg.T(symbolKinds[kind])
	}
	return msg.T("sym.other")
}

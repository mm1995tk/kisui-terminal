package lspdata

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Symbol is one entry of a document or workspace symbol list. Range is the
// part to jump to (the name, for a document symbol).
type Symbol struct {
	Name      string
	Kind      int
	Container string
	URI       string
	Range     Range
}

var symbolKinds = [...]dict.Sentence{
	1: dict.Dict.SymbolFile, 2: dict.Dict.SymbolModule, 3: dict.Dict.SymbolNamespace, 4: dict.Dict.SymbolPackage, 5: dict.Dict.SymbolClass,
	6: dict.Dict.SymbolMethod, 7: dict.Dict.SymbolProperty, 8: dict.Dict.SymbolField, 9: dict.Dict.SymbolConstructor, 10: dict.Dict.SymbolEnum,
	11: dict.Dict.SymbolInterface, 12: dict.Dict.SymbolFunction, 13: dict.Dict.SymbolVariable, 14: dict.Dict.SymbolConstant, 15: dict.Dict.SymbolString,
	16: dict.Dict.SymbolNumber, 17: dict.Dict.SymbolBoolean, 18: dict.Dict.SymbolArray, 19: dict.Dict.SymbolObject, 20: dict.Dict.SymbolKey,
	21: dict.Dict.SymbolNull, 22: dict.Dict.SymbolEnumMember, 23: dict.Dict.SymbolStruct, 24: dict.Dict.SymbolEvent, 25: dict.Dict.SymbolOperator, 26: dict.Dict.SymbolTypeParam,
}

// SymbolKindName is the name of an LSP SymbolKind, as a message.
func SymbolKindName(kind int) msg.Msg {
	if kind > 0 && kind < len(symbolKinds) {
		return msg.T(symbolKinds[kind])
	}
	return msg.T(dict.Dict.SymbolOther)
}

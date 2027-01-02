package dict

// This file has the strings about what the language servers know: diagnostics, completion,
// hover, signatures and symbols.

import "fmt"

func (d Dict) SeverityError() string {
	return d.pick({
		ja: "エラー",
		en: "Error",
	})
}

func (d Dict) SeverityHint() string {
	return d.pick({
		ja: "ヒント",
		en: "Hint",
	})
}

func (d Dict) SeverityInfo() string {
	return d.pick({
		ja: "情報",
		en: "Info",
	})
}

func (d Dict) SeverityWarning() string {
	return d.pick({
		ja: "警告",
		en: "Warning",
	})
}

func (d Dict) HoverKeys() string              { return d.pick(same("tab:next  y:copy  ^D/^U:scroll  z:zoom")) }
func (d Dict) HoverSectionDiagnostic() string { return d.pick(same("Diagnostic")) }
func (d Dict) HoverSectionSignature() string  { return d.pick(same("Signature")) }
func (d Dict) HoverSectionDoc() string        { return d.pick(same("Doc")) }
func (d Dict) HoverSeverityError() string     { return d.pick(same("error")) }
func (d Dict) HoverSeverityWarning() string   { return d.pick(same("warning")) }
func (d Dict) HoverSeverityInfo() string      { return d.pick(same("info")) }
func (d Dict) HoverSeverityHint() string      { return d.pick(same("hint")) }

func (d Dict) LSPExited() string {
	return d.pick({
		ja: "サーバーが終了しました",
		en: "The server exited",
	})
}

func (d Dict) LSPInitFail(name string, err error) string {
	return d.pick({
		ja: fmt.Sprintf("%s の初期化に失敗: %s", name, err),
		en: fmt.Sprintf("Failed to initialize %s: %s", name, err),
	})
}

func (d Dict) LSPNoCommand(name string) string {
	return d.pick({
		ja: fmt.Sprintf("%s: command が設定されていません", name),
		en: fmt.Sprintf("%s: command is not set", name),
	})
}

func (d Dict) LSPApplied(files, n int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 個のファイルで %d 箇所を変更しました（未保存）", files, n),
		en: fmt.Sprintf("Updated %d files (%d places, unsaved)", files, n),
	})
}

func (d Dict) LSPCodeActions() string { return d.pick(same("Code actions")) }
func (d Dict) LSPDefinition() string  { return d.pick(same("Definition")) }

func (d Dict) LSPNoActions() string {
	return d.pick({
		ja: "ここで使えるコードアクションはありません",
		en: "No code actions are available here",
	})
}

func (d Dict) LSPNoConfig(name string) string {
	return d.pick({
		ja: fmt.Sprintf("言語サーバー %q の設定がありません", name),
		en: fmt.Sprintf("No configuration for the language server %q", name),
	})
}

func (d Dict) LSPNoDiagnostics() string {
	return d.pick({
		ja: "診断はありません",
		en: "No diagnostics",
	})
}

func (d Dict) LSPNoDiagnosticsInFile() string {
	return d.pick({
		ja: "このファイルに診断はありません",
		en: "No diagnostics in this file",
	})
}

func (d Dict) LSPNoEdit() string {
	return d.pick({
		ja: "このコードアクションには変更がありません",
		en: "This code action makes no changes",
	})
}

func (d Dict) LSPNoServer() string {
	return d.pick({
		ja: "この言語の言語サーバーは設定されていません",
		en: "No language server is configured for this language",
	})
}

func (d Dict) LSPNotFound(what fmt.Stringer) string {
	return d.pick({
		ja: fmt.Sprintf("%sが見つかりません", what),
		en: fmt.Sprintf("%s not found", what),
	})
}

func (d Dict) LSPReferences() string { return d.pick(same("References")) }

func (d Dict) LSPUnsupported(capability string) string {
	return d.pick({
		ja: fmt.Sprintf("言語サーバーが %s に対応していないか、起動中です", capability),
		en: fmt.Sprintf("The language server does not support %s, or is still starting", capability),
	})
}

func (d Dict) SignatureNone() string {
	return d.pick({
		ja: "シグネチャ情報はありません",
		en: "No signature information",
	})
}

func (d Dict) SymbolArray() string {
	return d.pick({
		ja: "配列",
		en: "Array",
	})
}

func (d Dict) SymbolBoolean() string {
	return d.pick({
		ja: "真偽値",
		en: "Boolean",
	})
}

func (d Dict) SymbolClass() string {
	return d.pick({
		ja: "クラス",
		en: "Class",
	})
}

func (d Dict) SymbolConstant() string {
	return d.pick({
		ja: "定数",
		en: "Constant",
	})
}

func (d Dict) SymbolConstructor() string {
	return d.pick({
		ja: "コンストラクタ",
		en: "Constructor",
	})
}

func (d Dict) SymbolEnum() string {
	return d.pick({
		ja: "列挙型",
		en: "Enum",
	})
}

func (d Dict) SymbolEnumMember() string {
	return d.pick({
		ja: "列挙値",
		en: "Enum member",
	})
}

func (d Dict) SymbolEvent() string {
	return d.pick({
		ja: "イベント",
		en: "Event",
	})
}

func (d Dict) SymbolField() string {
	return d.pick({
		ja: "フィールド",
		en: "Field",
	})
}

func (d Dict) SymbolFile() string {
	return d.pick({
		ja: "ファイル",
		en: "File",
	})
}

func (d Dict) SymbolFunction() string {
	return d.pick({
		ja: "関数",
		en: "Function",
	})
}

func (d Dict) SymbolInterface() string {
	return d.pick({
		ja: "インターフェース",
		en: "Interface",
	})
}

func (d Dict) SymbolKey() string {
	return d.pick({
		ja: "キー",
		en: "Key",
	})
}

func (d Dict) SymbolMethod() string {
	return d.pick({
		ja: "メソッド",
		en: "Method",
	})
}

func (d Dict) SymbolModule() string {
	return d.pick({
		ja: "モジュール",
		en: "Module",
	})
}

func (d Dict) SymbolNamespace() string {
	return d.pick({
		ja: "名前空間",
		en: "Namespace",
	})
}

func (d Dict) SymbolNull() string { return d.pick(same("null")) }

func (d Dict) SymbolNumber() string {
	return d.pick({
		ja: "数値",
		en: "Number",
	})
}

func (d Dict) SymbolObject() string {
	return d.pick({
		ja: "オブジェクト",
		en: "Object",
	})
}

func (d Dict) SymbolOperator() string {
	return d.pick({
		ja: "演算子",
		en: "Operator",
	})
}

func (d Dict) SymbolOther() string {
	return d.pick({
		ja: "その他",
		en: "Other",
	})
}

func (d Dict) SymbolPackage() string {
	return d.pick({
		ja: "パッケージ",
		en: "Package",
	})
}

func (d Dict) SymbolProperty() string {
	return d.pick({
		ja: "プロパティ",
		en: "Property",
	})
}

func (d Dict) SymbolString() string {
	return d.pick({
		ja: "文字列",
		en: "String",
	})
}

func (d Dict) SymbolStruct() string {
	return d.pick({
		ja: "構造体",
		en: "Struct",
	})
}

func (d Dict) SymbolTypeParam() string {
	return d.pick({
		ja: "型引数",
		en: "Type parameter",
	})
}

func (d Dict) SymbolVariable() string {
	return d.pick({
		ja: "変数",
		en: "Variable",
	})
}

func (d Dict) SymbolsLine(line string) string {
	return d.pick({
		ja: fmt.Sprintf("%s行目", line),
		en: fmt.Sprintf("line %s", line),
	})
}

func (d Dict) SymbolsNone() string {
	return d.pick({
		ja: "シンボルがありません",
		en: "No symbols",
	})
}

func (d Dict) SymbolsTitle() string { return d.pick(same("Symbols")) }

func (d Dict) SymbolsWorkspaceUnsupported() string {
	return d.pick({
		ja: "言語サーバーが workspaceSymbolProvider に対応していないか、起動中です",
		en: "The language server does not support workspaceSymbolProvider, or is still starting",
	})
}

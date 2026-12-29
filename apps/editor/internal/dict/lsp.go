package dict

// lsp is the strings about what the language servers know: diagnostics, completion,
// hover, signatures and symbols.
var lsp = table{
	"diag.error": {
		ja: "エラー",
		en: "Error",
	},
	"diag.hint": {
		ja: "ヒント",
		en: "Hint",
	},
	"diag.info": {
		ja: "情報",
		en: "Info",
	},
	"diag.warning": {
		ja: "警告",
		en: "Warning",
	},
	"hover.keys":           same("tab:next  y:copy  ^D/^U:scroll  z:zoom"),
	"hover.sec.diagnostic": same("Diagnostic"),
	"hover.sec.signature":  same("Signature"),
	"hover.sec.doc":        same("Doc"),
	"hover.sev.error":      same("error"),
	"hover.sev.warning":    same("warning"),
	"hover.sev.info":       same("info"),
	"hover.sev.hint":       same("hint"),
	"lsp.exited": {
		ja: "サーバーが終了しました",
		en: "The server exited",
	},
	"lsp.initfail": {
		ja: "%s の初期化に失敗: %s",
		en: "Failed to initialize %s: %s",
	},
	"lsp.nocommand": {
		ja: "%s: command が設定されていません",
		en: "%s: command is not set",
	},
	"lspui.applied": {
		ja: "%d 個のファイルで %d 箇所を変更しました（未保存）",
		en: "Updated %d files (%d places, unsaved)",
	},
	"lspui.codeactions": same("Code actions"),
	"lspui.definition":  same("Definition"),
	"lspui.noactions": {
		ja: "ここで使えるコードアクションはありません",
		en: "No code actions are available here",
	},
	"lspui.noconfig": {
		ja: "言語サーバー %q の設定がありません",
		en: "No configuration for the language server %q",
	},
	"lspui.nodiag": {
		ja: "診断はありません",
		en: "No diagnostics",
	},
	"lspui.nodiagfile": {
		ja: "このファイルに診断はありません",
		en: "No diagnostics in this file",
	},
	"lspui.noedit": {
		ja: "このコードアクションには変更がありません",
		en: "This code action makes no changes",
	},
	"lspui.noserver": {
		ja: "この言語の言語サーバーは設定されていません",
		en: "No language server is configured for this language",
	},
	"lspui.notfound": {
		ja: "%sが見つかりません",
		en: "%s not found",
	},
	"lspui.references": same("References"),
	"lspui.unsupported": {
		ja: "言語サーバーが %s に対応していないか、起動中です",
		en: "The language server does not support %s, or is still starting",
	},
	"sig.none": {
		ja: "シグネチャ情報はありません",
		en: "No signature information",
	},
	"sym.array": {
		ja: "配列",
		en: "Array",
	},
	"sym.boolean": {
		ja: "真偽値",
		en: "Boolean",
	},
	"sym.class": {
		ja: "クラス",
		en: "Class",
	},
	"sym.constant": {
		ja: "定数",
		en: "Constant",
	},
	"sym.constructor": {
		ja: "コンストラクタ",
		en: "Constructor",
	},
	"sym.enum": {
		ja: "列挙型",
		en: "Enum",
	},
	"sym.enummember": {
		ja: "列挙値",
		en: "Enum member",
	},
	"sym.event": {
		ja: "イベント",
		en: "Event",
	},
	"sym.field": {
		ja: "フィールド",
		en: "Field",
	},
	"sym.file": {
		ja: "ファイル",
		en: "File",
	},
	"sym.function": {
		ja: "関数",
		en: "Function",
	},
	"sym.interface": {
		ja: "インターフェース",
		en: "Interface",
	},
	"sym.key": {
		ja: "キー",
		en: "Key",
	},
	"sym.method": {
		ja: "メソッド",
		en: "Method",
	},
	"sym.module": {
		ja: "モジュール",
		en: "Module",
	},
	"sym.namespace": {
		ja: "名前空間",
		en: "Namespace",
	},
	"sym.null": same("null"),
	"sym.number": {
		ja: "数値",
		en: "Number",
	},
	"sym.object": {
		ja: "オブジェクト",
		en: "Object",
	},
	"sym.operator": {
		ja: "演算子",
		en: "Operator",
	},
	"sym.other": {
		ja: "その他",
		en: "Other",
	},
	"sym.package": {
		ja: "パッケージ",
		en: "Package",
	},
	"sym.property": {
		ja: "プロパティ",
		en: "Property",
	},
	"sym.string": {
		ja: "文字列",
		en: "String",
	},
	"sym.struct": {
		ja: "構造体",
		en: "Struct",
	},
	"sym.typeparam": {
		ja: "型引数",
		en: "Type parameter",
	},
	"sym.variable": {
		ja: "変数",
		en: "Variable",
	},
	"symui.line": {
		ja: "%s行目",
		en: "line %s",
	},
	"symui.none": {
		ja: "シンボルがありません",
		en: "No symbols",
	},
	"symui.title": same("Symbols"),
	"symui.wsunsupported": {
		ja: "言語サーバーが workspaceSymbolProvider に対応していないか、起動中です",
		en: "The language server does not support workspaceSymbolProvider, or is still starting",
	},
}

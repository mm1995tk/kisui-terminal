package dict

// config is the strings about the settings, and the mistakes in a configuration file
// (internal/core/internal/base/config/validate.go).
var config = table{
	"config.err.head": {
		ja: "設定に間違いが %d 件あるため、shijimi-editor を起動しませんでした。直してからもう一度起動してください。",
		en: "The configuration has %d error(s), so shijimi-editor did not start. Fix them and start it again:",
	},
	"config.err.more": {
		ja: "（ほか %d 件）",
		en: " (and %d more)",
	},
	"config.err.reload": {
		ja: "設定を再読み込みしませんでした。今の設定のままです: %s",
		en: "Config not reloaded, the current settings are kept: %s",
	},
	"config.err.syntax": {
		ja: "TOML の書き方が間違っています: %s",
		en: "invalid TOML: %s",
	},
	"config.err.read": {
		ja: "ファイルを読めません: %s",
		en: "cannot read the file: %s",
	},
	"config.warn.unknown": {
		ja: "知らない項目なので無視しました（新しい版の shijimi-editor 用かもしれません。この版は読みません）",
		en: "unknown key, ignored (it may be for a newer shijimi-editor; this version does not read it)",
	},
	"config.warn.ignored": {
		ja: "無視しました: %s",
		en: "Ignored: %s",
	},
	"config.err.useronly": {
		ja: "は自分のフォルダの設定だけで読みます。プロジェクトの設定には書けません",
		en: "is read only from the user's own configuration directory, not from a project",
	},
	"config.err.required": {
		ja: "%s は必須です",
		en: "%s is required",
	},
	"config.err.type": {
		ja: "%s で書いてください（今は %s です）",
		en: "must be %s, but it is %s",
	},
	"config.err.oneof": {
		ja: "値が正しくないか、この版の shijimi-editor では使えない値です。次のどれかで書いてください: %s",
		en: "is not valid, or this version of shijimi-editor cannot use it. It must be one of: %s",
	},
	"config.err.positive": {
		ja: "0 より大きい数で書いてください",
		en: "must be greater than 0",
	},
	"config.type.string": {
		ja: "文字列",
		en: "a string",
	},
	"config.type.bool": {
		ja: "true か false",
		en: "true or false",
	},
	"config.type.int": {
		ja: "整数",
		en: "an integer",
	},
	"config.type.float": {
		ja: "小数",
		en: "a float",
	},
	"config.type.strings": {
		ja: "文字列の配列",
		en: "an array of strings",
	},
	"config.type.stringmap": {
		ja: "文字列だけの表",
		en: "a table of strings",
	},
	"config.type.table": {
		ja: "表（テーブル）",
		en: "a table",
	},
	"config.type.tables": {
		ja: "表の配列",
		en: "an array of tables",
	},
	"config.type.array": {
		ja: "配列",
		en: "an array",
	},
	"config.type.stringortable": {
		ja: "文字列か表",
		en: "a string or a table",
	},
	"config.type.datetime": {
		ja: "日時",
		en: "a date-time",
	},
	"config.type.null": same("null"),
}

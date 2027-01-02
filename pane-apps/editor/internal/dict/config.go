package dict

// This file has the strings about the settings, and the mistakes in a configuration file
// (internal/core/internal/settings/problem.go).

import "fmt"

func (d Dict) ConfigErrorHead(n int) string {
	return d.pick({
		ja: fmt.Sprintf("設定に間違いが %d 件あるため、shijimi-editor を起動しませんでした。直してからもう一度起動してください。", n),
		en: fmt.Sprintf("The configuration has %d error(s), so shijimi-editor did not start. Fix them and start it again:", n),
	})
}

func (d Dict) ConfigErrorMore(n int) string {
	return d.pick({
		ja: fmt.Sprintf("（ほか %d 件）", n),
		en: fmt.Sprintf(" (and %d more)", n),
	})
}

func (d Dict) ConfigErrorReload(problem fmt.Stringer) string {
	return d.pick({
		ja: fmt.Sprintf("設定を再読み込みしませんでした。今の設定のままです: %s", problem),
		en: fmt.Sprintf("Config not reloaded, the current settings are kept: %s", problem),
	})
}

func (d Dict) ConfigErrorSyntax(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("TOML の書き方が間違っています: %s", reason),
		en: fmt.Sprintf("invalid TOML: %s", reason),
	})
}

func (d Dict) ConfigErrorRead(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("ファイルを読めません: %s", reason),
		en: fmt.Sprintf("cannot read the file: %s", reason),
	})
}

func (d Dict) ConfigWarningUnknown() string {
	return d.pick({
		ja: "知らない項目なので無視しました（新しい版の shijimi-editor 用かもしれません。この版は読みません）",
		en: "unknown key, ignored (it may be for a newer shijimi-editor; this version does not read it)",
	})
}

func (d Dict) ConfigWarningIgnored(problem fmt.Stringer) string {
	return d.pick({
		ja: fmt.Sprintf("無視しました: %s", problem),
		en: fmt.Sprintf("Ignored: %s", problem),
	})
}

func (d Dict) ConfigErrorUserOnly() string {
	return d.pick({
		ja: "は自分のフォルダの設定だけで読みます。プロジェクトの設定には書けません",
		en: "is read only from the user's own configuration directory, not from a project",
	})
}

func (d Dict) ConfigErrorRequired(key string) string {
	return d.pick({
		ja: fmt.Sprintf("%s は必須です", key),
		en: fmt.Sprintf("%s is required", key),
	})
}

func (d Dict) ConfigErrorType(want, got fmt.Stringer) string {
	return d.pick({
		ja: fmt.Sprintf("%s で書いてください（今は %s です）", want, got),
		en: fmt.Sprintf("must be %s, but it is %s", want, got),
	})
}

func (d Dict) ConfigErrorOneOf(values string) string {
	return d.pick({
		ja: fmt.Sprintf("値が正しくないか、この版の shijimi-editor では使えない値です。次のどれかで書いてください: %s", values),
		en: fmt.Sprintf("is not valid, or this version of shijimi-editor cannot use it. It must be one of: %s", values),
	})
}

func (d Dict) ConfigErrorPositive() string {
	return d.pick({
		ja: "0 より大きい数で書いてください",
		en: "must be greater than 0",
	})
}

func (d Dict) ConfigErrorBetween(least, most int) string {
	return d.pick({
		ja: fmt.Sprintf("%d から %d までの数で書いてください", least, most),
		en: fmt.Sprintf("must be from %d to %d", least, most),
	})
}

func (d Dict) ConfigTypeString() string {
	return d.pick({
		ja: "文字列",
		en: "a string",
	})
}

func (d Dict) ConfigTypeBool() string {
	return d.pick({
		ja: "true か false",
		en: "true or false",
	})
}

func (d Dict) ConfigTypeInt() string {
	return d.pick({
		ja: "整数",
		en: "an integer",
	})
}

func (d Dict) ConfigTypeFloat() string {
	return d.pick({
		ja: "小数",
		en: "a float",
	})
}

func (d Dict) ConfigTypeStrings() string {
	return d.pick({
		ja: "文字列の配列",
		en: "an array of strings",
	})
}

func (d Dict) ConfigTypeStringMap() string {
	return d.pick({
		ja: "文字列だけの表",
		en: "a table of strings",
	})
}

func (d Dict) ConfigTypeTable() string {
	return d.pick({
		ja: "表（テーブル）",
		en: "a table",
	})
}

func (d Dict) ConfigTypeTables() string {
	return d.pick({
		ja: "表の配列",
		en: "an array of tables",
	})
}

func (d Dict) ConfigTypeArray() string {
	return d.pick({
		ja: "配列",
		en: "an array",
	})
}

func (d Dict) ConfigTypeStringOrTable() string {
	return d.pick({
		ja: "文字列か表",
		en: "a string or a table",
	})
}

func (d Dict) ConfigTypeDateTime() string {
	return d.pick({
		ja: "日時",
		en: "a date-time",
	})
}

func (d Dict) ConfigTypeNull() string { return d.pick(same("null")) }

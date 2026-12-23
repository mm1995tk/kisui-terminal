package i18n

// This file has the strings about mistakes in config.toml.

import "fmt"

func (d Dictionary) ConfigErrHead(count int) string {
	return d.pick({
		ja: fmt.Sprintf("設定に間違いが %d 件あるため、kisui を起動しませんでした。直してからもう一度起動してください。", count),
		en: fmt.Sprintf("The configuration has %d error(s), so kisui did not start. Fix them and start it again:", count),
	})
}

func (d Dictionary) ConfigErrRead(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("ファイルを読めません: %s", reason),
		en: fmt.Sprintf("cannot read the file: %s", reason),
	})
}

func (d Dictionary) ConfigErrSyntax(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("TOML の書き方が間違っています: %s", reason),
		en: fmt.Sprintf("invalid TOML: %s", reason),
	})
}

func (d Dictionary) ConfigErrInt() string {
	return d.pick({
		ja: "整数で書いてください",
		en: "must be an integer",
	})
}

func (d Dictionary) ConfigErrString() string {
	return d.pick({
		ja: "文字列で書いてください",
		en: "must be a string",
	})
}

func (d Dictionary) ConfigErrTable() string {
	return d.pick({
		ja: "テーブルで書いてください",
		en: "must be a table",
	})
}

func (d Dictionary) ConfigErrNonNegative() string {
	return d.pick({
		ja: "0 以上で書いてください",
		en: "must be 0 or more",
	})
}

func (d Dictionary) ConfigErrAbsPath() string {
	return d.pick({
		ja: "絶対パスか、~ で始めて書いてください",
		en: "must be an absolute path, or start with ~",
	})
}

func (d Dictionary) ConfigErrNotDir(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("%s というフォルダはありません", dir),
		en: fmt.Sprintf("%s is not a folder that exists", dir),
	})
}

func (d Dictionary) ConfigErrOneOf(values string) string {
	return d.pick({
		ja: fmt.Sprintf("値が正しくないか、この版の kisui では使えない値です。次のどれかで書いてください: %s", values),
		en: fmt.Sprintf("is not valid, or this version of kisui cannot use it. It must be one of: %s", values),
	})
}

func (d Dictionary) ConfigErrBool() string {
	return d.pick({
		ja: "true か false で書いてください",
		en: "must be true or false",
	})
}

func (d Dictionary) ConfigErrTables() string {
	return d.pick({
		ja: "テーブルの配列で書いてください",
		en: "must be an array of tables",
	})
}

func (d Dictionary) ConfigErrRequired() string {
	return d.pick({
		ja: "省けません",
		en: "is required",
	})
}

func (d Dictionary) ConfigErrControl() string {
	return d.pick({
		ja: "制御文字は使えません",
		en: "must not have a control character",
	})
}

func (d Dictionary) ConfigErrTooLong(limit int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 文字までで書いてください", limit),
		en: fmt.Sprintf("must be %d characters or fewer", limit),
	})
}

func (d Dictionary) ConfigErrPort() string {
	return d.pick({
		ja: "1 から 65535 までで書いてください",
		en: "must be from 1 to 65535",
	})
}

func (d Dictionary) ConfigErrDupName(name string) string {
	return d.pick({
		ja: fmt.Sprintf("%q という名前は、前の接続が使っています", name),
		en: fmt.Sprintf("the name %q is used by an earlier connection", name),
	})
}

func (d Dictionary) ConfigErrDupVariant(name string) string {
	return d.pick({
		ja: fmt.Sprintf("%q という名前は、この接続の前の変種が使っています", name),
		en: fmt.Sprintf("the name %q is used by an earlier variant of this connection", name),
	})
}

func (d Dictionary) ConfigErrPassword() string {
	return d.pick({
		ja: "パスワードは設定に書きません。このキーを消し、パスワードはキーチェーン（macOS）か ~/.pgpass・~/.my.cnf に置くか、聞かれたときに入力してください",
		en: "a password is not written in the settings. Remove this key, and put the password in the keychain (macOS), in ~/.pgpass or ~/.my.cnf, or type it when asked",
	})
}

func (d Dictionary) ConfigErrUnknownVariant(keys string) string {
	return d.pick({
		ja: fmt.Sprintf("変種のキーではありません。使えるキー: %s", keys),
		en: fmt.Sprintf("is not a key of a variant. The keys are: %s", keys),
	})
}

func (d Dictionary) ConfigErrNoSlash() string {
	return d.pick({
		ja: "/ を入れられません",
		en: "must not have a /",
	})
}

func (d Dictionary) ConfigErrUnknown(keys string) string {
	return d.pick({
		ja: fmt.Sprintf("接続のキーではありません。使えるキー: %s", keys),
		en: fmt.Sprintf("is not a key of a connection. The keys are: %s", keys),
	})
}

func (d Dictionary) ConfigErrUnknownPermission(keys string) string {
	return d.pick({
		ja: fmt.Sprintf("権限のキーではありません。使えるキー: %s", keys),
		en: fmt.Sprintf("is not a key of a permission. The keys are: %s", keys),
	})
}

func (d Dictionary) ConfigErrNoPermission(name string) string {
	return d.pick({
		ja: fmt.Sprintf("[db.permissions] に %q という名前の権限がありません", name),
		en: fmt.Sprintf("no permission is named %q in [db.permissions]", name),
	})
}

func (d Dictionary) ConfigErrBrokenPermission(name string) string {
	return d.pick({
		ja: fmt.Sprintf("権限 %q に間違いがあるので（別に出しています）、使えません", name),
		en: fmt.Sprintf("the permission %q has a mistake (reported apart), so it cannot be used", name),
	})
}

func (d Dictionary) ConfigErrElevateSelf(name string) string {
	return d.pick({
		ja: fmt.Sprintf("この権限自身（%q）を指しています。強めた間に使う、別の権限の名前を書いてください", name),
		en: fmt.Sprintf("names the permission itself (%q). Name the stronger permission to use for a while", name),
	})
}

func (d Dictionary) ConfigErrElevatePair(key string) string {
	return d.pick({
		ja: fmt.Sprintf("%s と一緒に書いてください（elevate-to と elevate-max は 2 つで 1 組です）", key),
		en: fmt.Sprintf("is required with %s: elevate-to and elevate-max are written together", key),
	})
}

func (d Dictionary) ConfigErrDuration() string {
	return d.pick({
		ja: "0 より長い時間を h・m・s で書いてください（\"30m\"・\"1h\"・\"1h30m\"）",
		en: "must be a length of time more than zero, written with h, m and s: \"30m\", \"1h\", \"1h30m\"",
	})
}

func (d Dictionary) ConfigErrTLSSocket(values string) string {
	return d.pick({
		ja: fmt.Sprintf("Unix ソケット（/ で始まる host）では TLS を使わないので、次のどれかで書いてください: %s", values),
		en: fmt.Sprintf("a Unix socket (a host that starts with /) carries no TLS, so this must be one of: %s", values),
	})
}

func (d Dictionary) ConfigErrTLSCA(mode string) string {
	return d.pick({
		ja: fmt.Sprintf("証明書を確かめるときにだけ使います。tls = \"%s\" と一緒に書いてください", mode),
		en: fmt.Sprintf("is only used to check the certificate: write it with tls = \"%s\"", mode),
	})
}

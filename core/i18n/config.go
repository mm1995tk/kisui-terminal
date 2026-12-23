package i18n

// This file has the strings about mistakes in config.toml.

import "fmt"

// ConfigErrHead is the line above the mistakes (ConfigErrRead and the others
// below) that keep "kisui serve" from starting: on its stderr, which "kisui
// attach" passes on to the Window, and in the answer to a "kisui serve" that
// wanted to hand over to it. count is the number of mistakes.
func (d Dictionary) ConfigErrHead(count int) string {
	return d.pick({
		ja: fmt.Sprintf("設定に間違いが %d 件あるため、kisui を起動しませんでした。直してからもう一度起動してください。", count),
		en: fmt.Sprintf("The configuration has %d error(s), so kisui did not start. Fix them and start it again:", count),
	})
}

// ConfigErrRead is shown when "kisui serve" does not start (under
// ConfigErrHead), or with the list of database connections (in the Window,
// and on the stderr of "kisui db connections"), when a config file is there
// but cannot be read.
func (d Dictionary) ConfigErrRead(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("ファイルを読めません: %s", reason),
		en: fmt.Sprintf("cannot read the file: %s", reason),
	})
}

// ConfigErrSyntax is shown when "kisui serve" does not start (under
// ConfigErrHead), or with the list of database connections (in the Window,
// and on the stderr of "kisui db connections"), when a config file is not
// valid TOML.
func (d Dictionary) ConfigErrSyntax(reason string) string {
	return d.pick({
		ja: fmt.Sprintf("TOML の書き方が間違っています: %s", reason),
		en: fmt.Sprintf("invalid TOML: %s", reason),
	})
}

// ConfigErrInt is shown when "kisui serve" does not start (under
// ConfigErrHead), or with the list of database connections (in the Window,
// and on the stderr of "kisui db connections"), when idle_stop_days of
// [server], or port of a database connection, is not a whole number.
func (d Dictionary) ConfigErrInt() string {
	return d.pick({
		ja: "整数で書いてください",
		en: "must be an integer",
	})
}

// ConfigErrString is shown when "kisui serve" does not start (under
// ConfigErrHead), or with the list of database connections (in the Window,
// and on the stderr of "kisui db connections"), when a key that takes text
// has another kind of value: ui-language, start_dir, shell and pane_reach of
// [server], and the keys of a database connection and of a permission.
func (d Dictionary) ConfigErrString() string {
	return d.pick({
		ja: "文字列で書いてください",
		en: "must be a string",
	})
}

// ConfigErrTable is shown when "kisui serve" does not start (under
// ConfigErrHead), or with the list of database connections (in the Window,
// and on the stderr of "kisui db connections"), when [server], [db],
// [db.permissions] or one of the permissions in it is not a table.
func (d Dictionary) ConfigErrTable() string {
	return d.pick({
		ja: "テーブルで書いてください",
		en: "must be a table",
	})
}

// ConfigErrNonNegative is shown when "kisui serve" does not start (under
// ConfigErrHead), when idle_stop_days of [server] is below 0.
func (d Dictionary) ConfigErrNonNegative() string {
	return d.pick({
		ja: "0 以上で書いてください",
		en: "must be 0 or more",
	})
}

// ConfigErrAbsPath is shown when "kisui serve" does not start (under
// ConfigErrHead), or with the list of database connections (in the Window,
// and on the stderr of "kisui db connections"), when start_dir or shell of
// [server], or tls-ca of a database connection, is neither an absolute path
// nor one that starts with ~/.
func (d Dictionary) ConfigErrAbsPath() string {
	return d.pick({
		ja: "絶対パスか、~ で始めて書いてください",
		en: "must be an absolute path, or start with ~",
	})
}

// ConfigErrNotDir is shown when "kisui serve" does not start (under
// ConfigErrHead), when start_dir of [server] is not a folder that exists.
// dir is the path that was looked at.
func (d Dictionary) ConfigErrNotDir(dir string) string {
	return d.pick({
		ja: fmt.Sprintf("%s というフォルダはありません", dir),
		en: fmt.Sprintf("%s is not a folder that exists", dir),
	})
}

// ConfigErrOneOf is shown when "kisui serve" does not start (under
// ConfigErrHead), or with the list of database connections (in the Window,
// and on the stderr of "kisui db connections"), when a key that takes one of
// a few values has another one: ui-language, pane_reach of [server], kind
// and tls of a database connection, and run of a permission. values are the
// ones it takes.
func (d Dictionary) ConfigErrOneOf(values string) string {
	return d.pick({
		ja: fmt.Sprintf("値が正しくないか、この版の kisui では使えない値です。次のどれかで書いてください: %s", values),
		en: fmt.Sprintf("is not valid, or this version of kisui cannot use it. It must be one of: %s", values),
	})
}

// ConfigErrBool is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when read-only of a
// database connection, or propose of a permission, is not true or false.
func (d Dictionary) ConfigErrBool() string {
	return d.pick({
		ja: "true か false で書いてください",
		en: "must be true or false",
	})
}

// ConfigErrTables is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when
// [[db.connections]] or [[db.connections.variants]] is not an array of
// tables.
func (d Dictionary) ConfigErrTables() string {
	return d.pick({
		ja: "テーブルの配列で書いてください",
		en: "must be an array of tables",
	})
}

// ConfigErrRequired is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when a key of a
// database connection or of a permission that must be written is missing or
// empty, or when a permission has an empty name.
func (d Dictionary) ConfigErrRequired() string {
	return d.pick({
		ja: "省けません",
		en: "is required",
	})
}

// ConfigErrControl is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when a text of a
// database connection or of a permission has a control character in it.
func (d Dictionary) ConfigErrControl() string {
	return d.pick({
		ja: "制御文字は使えません",
		en: "must not have a control character",
	})
}

// ConfigErrTooLong is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when the name of a
// database connection or of a variant is longer than limit characters.
func (d Dictionary) ConfigErrTooLong(limit int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 文字までで書いてください", limit),
		en: fmt.Sprintf("must be %d characters or fewer", limit),
	})
}

// ConfigErrPort is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when port of a
// database connection is not from 1 to 65535.
func (d Dictionary) ConfigErrPort() string {
	return d.pick({
		ja: "1 から 65535 までで書いてください",
		en: "must be from 1 to 65535",
	})
}

// ConfigErrDupName is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when two database
// connections of one file have the same name.
func (d Dictionary) ConfigErrDupName(name string) string {
	return d.pick({
		ja: fmt.Sprintf("%q という名前は、前の接続が使っています", name),
		en: fmt.Sprintf("the name %q is used by an earlier connection", name),
	})
}

// ConfigErrDupVariant is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when two variants of
// a database connection have the same name.
func (d Dictionary) ConfigErrDupVariant(name string) string {
	return d.pick({
		ja: fmt.Sprintf("%q という名前は、この接続の前の変種が使っています", name),
		en: fmt.Sprintf("the name %q is used by an earlier variant of this connection", name),
	})
}

// ConfigErrPassword is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when a database
// connection or a variant has the key password: a password does not go in
// the config file.
func (d Dictionary) ConfigErrPassword() string {
	return d.pick({
		ja: "パスワードは設定に書きません。このキーを消し、パスワードはキーチェーン（macOS）か ~/.pgpass・~/.my.cnf に置くか、聞かれたときに入力してください",
		en: "a password is not written in the settings. Remove this key, and put the password in the keychain (macOS), in ~/.pgpass or ~/.my.cnf, or type it when asked",
	})
}

// ConfigErrUnknownVariant is shown with the list of database connections (in
// the Window, and on the stderr of "kisui db connections"), when a variant
// of a database connection has a key that kisui does not know. keys are the
// ones it knows.
func (d Dictionary) ConfigErrUnknownVariant(keys string) string {
	return d.pick({
		ja: fmt.Sprintf("変種のキーではありません。使えるキー: %s", keys),
		en: fmt.Sprintf("is not a key of a variant. The keys are: %s", keys),
	})
}

// ConfigErrNoSlash is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when the name of a
// variant of a database connection has a / in it.
func (d Dictionary) ConfigErrNoSlash() string {
	return d.pick({
		ja: "/ を入れられません",
		en: "must not have a /",
	})
}

// ConfigErrUnknown is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when a database
// connection has a key that kisui does not know. keys are the ones it knows.
func (d Dictionary) ConfigErrUnknown(keys string) string {
	return d.pick({
		ja: fmt.Sprintf("接続のキーではありません。使えるキー: %s", keys),
		en: fmt.Sprintf("is not a key of a connection. The keys are: %s", keys),
	})
}

// ConfigErrUnknownPermission is shown with the list of database connections
// (in the Window, and on the stderr of "kisui db connections"), when a
// permission in [db.permissions] has a key that kisui does not know. keys
// are the ones it knows.
func (d Dictionary) ConfigErrUnknownPermission(keys string) string {
	return d.pick({
		ja: fmt.Sprintf("権限のキーではありません。使えるキー: %s", keys),
		en: fmt.Sprintf("is not a key of a permission. The keys are: %s", keys),
	})
}

// ConfigErrNoPermission is shown with the list of database connections (in
// the Window, and on the stderr of "kisui db connections"), when
// human-permission or agent-permission of a database connection, or
// elevate-to of a permission, names a permission that is not in
// [db.permissions].
func (d Dictionary) ConfigErrNoPermission(name string) string {
	return d.pick({
		ja: fmt.Sprintf("[db.permissions] に %q という名前の権限がありません", name),
		en: fmt.Sprintf("no permission is named %q in [db.permissions]", name),
	})
}

// ConfigErrBrokenPermission is shown with the list of database connections
// (in the Window, and on the stderr of "kisui db connections"), when
// human-permission or agent-permission of a database connection, or
// elevate-to of a permission, names a permission that has a mistake itself.
func (d Dictionary) ConfigErrBrokenPermission(name string) string {
	return d.pick({
		ja: fmt.Sprintf("権限 %q に間違いがあるので（別に出しています）、使えません", name),
		en: fmt.Sprintf("the permission %q has a mistake (reported apart), so it cannot be used", name),
	})
}

// ConfigErrElevateSelf is shown with the list of database connections (in
// the Window, and on the stderr of "kisui db connections"), when elevate-to
// of a permission names that permission.
func (d Dictionary) ConfigErrElevateSelf(name string) string {
	return d.pick({
		ja: fmt.Sprintf("この権限自身（%q）を指しています。強めた間に使う、別の権限の名前を書いてください", name),
		en: fmt.Sprintf("names the permission itself (%q). Name the stronger permission to use for a while", name),
	})
}

// ConfigErrElevatePair is shown with the list of database connections (in
// the Window, and on the stderr of "kisui db connections"), when a
// permission has only one of elevate-to and elevate-max. key is the one that
// is written.
func (d Dictionary) ConfigErrElevatePair(key string) string {
	return d.pick({
		ja: fmt.Sprintf("%s と一緒に書いてください（elevate-to と elevate-max は 2 つで 1 組です）", key),
		en: fmt.Sprintf("is required with %s: elevate-to and elevate-max are written together", key),
	})
}

// ConfigErrDuration is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when elevate-max of
// a permission is not a length of time.
func (d Dictionary) ConfigErrDuration() string {
	return d.pick({
		ja: "0 より長い時間を h・m・s で書いてください（\"30m\"・\"1h\"・\"1h30m\"）",
		en: "must be a length of time more than zero, written with h, m and s: \"30m\", \"1h\", \"1h30m\"",
	})
}

// ConfigErrTLSSocket is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when a database
// connection to a Unix socket asks for TLS. values are the values of tls
// that it can have.
func (d Dictionary) ConfigErrTLSSocket(values string) string {
	return d.pick({
		ja: fmt.Sprintf("Unix ソケット（/ で始まる host）では TLS を使わないので、次のどれかで書いてください: %s", values),
		en: fmt.Sprintf("a Unix socket (a host that starts with /) carries no TLS, so this must be one of: %s", values),
	})
}

// ConfigErrTLSCA is shown with the list of database connections (in the
// Window, and on the stderr of "kisui db connections"), when a database
// connection has tls-ca but its tls does not check the certificate. mode is
// the value of tls that does.
func (d Dictionary) ConfigErrTLSCA(mode string) string {
	return d.pick({
		ja: fmt.Sprintf("証明書を確かめるときにだけ使います。tls = \"%s\" と一緒に書いてください", mode),
		en: fmt.Sprintf("is only used to check the certificate: write it with tls = \"%s\"", mode),
	})
}

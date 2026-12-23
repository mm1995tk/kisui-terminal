package i18n

// This file has the strings about databases.

import "fmt"

// HelpDBConnections is the line of "kisui db connections" in the list of
// commands of "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBConnections() string {
	return d.pick({
		ja: "このマシンの DB の接続を、コーディングエージェントがしてよいことと一緒に一覧にする",
		en: "List the database connections of this machine, with what a coding agent may do on each",
	})
}

// HelpDBSchema is the line of "kisui db schema" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBSchema() string {
	return d.pick({
		ja: "DB の接続のテーブルの一覧か、テーブル 1 つの列を出す",
		en: "List the tables of a database connection, or the columns of one table",
	})
}

// HelpDBQuery is the line of "kisui db query" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBQuery() string {
	return d.pick({
		ja: "DB の接続に SQL を 1 つ実行する（コーディングエージェントの権限が許す範囲で）",
		en: "Run one SQL statement on a database connection, as far as the permission of the coding agent allows",
	})
}

// HelpDBPropose is the line of "kisui db propose" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBPropose() string {
	return d.pick({
		ja: "ウィンドウの DB のタブの入力欄に SQL を書く（実行するのは利用者）",
		en: "Write SQL into the input of a database tab of the window, for the user to run",
	})
}

// DBConnectionsUsage is how to write "kisui db connections": on stdout for
// "kisui db connections --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBConnectionsUsage() string {
	return d.pick({
		ja: "usage: kisui db connections [--json]（このマシンの設定の接続。環境の変種ごとに 1 行。RUN は、コーディングエージェントが SQL を実行してよい段階：none・read・free。PROPOSE は、DB のタブの入力欄に SQL を書いてよいか。ELEVATED は、利用者がエージェントの権限を強めている残りの時間。強めていなければ -）",
		en: "usage: kisui db connections [--json]  (the connections in the settings of this machine, a line for each variant; RUN is how far a coding agent may run SQL: none, read or free; PROPOSE is whether it may write SQL into the input of a database tab; ELEVATED is how long the permission of the agent stays strengthened by the user, - when it is not)",
	})
}

// DBSchemaUsage is how to write "kisui db schema": on stdout for "kisui db
// schema --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBSchemaUsage() string {
	return d.pick({
		ja: "usage: kisui db schema [--variant <変種>] [--json] <接続> [<テーブル>]（接続のテーブルとビュー。テーブル（名前か スキーマ.名前）を書くと、その列。RUN が何でも読める）",
		en: "usage: kisui db schema [--variant <variant>] [--json] <connection> [<table>]  (the tables and views of the connection; with a table, written name or schema.name, its columns; allowed whatever RUN is)",
	})
}

// DBQueryUsage is how to write "kisui db query": on stdout for "kisui db
// query --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBQueryUsage() string {
	return d.pick({
		ja: "usage: kisui db query [--variant <変種>] [--max-rows <数>] [--json] <接続> <SQL|->（文を 1 つ実行する。- なら標準入力から読む。出すのは 100 行まで（--max-rows で変える。最大 10000）。接続の RUN が none なら断られ、read なら書き込みを DB が断る。- で始まる SQL は、-- の後に書くか、- で標準入力から渡す）",
		en: "usage: kisui db query [--variant <variant>] [--max-rows <n>] [--json] <connection> <sql|->  (runs one statement; - reads it from stdin; prints up to 100 rows, or --max-rows, at most 10000; refused when RUN of the connection is none, and with read the database refuses what writes; an SQL that starts with - goes after --, or on stdin with -)",
	})
}

// DBProposeUsage is how to write "kisui db propose": on stdout for "kisui db
// propose --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBProposeUsage() string {
	return d.pick({
		ja: "usage: kisui db propose [--variant <変種>] <接続> <SQL|->（ウィンドウの、その接続の DB のタブの入力欄に SQL を書く。実行はしない。- なら標準入力から読む。入力欄に SQL があれば先に利用者に聞き、断られたらコマンドは失敗する。- で始まる SQL は、-- の後に書くか、- で標準入力から渡す）",
		en: "usage: kisui db propose [--variant <variant>] <connection> <sql|->  (writes the SQL into the input of a database tab of that connection in the window, and does not run it; - reads it from stdin; when the input already holds SQL, the user is asked first, and the command fails when they say no; an SQL that starts with - goes after --, or on stdin with -)",
	})
}

// DBFailed is on stderr when "kisui db connections", "schema", "query" or
// "propose" failed. command is the word after "kisui db". A line about what
// to do next (DBHint...) can follow.
func (d Dictionary) DBFailed(command string, err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui db %s: %s", command, err),
		en: fmt.Sprintf("kisui db %s: %s", command, err),
	})
}

// DBHintDenied is the line under DBFailed when the permission of the coding
// agent does not allow what "kisui db query" (or another command than
// propose) asked for.
func (d Dictionary) DBHintDenied() string {
	return d.pick({
		ja: "ほかの方法で実行しようとしないでください。kisui db connections の RUN と PROPOSE を見てください：PROPOSE が yes なら、kisui db propose で DB のタブの入力欄に SQL を書けます（実行するのは利用者）。",
		en: "Do not try another way to run it. See RUN and PROPOSE of kisui db connections: when PROPOSE is yes, kisui db propose writes the SQL into the input of a database tab for the user to run.",
	})
}

// DBHintDeniedPropose is the line under DBFailed when the permission of the
// coding agent does not allow "kisui db propose".
func (d Dictionary) DBHintDeniedPropose() string {
	return d.pick({
		ja: "ほかの方法を試さないでください。代わりに、返答の中で SQL を利用者に見せてください。",
		en: "Do not try another way. Show the SQL to the user in your answer instead.",
	})
}

// DBHintPassword is the line under DBFailed when the database needs a
// password that kisui serve does not have.
func (d Dictionary) DBHintPassword() string {
	return d.pick({
		ja: "kisui db はパスワードを聞きません。利用者に伝えてください：パスワードは、kisui serve が探す場所（キーチェーン・~/.pgpass・~/.my.cnf。docs/database.md）に置きます。そこに置いてあるものを DB が断ったなら、その場所のパスワードを直します。コーディングエージェントが接続の user でログインするなら、ウィンドウの DB のタブで文を 1 回実行するだけでも通ります（そのウィンドウを開いている間）。",
		en: "kisui db does not ask for a password. Tell the user: the password must be where kisui serve looks for it (the keychain, ~/.pgpass or ~/.my.cnf; see docs/database.md). When the database refused the one already there, fix the password in that place. When the coding agent logs in as the user of the connection, running a statement once in a database tab of the window is also enough, as long as that window stays open.",
	})
}

// DBHintNotFound is the line under DBFailed when no database connection has
// the name (and the variant) that was given.
func (d Dictionary) DBHintNotFound() string {
	return d.pick({
		ja: "名前と変種は kisui db connections で分かります（変種のある接続には --variant が要ります）。",
		en: "See the names and the variants with kisui db connections (a connection with variants needs --variant).",
	})
}

// DBConnectionsHeader is the heading row of the table that "kisui db
// connections" writes to stdout.
func (d Dictionary) DBConnectionsHeader() []string {
	return d.columns(
		{ja: "名前", en: "NAME"},
		{ja: "変種", en: "VARIANT"},
		{ja: "種類", en: "KIND"},
		{ja: "ホスト", en: "HOST"},
		{ja: "DB", en: "DATABASE"},
		same("RUN"),
		same("PROPOSE"),
		same("ELEVATED"),
	)
}

// DBConnectionsElevated is in the column ELEVATED of the table of "kisui db
// connections", while the permission of the coding agent is elevated.
// remaining is the time left, such as "12m".
func (d Dictionary) DBConnectionsElevated(remaining string) string {
	return d.pick({
		ja: fmt.Sprintf("残り %s", remaining),
		en: fmt.Sprintf("%s left", remaining),
	})
}

// DBConnectionsNone is on stderr when "kisui db connections" has no
// connection to list.
func (d Dictionary) DBConnectionsNone() string {
	return d.pick({
		ja: "このマシンの設定に DB の接続がありません（docs/database.md）。",
		en: "No database connection is in the settings of this machine (see docs/database.md).",
	})
}

// DBSchemaHeader is the heading row of the table that "kisui db schema"
// writes to stdout when no table is named.
func (d Dictionary) DBSchemaHeader() []string {
	return d.columns(
		{ja: "スキーマ", en: "SCHEMA"},
		{ja: "テーブル", en: "TABLE"},
		{ja: "種類", en: "KIND"},
		{ja: "列の数", en: "COLUMNS"},
	)
}

// DBSchemaNoTable is the reason in DBFailed when the table given to "kisui
// db schema" is not there.
func (d Dictionary) DBSchemaNoTable(table string) string {
	return d.pick({
		ja: fmt.Sprintf("そのテーブルはありません: %s", table),
		en: fmt.Sprintf("no such table: %s", table),
	})
}

// DBSchemaTruncated is on stderr when the list of "kisui db schema" is cut
// because the database has too many tables and columns.
func (d Dictionary) DBSchemaTruncated() string {
	return d.pick({
		ja: "（DB のテーブルと列が多すぎて、一覧を途中で切りました）",
		en: "(the database has more tables and columns than fit: the list is cut)",
	})
}

// DBQueryChanged is what "kisui db query" writes to stdout for a statement
// that gives no rows, when the database says how many rows it changed.
func (d Dictionary) DBQueryChanged(rows int64) string {
	return d.pick({
		ja: fmt.Sprintf("%d 行を変えました", rows),
		en: fmt.Sprintf("%d rows changed", rows),
	})
}

// DBQueryDone is what "kisui db query" writes to stdout for a statement that
// gives no rows, when the database does not say how many rows it changed.
func (d Dictionary) DBQueryDone() string {
	return d.pick({
		ja: "実行しました",
		en: "done",
	})
}

// DBQueryRows is on stderr after the rows of "kisui db query", when all of
// them are written.
func (d Dictionary) DBQueryRows(rows int) string {
	return d.pick({
		ja: fmt.Sprintf("（%d 行）", rows),
		en: fmt.Sprintf("(%d rows)", rows),
	})
}

// DBQueryMore is on stderr after the rows of "kisui db query", when there
// are more than the rows it wrote.
func (d Dictionary) DBQueryMore(rows int) string {
	return d.pick({
		ja: fmt.Sprintf("（最初の %d 行。まだ続きがあります：文で絞るか、--max-rows を増やしてください）", rows),
		en: fmt.Sprintf("(the first %d rows; there are more: narrow the statement, or raise --max-rows)", rows),
	})
}

// DBQueryCells is on stderr after the rows of "kisui db query", when a value
// was too long and was cut.
func (d Dictionary) DBQueryCells() string {
	return d.pick({
		ja: "（1 MiB を超える値を切りました）",
		en: "(a value longer than 1 MiB was cut)",
	})
}

// HelpDBOpen is the line of "kisui db open" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBOpen() string {
	return d.pick({
		ja: "この Machine の接続の Database tab を Window に開き、その id を出す",
		en: "Open a database tab of a connection of this machine in the window, and print its id",
	})
}

// DBOpenUsage is how to write "kisui db open": on stdout for "kisui db open
// --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBOpenUsage() string {
	return d.pick({
		ja: "usage: kisui db open [--variant <変種>] [--workspace <名前|id>] <接続>（この Pane の Workspace（--workspace があればそれ）に、その接続の Database tab を開き、Tab の id を出す。リモートの Machine の Pane からは、Window の前の人がその Machine を許している間だけ）",
		en: "usage: kisui db open [--variant <variant>] [--workspace <name|id>] <connection>  (opens a database tab of the connection in the workspace of this pane, or in --workspace, and prints the id of the tab; from a pane of a remote machine, only while the person at the window allows that machine)",
	})
}

// HelpDBRefresh is the line of "kisui db refresh" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBRefresh() string {
	return d.pick({
		ja: "Database tab のテーブルの一覧（と選んだテーブルの構造）を聞き直す",
		en: "Ask again for the tables of a database tab (and the structure of the chosen table)",
	})
}

// DBRefreshUsage is how to write "kisui db refresh": on stdout for "kisui db
// refresh --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBRefreshUsage() string {
	return d.pick({
		ja: "usage: kisui db refresh <tab>（<tab> は Database tab の id か名前。kisui tab list で分かる。答えは待たない）",
		en: "usage: kisui db refresh <tab>  (<tab> is the id or the name of a database tab; kisui tab list prints them; it does not wait for the answer)",
	})
}

// HelpDBExport is the line of "kisui db export" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBExport() string {
	return d.pick({
		ja: "Database tab が出している結果を csv・tsv・json で出す（新しいファイルにも書ける）",
		en: "Print the result that a database tab shows as csv, tsv or json (or write it to a new file)",
	})
}

// DBExportUsage is how to write "kisui db export": on stdout for "kisui db
// export --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBExportUsage() string {
	return d.pick({
		ja: "usage: kisui db export <tab> --format csv|tsv|json [--out <ファイル>]（Database tab が出している結果を、標準出力か、--out の新しいファイルに出す。ファイルがあれば置き換えない。コーディングエージェントの権限が SQL を実行できる（RUN が none でない）接続だけ。Tab が文を実行している間は断る）",
		en: "usage: kisui db export <tab> --format csv|tsv|json [--out <file>]  (the result that the database tab shows, to stdout, or to a new file with --out, which is not replaced when it exists; only for a connection where the permission of a coding agent can run SQL (RUN is not none); refused while the tab runs a statement)",
	})
}

// DBExportSaved is on stderr when "kisui db export --out" wrote its file.
func (d Dictionary) DBExportSaved(rows int, path string) string {
	return d.pick({
		ja: fmt.Sprintf("%d 行を %s に書きました", rows, path),
		en: fmt.Sprintf("Wrote %d rows to %s", rows, path),
	})
}

// DBExportExists is the reason, on stderr after "kisui db export: ", when
// the file of --out is already there.
func (d Dictionary) DBExportExists(path string) string {
	return d.pick({
		ja: fmt.Sprintf("%s があるので置き換えませんでした。別の名前にしてください", path),
		en: fmt.Sprintf("%s exists, so it was not replaced. Choose another name", path),
	})
}

// DBExportTruncated is on stderr when the result that "kisui db export"
// wrote does not have all the rows.
func (d Dictionary) DBExportTruncated() string {
	return d.pick({
		ja: "結果は行の上限で切れています：Tab が持っている行だけを書きました。",
		en: "The result is cut at the limit of rows: only the rows the tab holds are written.",
	})
}

// DBExportTruncatedCells is on stderr when the result that "kisui db export"
// wrote has a value that was cut.
func (d Dictionary) DBExportTruncatedCells() string {
	return d.pick({
		ja: "1 MiB より長い値は切ってあります。",
		en: "A value longer than 1 MiB is cut.",
	})
}

// HelpDBHistory is the line of "kisui db history" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBHistory() string {
	return d.pick({
		ja: "Database tab の接続で実行した文を、新しい順に出す",
		en: "List the statements run on the connection of a database tab, newest first",
	})
}

// DBHistoryUsage is how to write "kisui db history": on stdout for "kisui db
// history --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBHistoryUsage() string {
	return d.pick({
		ja: "usage: kisui db history [--json] <tab>（その Tab の接続の履歴。Window に出るものと同じで、人が実行した文も入る。コーディングエージェントの権限が SQL を実行できる（RUN が none でない）接続だけ）",
		en: "usage: kisui db history [--json] <tab>  (the history of the connection of the tab, as the window shows it, with the statements the person ran too; only for a connection where the permission of a coding agent can run SQL (RUN is not none))",
	})
}

// DBHistoryHeader is the heading row of the table that "kisui db history"
// writes to stdout.
func (d Dictionary) DBHistoryHeader() []string {
	return d.columns(
		same("AT"),
		same("OK"),
		same("BY"),
		same("SQL"),
	)
}

// DBHistoryNone is on stderr when "kisui db history" has no statement to
// list.
func (d Dictionary) DBHistoryNone() string {
	return d.pick({
		ja: "この接続の履歴は空です。",
		en: "The history of this connection is empty.",
	})
}

// HelpDBPage is the line of "kisui db page" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBPage() string {
	return d.pick({
		ja: "Database tab の結果の次のページ・前のページを出す",
		en: "Show the next or the previous page of the result of a database tab",
	})
}

// DBPageUsage is how to write "kisui db page": on stdout for "kisui db page
// --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBPageUsage() string {
	return d.pick({
		ja: "usage: kisui db page <tab> --next|--prev（ページを聞いて Window に出す。コマンドは待たない）",
		en: "usage: kisui db page <tab> --next|--prev  (the page is asked for and shown in the window; the command does not wait for it)",
	})
}

// HelpDBView is the line of "kisui db view" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBView() string {
	return d.pick({
		ja: "Database tab の結果の場所を、データと Structure で切り替える",
		en: "Switch the result area of a database tab between data and structure",
	})
}

// DBViewUsage is how to write "kisui db view": on stdout for "kisui db view
// --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBViewUsage() string {
	return d.pick({
		ja: "usage: kisui db view <tab> data|structure（人が schema tree でテーブルを選んで出した結果のとき）",
		en: "usage: kisui db view <tab> data|structure  (for a result of a table that the person chose in the schema tree)",
	})
}

// HelpDBResult is the line of "kisui db result" in the list of commands of
// "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBResult() string {
	return d.pick({
		ja: "Database tab の次・前の結果のタブを出す、または出しているものを閉じる",
		en: "Show the next or the previous result tab of a database tab, or close the one it shows",
	})
}

// DBResultUsage is how to write "kisui db result": on stdout for "kisui db
// result --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBResultUsage() string {
	return d.pick({
		ja: "usage: kisui db result <tab> --next|--prev|--close",
		en: "usage: kisui db result <tab> --next|--prev|--close",
	})
}

// DBResultEdge is on stderr when "kisui db result --next" or "--prev" has no
// result tab to go to.
func (d Dictionary) DBResultEdge() string {
	return d.pick({
		ja: "kisui db result: その向きに結果のタブがないので、動きませんでした",
		en: "kisui db result: there is no result tab in that direction, so nothing moved",
	})
}

// HelpDBElevateEnd is the line of "kisui db elevate-end" in the list of
// commands of "kisui --help" and "kisui db --help".
func (d Dictionary) HelpDBElevateEnd() string {
	return d.pick({
		ja: "Database tab の接続の、強めた権限を今すぐ終える",
		en: "End the elevated permissions of the connection of a database tab at once",
	})
}

// DBElevateEndUsage is how to write "kisui db elevate-end": on stdout for
// "kisui db elevate-end --help", and on stderr when its arguments are wrong.
func (d Dictionary) DBElevateEndUsage() string {
	return d.pick({
		ja: "usage: kisui db elevate-end <tab>（その接続の、人とコーディングエージェントの強めた権限を終える。強めるコマンドは無い：人が Window で行う）",
		en: "usage: kisui db elevate-end <tab>  (ends the elevation of the permissions of the person and of the coding agent on that connection; there is no command to elevate: the person does it in the window)",
	})
}

// DBElevateEndDone is what "kisui db elevate-end" writes to stdout when it
// is done.
func (d Dictionary) DBElevateEndDone(connection string) string {
	return d.pick({
		ja: fmt.Sprintf("%s の強めた権限を終えました", connection),
		en: fmt.Sprintf("Ended the elevation of %s", connection),
	})
}

// DBProposeDone is what "kisui db propose" writes to stdout when the SQL is
// in the input of the Database tab.
func (d Dictionary) DBProposeDone() string {
	return d.pick({
		ja: "DB のタブの入力欄に書きました。実行はしていません：利用者がそこで読んで実行します。",
		en: "Written into the input of the database tab. It was not run: the user reads it and runs it there.",
	})
}

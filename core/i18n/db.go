package i18n

// This file has the strings about databases.

import "fmt"

func (d Dictionary) HelpDBConnections() string {
	return d.pick({
		ja: "このマシンの DB の接続を、コーディングエージェントがしてよいことと一緒に一覧にする",
		en: "List the database connections of this machine, with what a coding agent may do on each",
	})
}

func (d Dictionary) HelpDBSchema() string {
	return d.pick({
		ja: "DB の接続のテーブルの一覧か、テーブル 1 つの列を出す",
		en: "List the tables of a database connection, or the columns of one table",
	})
}

func (d Dictionary) HelpDBQuery() string {
	return d.pick({
		ja: "DB の接続に SQL を 1 つ実行する（コーディングエージェントの権限が許す範囲で）",
		en: "Run one SQL statement on a database connection, as far as the permission of the coding agent allows",
	})
}

func (d Dictionary) HelpDBPropose() string {
	return d.pick({
		ja: "ウィンドウの DB のタブの入力欄に SQL を書く（実行するのは利用者）",
		en: "Write SQL into the input of a database tab of the window, for the user to run",
	})
}

func (d Dictionary) DBConnectionsUsage() string {
	return d.pick({
		ja: "usage: kisui db connections [--json]（このマシンの設定の接続。環境の変種ごとに 1 行。RUN は、コーディングエージェントが SQL を実行してよい段階：none・read・free。PROPOSE は、DB のタブの入力欄に SQL を書いてよいか。ELEVATED は、利用者がエージェントの権限を強めている残りの時間。強めていなければ -）",
		en: "usage: kisui db connections [--json]  (the connections in the settings of this machine, a line for each variant; RUN is how far a coding agent may run SQL: none, read or free; PROPOSE is whether it may write SQL into the input of a database tab; ELEVATED is how long the permission of the agent stays strengthened by the user, - when it is not)",
	})
}

func (d Dictionary) DBSchemaUsage() string {
	return d.pick({
		ja: "usage: kisui db schema [--variant <変種>] [--json] <接続> [<テーブル>]（接続のテーブルとビュー。テーブル（名前か スキーマ.名前）を書くと、その列。RUN が何でも読める）",
		en: "usage: kisui db schema [--variant <variant>] [--json] <connection> [<table>]  (the tables and views of the connection; with a table, written name or schema.name, its columns; allowed whatever RUN is)",
	})
}

func (d Dictionary) DBQueryUsage() string {
	return d.pick({
		ja: "usage: kisui db query [--variant <変種>] [--max-rows <数>] [--json] <接続> <SQL|->（文を 1 つ実行する。- なら標準入力から読む。出すのは 100 行まで（--max-rows で変える。最大 10000）。接続の RUN が none なら断られ、read なら書き込みを DB が断る。- で始まる SQL は、-- の後に書くか、- で標準入力から渡す）",
		en: "usage: kisui db query [--variant <variant>] [--max-rows <n>] [--json] <connection> <sql|->  (runs one statement; - reads it from stdin; prints up to 100 rows, or --max-rows, at most 10000; refused when RUN of the connection is none, and with read the database refuses what writes; an SQL that starts with - goes after --, or on stdin with -)",
	})
}

func (d Dictionary) DBProposeUsage() string {
	return d.pick({
		ja: "usage: kisui db propose [--variant <変種>] <接続> <SQL|->（ウィンドウの、その接続の DB のタブの入力欄に SQL を書く。実行はしない。- なら標準入力から読む。入力欄に SQL があれば先に利用者に聞き、断られたらコマンドは失敗する。- で始まる SQL は、-- の後に書くか、- で標準入力から渡す）",
		en: "usage: kisui db propose [--variant <variant>] <connection> <sql|->  (writes the SQL into the input of a database tab of that connection in the window, and does not run it; - reads it from stdin; when the input already holds SQL, the user is asked first, and the command fails when they say no; an SQL that starts with - goes after --, or on stdin with -)",
	})
}

func (d Dictionary) DBFailed(command string, err error) string {
	return d.pick({
		ja: fmt.Sprintf("kisui db %s: %s", command, err),
		en: fmt.Sprintf("kisui db %s: %s", command, err),
	})
}

func (d Dictionary) DBHintDenied() string {
	return d.pick({
		ja: "ほかの方法で実行しようとしないでください。kisui db connections の RUN と PROPOSE を見てください：PROPOSE が yes なら、kisui db propose で DB のタブの入力欄に SQL を書けます（実行するのは利用者）。",
		en: "Do not try another way to run it. See RUN and PROPOSE of kisui db connections: when PROPOSE is yes, kisui db propose writes the SQL into the input of a database tab for the user to run.",
	})
}

func (d Dictionary) DBHintDeniedPropose() string {
	return d.pick({
		ja: "ほかの方法を試さないでください。代わりに、返答の中で SQL を利用者に見せてください。",
		en: "Do not try another way. Show the SQL to the user in your answer instead.",
	})
}

func (d Dictionary) DBHintPassword() string {
	return d.pick({
		ja: "kisui db はパスワードを聞きません。利用者に伝えてください：パスワードは、kisui serve が探す場所（キーチェーン・~/.pgpass・~/.my.cnf。docs/database.md）に置きます。そこに置いてあるものを DB が断ったなら、その場所のパスワードを直します。コーディングエージェントが接続の user でログインするなら、ウィンドウの DB のタブで文を 1 回実行するだけでも通ります（そのウィンドウを開いている間）。",
		en: "kisui db does not ask for a password. Tell the user: the password must be where kisui serve looks for it (the keychain, ~/.pgpass or ~/.my.cnf; see docs/database.md). When the database refused the one already there, fix the password in that place. When the coding agent logs in as the user of the connection, running a statement once in a database tab of the window is also enough, as long as that window stays open.",
	})
}

func (d Dictionary) DBHintNotFound() string {
	return d.pick({
		ja: "名前と変種は kisui db connections で分かります（変種のある接続には --variant が要ります）。",
		en: "See the names and the variants with kisui db connections (a connection with variants needs --variant).",
	})
}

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

func (d Dictionary) DBConnectionsElevated(remaining string) string {
	return d.pick({
		ja: fmt.Sprintf("残り %s", remaining),
		en: fmt.Sprintf("%s left", remaining),
	})
}

func (d Dictionary) DBConnectionsNone() string {
	return d.pick({
		ja: "このマシンの設定に DB の接続がありません（docs/database.md）。",
		en: "No database connection is in the settings of this machine (see docs/database.md).",
	})
}

func (d Dictionary) DBSchemaHeader() []string {
	return d.columns(
		{ja: "スキーマ", en: "SCHEMA"},
		{ja: "テーブル", en: "TABLE"},
		{ja: "種類", en: "KIND"},
		{ja: "列の数", en: "COLUMNS"},
	)
}

func (d Dictionary) DBSchemaNoTable(table string) string {
	return d.pick({
		ja: fmt.Sprintf("そのテーブルはありません: %s", table),
		en: fmt.Sprintf("no such table: %s", table),
	})
}

func (d Dictionary) DBSchemaTruncated() string {
	return d.pick({
		ja: "（DB のテーブルと列が多すぎて、一覧を途中で切りました）",
		en: "(the database has more tables and columns than fit: the list is cut)",
	})
}

func (d Dictionary) DBQueryChanged(rows int64) string {
	return d.pick({
		ja: fmt.Sprintf("%d 行を変えました", rows),
		en: fmt.Sprintf("%d rows changed", rows),
	})
}

func (d Dictionary) DBQueryDone() string {
	return d.pick({
		ja: "実行しました",
		en: "done",
	})
}

func (d Dictionary) DBQueryRows(rows int) string {
	return d.pick({
		ja: fmt.Sprintf("（%d 行）", rows),
		en: fmt.Sprintf("(%d rows)", rows),
	})
}

func (d Dictionary) DBQueryMore(rows int) string {
	return d.pick({
		ja: fmt.Sprintf("（最初の %d 行。まだ続きがあります：文で絞るか、--max-rows を増やしてください）", rows),
		en: fmt.Sprintf("(the first %d rows; there are more: narrow the statement, or raise --max-rows)", rows),
	})
}

func (d Dictionary) DBQueryCells() string {
	return d.pick({
		ja: "（1 MiB を超える値を切りました）",
		en: "(a value longer than 1 MiB was cut)",
	})
}

func (d Dictionary) HelpDBOpen() string {
	return d.pick({
		ja: "この Machine の接続の Database tab を Window に開き、その id を出す",
		en: "Open a database tab of a connection of this machine in the window, and print its id",
	})
}

func (d Dictionary) DBOpenUsage() string {
	return d.pick({
		ja: "usage: kisui db open [--variant <変種>] [--workspace <名前|id>] <接続>（この Pane の Workspace（--workspace があればそれ）に、その接続の Database tab を開き、Tab の id を出す。リモートの Machine の Pane からは、Window の前の人がその Machine を許している間だけ）",
		en: "usage: kisui db open [--variant <variant>] [--workspace <name|id>] <connection>  (opens a database tab of the connection in the workspace of this pane, or in --workspace, and prints the id of the tab; from a pane of a remote machine, only while the person at the window allows that machine)",
	})
}

func (d Dictionary) HelpDBRefresh() string {
	return d.pick({
		ja: "Database tab のテーブルの一覧（と選んだテーブルの構造）を聞き直す",
		en: "Ask again for the tables of a database tab (and the structure of the chosen table)",
	})
}

func (d Dictionary) DBRefreshUsage() string {
	return d.pick({
		ja: "usage: kisui db refresh <tab>（<tab> は Database tab の id か名前。kisui tab list で分かる。答えは待たない）",
		en: "usage: kisui db refresh <tab>  (<tab> is the id or the name of a database tab; kisui tab list prints them; it does not wait for the answer)",
	})
}

func (d Dictionary) HelpDBExport() string {
	return d.pick({
		ja: "Database tab が出している結果を csv・tsv・json で出す（新しいファイルにも書ける）",
		en: "Print the result that a database tab shows as csv, tsv or json (or write it to a new file)",
	})
}

func (d Dictionary) DBExportUsage() string {
	return d.pick({
		ja: "usage: kisui db export <tab> --format csv|tsv|json [--out <ファイル>]（Database tab が出している結果を、標準出力か、--out の新しいファイルに出す。ファイルがあれば置き換えない。コーディングエージェントの権限が SQL を実行できる（RUN が none でない）接続だけ。Tab が文を実行している間は断る）",
		en: "usage: kisui db export <tab> --format csv|tsv|json [--out <file>]  (the result that the database tab shows, to stdout, or to a new file with --out, which is not replaced when it exists; only for a connection where the permission of a coding agent can run SQL (RUN is not none); refused while the tab runs a statement)",
	})
}

func (d Dictionary) DBExportSaved(rows int, path string) string {
	return d.pick({
		ja: fmt.Sprintf("%d 行を %s に書きました", rows, path),
		en: fmt.Sprintf("Wrote %d rows to %s", rows, path),
	})
}

func (d Dictionary) DBExportExists(path string) string {
	return d.pick({
		ja: fmt.Sprintf("%s があるので置き換えませんでした。別の名前にしてください", path),
		en: fmt.Sprintf("%s exists, so it was not replaced. Choose another name", path),
	})
}

func (d Dictionary) DBExportTruncated() string {
	return d.pick({
		ja: "結果は行の上限で切れています：Tab が持っている行だけを書きました。",
		en: "The result is cut at the limit of rows: only the rows the tab holds are written.",
	})
}

func (d Dictionary) DBExportTruncatedCells() string {
	return d.pick({
		ja: "1 MiB より長い値は切ってあります。",
		en: "A value longer than 1 MiB is cut.",
	})
}

func (d Dictionary) HelpDBHistory() string {
	return d.pick({
		ja: "Database tab の接続で実行した文を、新しい順に出す",
		en: "List the statements run on the connection of a database tab, newest first",
	})
}

func (d Dictionary) DBHistoryUsage() string {
	return d.pick({
		ja: "usage: kisui db history [--json] <tab>（その Tab の接続の履歴。Window に出るものと同じで、人が実行した文も入る。コーディングエージェントの権限が SQL を実行できる（RUN が none でない）接続だけ）",
		en: "usage: kisui db history [--json] <tab>  (the history of the connection of the tab, as the window shows it, with the statements the person ran too; only for a connection where the permission of a coding agent can run SQL (RUN is not none))",
	})
}

func (d Dictionary) DBHistoryHeader() []string {
	return d.columns(
		same("AT"),
		same("OK"),
		same("BY"),
		same("SQL"),
	)
}

func (d Dictionary) DBHistoryNone() string {
	return d.pick({
		ja: "この接続の履歴は空です。",
		en: "The history of this connection is empty.",
	})
}

func (d Dictionary) HelpDBPage() string {
	return d.pick({
		ja: "Database tab の結果の次のページ・前のページを出す",
		en: "Show the next or the previous page of the result of a database tab",
	})
}

func (d Dictionary) DBPageUsage() string {
	return d.pick({
		ja: "usage: kisui db page <tab> --next|--prev（ページを聞いて Window に出す。コマンドは待たない）",
		en: "usage: kisui db page <tab> --next|--prev  (the page is asked for and shown in the window; the command does not wait for it)",
	})
}

func (d Dictionary) HelpDBView() string {
	return d.pick({
		ja: "Database tab の結果の場所を、データと Structure で切り替える",
		en: "Switch the result area of a database tab between data and structure",
	})
}

func (d Dictionary) DBViewUsage() string {
	return d.pick({
		ja: "usage: kisui db view <tab> data|structure（人が schema tree でテーブルを選んで出した結果のとき）",
		en: "usage: kisui db view <tab> data|structure  (for a result of a table that the person chose in the schema tree)",
	})
}

func (d Dictionary) HelpDBResult() string {
	return d.pick({
		ja: "Database tab の次・前の結果のタブを出す、または出しているものを閉じる",
		en: "Show the next or the previous result tab of a database tab, or close the one it shows",
	})
}

func (d Dictionary) DBResultUsage() string {
	return d.pick({
		ja: "usage: kisui db result <tab> --next|--prev|--close",
		en: "usage: kisui db result <tab> --next|--prev|--close",
	})
}

func (d Dictionary) DBResultEdge() string {
	return d.pick({
		ja: "kisui db result: その向きに結果のタブがないので、動きませんでした",
		en: "kisui db result: there is no result tab in that direction, so nothing moved",
	})
}

func (d Dictionary) HelpDBElevateEnd() string {
	return d.pick({
		ja: "Database tab の接続の、強めた権限を今すぐ終える",
		en: "End the elevated permissions of the connection of a database tab at once",
	})
}

func (d Dictionary) DBElevateEndUsage() string {
	return d.pick({
		ja: "usage: kisui db elevate-end <tab>（その接続の、人とコーディングエージェントの強めた権限を終える。強めるコマンドは無い：人が Window で行う）",
		en: "usage: kisui db elevate-end <tab>  (ends the elevation of the permissions of the person and of the coding agent on that connection; there is no command to elevate: the person does it in the window)",
	})
}

func (d Dictionary) DBElevateEndDone(connection string) string {
	return d.pick({
		ja: fmt.Sprintf("%s の強めた権限を終えました", connection),
		en: fmt.Sprintf("Ended the elevation of %s", connection),
	})
}

func (d Dictionary) DBProposeDone() string {
	return d.pick({
		ja: "DB のタブの入力欄に書きました。実行はしていません：利用者がそこで読んで実行します。",
		en: "Written into the input of the database tab. It was not run: the user reads it and runs it there.",
	})
}

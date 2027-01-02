// SQL の入力欄と結果の文。
import type { Entries } from "#desktop/i18n/index.ts";

export const result = {
  "button.cancelAlt": "Cancel",
  "cannot.db.title": {
    ja: "DB のタブを開けません",
    en: "Cannot open a database tab",
  },
  "cannot.db.noWorkspace": {
    ja: "開く先のワークスペースがありません。",
    en: "There is no workspace to open it in.",
  },
  "db.err.noConnection": {
    ja: "この接続は、そのマシンの設定にもうありません。",
    en: "This connection is no longer in the settings of its machine.",
  },
  "db.err.busy": {
    ja: "このマシンで実行中の SQL が多すぎます。どれかが終わってから、もう一度実行してください。",
    en: "Too many statements are running on this machine. Run it again when one ends.",
  },
  "db.err.disconnected": {
    ja: "{machine} につながっていません。",
    en: "Not connected to {machine}.",
  },
  "db.err.noDb": {
    ja: "{machine} の kisui serve は古く、DB を扱えません。つなぎ直すと新しい版になります。",
    en: "kisui serve on {machine} is too old to use databases. Reconnect to update it.",
  },
  "db.err.noDbShort": {
    ja: "この kisui serve は古く、DB を扱えません",
    en: "this kisui serve is too old to use databases",
  },
  "db.err.password": {
    ja: "パスワードが通りませんでした。",
    en: "The password was not accepted.",
  },
  "db.err.denied": {
    ja: "この接続の権限では、ここから SQL を実行できません。権限は、そのマシンの設定（human-permission）で決まります。",
    en: "The permission of this connection does not allow running SQL here. It is set in the settings of its machine (human-permission).",
  },
  "db.err.loginClosed": {
    ja: "SET の値を持っていた DB へのログインが切れたので、この SQL は実行していません。SET から実行し直してください。",
    en: "This statement was not run: the login that held the values of your SET was closed. Run the SET again first.",
  },
  "db.elapsed.ms": "{n} ms",
  "db.elapsed.s": { ja: "{n} 秒", en: "{n} s" },
  "db.summary.rows": { ja: "{n} 行", en: "{n} rows" },
  "db.summary.truncated": {
    ja: "これより後の行は読んでいません",
    en: "the rows after these were not read",
  },
  "db.summary.affected": { ja: "{n} 行を変えました", en: "{n} rows changed" },
  "db.summary.done": { ja: "実行しました", en: "done" },
  "db.summary.truncatedCells": {
    ja: "長い値の一部を切りました",
    en: "some long values are cut",
  },
  "db.summary.range": { ja: "{from}〜{to} 行目", en: "rows {from}–{to}" },
  "db.summary.more": {
    ja: "続きは次のページ",
    en: "more rows on the next page",
  },
  "db.unrun.name": "unexecuted SQL",
  "db.unrun": { ja: "まだ実行していない SQL", en: "SQL that has not been run" },
  "db.detachedCopyFailed": {
    ja: "コピーできませんでした。タブを Main Window に戻すとコピーできます。",
    en: "Could not copy. Move the tab back to the Main Window to copy.",
  },
  "db.view.label": {
    ja: "DB のタブ：{connection}",
    en: "Database tab: {connection}",
  },
  "db.view.sql": "SQL",
  "db.view.keys.run": "run",
  "db.view.sqlResize": {
    ja: "ドラッグで SQL の入力欄の高さを変える",
    en: "Drag to change the height of the SQL input",
  },
  "db.view.placeholder": {
    ja: "SQL を打ち、{key} で選んだ部分（無ければカーソルのある文）を実行します",
    en: "Type SQL and press {key} to run the selection, or the statement at the cursor",
  },
  "db.view.run": "Run",
  "db.view.cancel": "Cancel",
  "db.view.running": { ja: "実行中…", en: "Running…" },
  "db.view.cancelled": { ja: "取り消しました。", en: "Cancelled." },
  "db.view.empty": {
    ja: "SQL を実行すると、ここに結果が出ます。",
    en: "Run SQL to see the result here.",
  },
  "db.view.noRows": { ja: "行はありません。", en: "No rows." },
  "db.view.sqlState": "SQLSTATE {code}",
  "db.view.result": { ja: "結果", en: "Result" },
  "db.view.results": { ja: "結果のタブ", en: "Result tabs" },
  "db.view.closeResult": {
    ja: "結果のタブを閉じる：{sql}",
    en: "Close the result tab: {sql}",
  },
  "db.view.noTable": {
    ja: "この文は行を返しません。",
    en: "This statement returns no rows.",
  },
  "db.view.pages": { ja: "結果のページ", en: "Pages of the result" },
  "db.view.prevPage": "Previous",
  "db.view.nextPage": "Next",
  "db.view.switch": {
    ja: "結果の場所に出すもの",
    en: "What the result area shows",
  },
  "db.view.data": "Data",
  "db.view.structure": "Structure",
  "db.complete.kind.table": "table",
  "db.complete.kind.column": "column",
  "db.complete.kind.keyword": "keyword",
  "db.structure.label": { ja: "{table} の構造", en: "Structure of {table}" },
  "db.structure.loading": {
    ja: "構造を読んでいます…",
    en: "Loading the structure…",
  },
  "db.structure.oldServe": {
    ja: "このマシンの kisui serve はテーブルの構造を出せない古い版です。kisui-terminal と同じ版に入れ替わってから出せます。",
    en: "The kisui serve of this machine is an older version that cannot show the structure of a table. It can after it is replaced by the version of kisui-terminal.",
  },
  "db.structure.truncated": {
    ja: "長すぎるので、途中で切った一覧があります。",
    en: "Some lists are cut because they are too long.",
  },
  "db.structure.columns": { ja: "列", en: "Columns" },
  "db.structure.indexes": { ja: "インデックス", en: "Indexes" },
  "db.structure.foreignKeys": { ja: "外部キー", en: "Foreign keys" },
  "db.structure.none": { ja: "ありません。", en: "None." },
  "db.structure.name": { ja: "名前", en: "Name" },
  "db.structure.type": { ja: "型", en: "Type" },
  "db.structure.nullable": { ja: "NULL", en: "Nullable" },
  "db.structure.default": { ja: "既定値", en: "Default" },
  "db.structure.keys": { ja: "列", en: "Columns" },
  "db.structure.kind": { ja: "種類", en: "Kind" },
  "db.structure.method": { ja: "方式", en: "Method" },
  "db.structure.references": { ja: "参照先", en: "References" },
  "db.structure.onUpdate": { ja: "更新時", en: "On update" },
  "db.structure.onDelete": { ja: "削除時", en: "On delete" },
  "db.structure.yes": "YES",
  "db.structure.no": "NO",
  "db.structure.primary": "PRIMARY KEY",
  "db.structure.unique": "UNIQUE",
  "cannot.dbView.title": {
    ja: "テーブルを選んでいません",
    en: "No table is chosen",
  },
  "cannot.dbView.text": {
    ja: "出している結果のタブは、テーブルを選んで出したものではありません。先にサイドバーのスキーマの木でテーブルを選んでください。「データ」と「Structure」は、そのテーブルのものです。",
    en: "The result tab that is shown was not opened by choosing a table. Choose a table in the schema tree in the sidebar first. Data and Structure are for that table.",
  },
  "cannot.dbPage.title": {
    ja: "ページを切り替えられません",
    en: "Cannot change the page",
  },
  "cannot.dbPage.none": {
    ja: "この結果にはほかのページがありません。ページを送れるのは、1 ページ（1000 行）より多くの行を返した SELECT だけです。",
    en: "This result has no other pages. Only a SELECT that gives more rows than one page (1000) is paged.",
  },
  "cannot.dbPage.noNext": {
    ja: "結果の最後のページです。",
    en: "This is the last page of the result.",
  },
  "cannot.dbPage.noPrev": {
    ja: "結果の最初のページです。",
    en: "This is the first page of the result.",
  },
} as const satisfies Entries;

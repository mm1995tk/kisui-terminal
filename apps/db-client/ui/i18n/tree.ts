// スキーマの木の文。
import type { Entries } from "#desktop/i18n/index.ts";

export const tree = {
  "cannot.dbSchema.title": {
    ja: "既定のスキーマを選べません",
    en: "Cannot choose a default schema",
  },
  "cannot.dbSchema.oldServe": {
    ja: "このマシンの kisui serve は既定のスキーマを知らない古い版です（選んでも無視され、DB の既定のスキーマで実行されます）。kisui-terminal と同じ版に入れ替わってから選んでください。",
    en: "The kisui serve of this machine is an older version that does not know default schemas (it would ignore the choice and run in the default schema of the database). Choose it after it is replaced by the version of kisui-terminal.",
  },
  "cannot.dbSchema.dropped": {
    ja: "この接続に選んでいた既定のスキーマ（{schema}）を外しました。このマシンの kisui serve が、既定のスキーマを知らない古い版に替わっています（選んでも無視され、DB の既定のスキーマで実行されます）。",
    en: "The default schema chosen for this connection ({schema}) was dropped, because the kisui serve of this machine is now an older version that does not know default schemas (it would ignore the choice and run in the default schema of the database).",
  },
  "cannot.dbSchema.droppedNotRun": {
    ja: "この接続に選んでいた既定のスキーマ（{schema}）を外し、SQL は実行しませんでした。このマシンの kisui serve が、既定のスキーマを知らない古い版に替わっています（選んでも無視され、DB の既定のスキーマで実行されます）。もう一度実行すると、DB の既定のスキーマで実行します。",
    en: "The default schema chosen for this connection ({schema}) was dropped and the SQL was not run, because the kisui serve of this machine is now an older version that does not know default schemas (it would ignore the choice and run in the default schema of the database). Run again to run in the default schema of the database.",
  },
  "cannot.dbTree.title": {
    ja: "DB のタブを出していません",
    en: "No database tab is shown",
  },
  "cannot.dbTree.text": {
    ja: "先に DB のタブを出してください。",
    en: "Show a database tab first.",
  },
  "db.tree.label": { ja: "スキーマ・テーブル", en: "Schemas and tables" },
  "db.tree.keys.enter": "open",
  "db.tree.keys.filter": "filter",
  "db.tree.keys.schema": "schema",
  "db.tree.keys.back": "back to SQL",
  "db.tree.filter.placeholder": {
    ja: "テーブルを絞り込む",
    en: "Filter tables",
  },
  "db.tree.filter.label": {
    ja: "テーブル名で絞り込む",
    en: "Filter the tables by name",
  },
  "db.tree.noMatch": { ja: "合うテーブルがありません", en: "No tables match" },
  "db.tree.reload": "Reload",
  "db.tree.loading": {
    ja: "スキーマを読んでいます…",
    en: "Loading the schemas…",
  },
  "db.tree.empty": { ja: "スキーマがありません", en: "No schemas" },
  "db.tree.view": { ja: "ビュー", en: "view" },
  "db.tree.defaultBadge": { ja: "既定", en: "default" },
  "db.tree.schema.label": { ja: "既定のスキーマ", en: "Default schema" },
  "db.tree.schema.hint": {
    ja: "既定のスキーマ（ s ）：スキーマを書かないテーブルは、このスキーマで探します。この接続に覚えます。",
    en: "Default schema ( s ): tables named without a schema are looked for in this schema. Kept for this connection.",
  },
  "db.tree.schema.dbDefault": {
    ja: "（DB の既定）",
    en: "(default of the database)",
  },
  "db.schemaPicker.filter": {
    ja: "スキーマを絞り込む",
    en: "Filter the schemas",
  },
  "db.schemaPicker.list": { ja: "スキーマ", en: "Schemas" },
  "db.schemaPicker.current": { ja: "今の既定", en: "current" },
  "db.schemaPicker.noMatch": {
    ja: "合うスキーマがありません",
    en: "No schemas match",
  },
  "db.tree.noTables": {
    ja: "このスキーマにテーブルがありません",
    en: "No tables in this schema",
  },
  "db.tree.otherSchemas": { ja: "ほかのスキーマ", en: "Other schemas" },
  "db.tree.truncated": {
    ja: "列が多すぎるので、一覧を途中で切っています。",
    en: "The list is cut because there are too many columns.",
  },
  "db.tree.passwordCancelled": {
    ja: "パスワードを入れなかったので、一覧を読んでいません。「読み直す」でもう一度試せます。",
    en: "The list was not loaded because the password was not given. Press Reload to try again.",
  },
  "db.tree.passwordNeeded": {
    ja: "パスワードが要るので、まだ一覧を読んでいません。この DB のペインに移るか「読み直す」を押すと、聞きます。",
    en: "The list is not loaded yet because it needs a password. Go to this database pane or press Reload to be asked for it.",
  },
} as const satisfies Entries;

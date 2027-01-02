// クエリの履歴の文。
import type { Entries } from "#desktop/i18n/index.ts";

export const history = {
  "db.history.label": { ja: "SQL の履歴", en: "SQL history" },
  "db.history.title": "SQL history of {connection}",
  "db.history.filter": { ja: "履歴の絞り込み", en: "Filter the history" },
  "db.history.filterPlaceholder": {
    ja: "字を打って絞り込む",
    en: "Type to filter",
  },
  "db.history.list": { ja: "履歴", en: "History" },
  "db.history.use": "put in the input",
  "db.history.failedMark": { ja: "失敗", en: "failed" },
  "db.history.agentMark": { ja: "エージェント", en: "agent" },
  "db.history.empty.loading": { ja: "読み込み中", en: "Loading" },
  "db.history.empty.none": {
    ja: "この接続の履歴はまだありません",
    en: "There is no history for this connection yet",
  },
  "db.history.empty.noMatch": {
    ja: "当てはまるものがありません",
    en: "Nothing matches",
  },
} as const satisfies Entries;

// コーディングエージェントが入力欄に SQL を書く頼み（`kisui db propose`。#382）の文。
import type { Entries } from "#desktop/i18n/index.ts";

export const propose = {
  "db.propose.label": {
    ja: "コーディングエージェントの SQL",
    en: "SQL from a coding agent",
  },
  "db.propose.title": "Replace the SQL in the input of {connection}?",
  "db.propose.text": {
    ja: "コーディングエージェントが、{machine} の {connection} の DB のタブの入力欄に SQL を書こうとしています。上書きすると、今の入力欄の SQL は消えます。どちらを選んでも、SQL は実行しません。",
    en: "A coding agent wants to write SQL into the input of the database tab of {connection} on {machine}. The SQL in the input now would be lost. Nothing is run either way.",
  },
  "db.propose.new": { ja: "エージェントの SQL", en: "From the agent" },
  "db.propose.current": { ja: "今の入力欄", en: "In the input now" },
  "db.propose.yes": "Replace",
  "db.propose.written": {
    ja: "コーディングエージェントが {connection}（{machine}）の入力欄に SQL を書きました",
    en: "A coding agent wrote SQL into the input of {connection} ({machine})",
  },
  "db.propose.err.noWorkspace": {
    ja: "ウィンドウに、DB のタブを開くワークスペースがありません",
    en: "the window has no workspace to open a database tab in",
  },
  "db.propose.err.closed": {
    ja: "SQL を書く前に、DB のタブが閉じられました",
    en: "the database tab was closed before the SQL was written",
  },
  "db.propose.err.withdrawn": {
    ja: "頼みは取り下げられました",
    en: "the request was withdrawn",
  },
} as const satisfies Entries;

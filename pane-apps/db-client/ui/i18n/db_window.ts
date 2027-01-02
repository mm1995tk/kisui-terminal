// DB の Dialogの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const dbWindow = {
  "dbWindow.label": {
    ja: "この DB のタブの結果のタブ",
    en: "Result tabs of this database tab",
  },
  "dbWindow.list": { ja: "結果のタブ", en: "Result tabs" },
  "dbWindow.keys.close": "close",
  "dbWindow.keys.view": "data / structure",
  "dbWindow.keys.page": "page",
  "dbWindow.keys.export": "export",
  "dbWindow.keys.cancel": "cancel SQL",
  "dbWindow.keys.tree": "schema tree",
  "dbWindow.keys.refresh": "reload",
  "dbWindow.keys.history": "history",
  "dbWindow.keys.elevate": "elevate",
  "dbWindow.keys.elevateEnd": "end elevation",
  "dbWindow.foot.selected": { ja: "選んでいるタブ", en: "Selected" },
  "dbWindow.foot.tab": { ja: "この DB のタブ", en: "This DB tab" },
  "dbWindow.offline": { ja: "つながっていません", en: "Not connected" },
  "dbWindow.running": { ja: "SQL を実行しています", en: "Running a SQL" },
  "dbWindow.treeLoading": {
    ja: "スキーマの木を読み込んでいます…",
    en: "Loading the schema tree…",
  },
  "dbWindow.treeError": {
    ja: "スキーマの木を読めませんでした：{error}",
    en: "Could not read the schema tree: {error}",
  },
  "dbWindow.empty": {
    ja: "結果のタブはまだありません。SQL の入力欄で {key} を押して実行すると、結果のタブに出ます。",
    en: "There are no result tabs yet. Press {key} in the SQL input to run a SQL; its result goes to a result tab.",
  },
  "dbWindow.shown": { ja: "出している", en: "shown" },
  "dbWindow.preview": { ja: "仮", en: "preview" },
  "dbWindow.state.running": { ja: "実行中", en: "Running" },
  "dbWindow.state.cancelled": { ja: "取り消した", en: "Cancelled" },
  "dbWindow.state.error": { ja: "失敗", en: "Failed" },
  "dbWindow.state.errorCode": { ja: "失敗（{code}）", en: "Failed ({code})" },
  "dbWindow.state.none": { ja: "まだ結果がありません", en: "No result yet" },
  "dbWindow.note.noResult": {
    ja: "結果のタブがありません。",
    en: "There is no result tab.",
  },
  "dbWindow.note.notRunning": {
    ja: "実行している SQL はありません。",
    en: "No SQL is running.",
  },
} as const satisfies Entries;

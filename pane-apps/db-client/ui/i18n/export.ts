// 結果の書き出しの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const resultExport = {
  "db.export.foot.format": {
    ja: "書き出す形と先",
    en: "Format and destination",
  },
  "cannot.dbExport.title": {
    ja: "書き出せるものがありません",
    en: "Nothing to export",
  },
  "cannot.dbExport.text": {
    ja: "先に、この DB のタブで行を返す SQL を実行してください。",
    en: "Run SQL that returns rows in this database tab first.",
  },
  "db.export.label": { ja: "結果の書き出し", en: "Export the result" },
  "db.export.title": "Export the result ({n} rows)",
  "db.export.clipboard": "Copy to the clipboard",
  "db.export.file": "Save to a file…",
  "db.export.saved": { ja: "{path} に保存しました", en: "Saved to {path}" },
  "db.export.failed": {
    ja: "ファイルを保存できませんでした",
    en: "Could not save the file",
  },
  "db.export.truncated": {
    ja: "これより後ろの行は読んでいないので、書き出しには入りません。",
    en: "The rows after these were not read, so they are not in the export.",
  },
  "db.export.truncatedCells": {
    ja: "長い値は切れたまま書き出します。",
    en: "Some long values are cut in the export.",
  },
} as const satisfies Entries;

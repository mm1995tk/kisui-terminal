// 新しいタブのページの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const newTab = {
  "newTab.name": { ja: "新しいタブ", en: "New tab" },
  "newTab.title": "New tab",
  "newTab.incognito": "New private tab",
  "newTab.incognito.note": {
    ja: "このタブで開いたページは、ログインもデータもディスクに残りません。",
    en: "Pages opened in this tab leave no login or data on disk.",
  },
  "newTab.search": { ja: "検索語か URL を入力", en: "Search or enter a URL" },
  "newTab.hint": {
    ja: "Enter で開く（URL か、Google の検索。フォルダは開け閉め）· ↓ ↑（Ctrl+J/K）でブックマークを選ぶ · 打つとブックマークを絞り込む",
    en: "Enter opens (a URL, or a Google search), or opens / closes a folder · ↓ ↑ (Ctrl+J/K) pick a bookmark · typing filters bookmarks",
  },
  "newTab.bookmarks": { ja: "ブックマーク", en: "Bookmarks" },
  "newTab.empty.none": {
    ja: "ブックマークはまだありません。見ているページを {leader} a b で足せます。",
    en: "No bookmarks yet. Add a page you are viewing with {leader} a b.",
  },
} as const satisfies Entries;

// ブックマークの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const bookmarks = {
  "bookmarks.keys.delete": "delete",
  "bookmarks.foot.selected": {
    ja: "選んでいるブックマーク",
    en: "Selected bookmark",
  },
  "toast.bookmarked": { ja: "ブックマークに足しました", en: "Bookmarked" },
  "toast.bookmarks.firefoxKept": {
    ja: "Firefox のブックマークはここでは消せません（Firefox で消してください）",
    en: "Bookmarks from Firefox cannot be deleted here (delete them in Firefox)",
  },
  "bookmarks.title": "Bookmarks",
  "bookmarks.filter": { ja: "ブックマークを絞り込む", en: "Filter bookmarks" },
  "bookmarks.filterPlaceholder": {
    ja: "題か URL で絞り込む",
    en: "Type to filter by title or URL",
  },
  "bookmarks.list": { ja: "ブックマーク", en: "Bookmarks" },
  "bookmarks.firefox": "Firefox",
  "bookmarks.root.toolbar": {
    ja: "ブックマークツールバー",
    en: "Bookmarks Toolbar",
  },
  "bookmarks.root.menu": { ja: "ブックマークメニュー", en: "Bookmarks Menu" },
  "bookmarks.root.unfiled": { ja: "他のブックマーク", en: "Other Bookmarks" },
  "bookmarks.root.mobile": {
    ja: "モバイルのブックマーク",
    en: "Mobile Bookmarks",
  },
  "bookmarks.empty.loading": { ja: "読み込んでいます…", en: "Loading…" },
  "bookmarks.empty.failed": {
    ja: "ブックマークを読めませんでした",
    en: "Could not read the bookmarks",
  },
  "bookmarks.empty.none": {
    ja: "ブックマークはまだありません。見ているページを {leader} a b で足せます。",
    en: "No bookmarks yet. Add the page you are viewing with {leader} a b.",
  },
  "bookmarks.empty.noMatch": {
    ja: "当てはまるものがありません",
    en: "Nothing matches",
  },
  "err.bookmarks.read": {
    ja: "kisui-terminal のブックマークを読めませんでした",
    en: "Could not read your own bookmarks",
  },
  "err.bookmarks.firefox": {
    ja: "Firefox のブックマークを読めませんでした: {reason}（{path}）",
    en: "Could not read the Firefox bookmarks: {reason} ({path})",
  },
  "err.bookmarks.firefoxPermission": {
    ja: "Firefox のブックマークを読めませんでした: {reason}（{path}）。「システム設定」→「プライバシーとセキュリティ」→「フルディスクアクセス」に kisui-terminal を足してください。",
    en: "Could not read the Firefox bookmarks: {reason} ({path}). Add kisui-terminal in System Settings > Privacy & Security > Full Disk Access.",
  },
  "err.bookmarks.save": {
    ja: "ブックマークを保存できませんでした",
    en: "Could not save the bookmarks",
  },
} as const satisfies Entries;

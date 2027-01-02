// ブラウザのタブの Dialogの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const browserWindow = {
  "browserWindow.label": { ja: "このブラウザのタブ", en: "This browser tab" },
  "browserWindow.list": {
    ja: "このページへの操作",
    en: "Actions on this page",
  },
  "browserWindow.keys.back": "back",
  "browserWindow.keys.forward": "forward",
  "browserWindow.keys.reload": "reload",
  "browserWindow.keys.stop": "stop loading",
  "browserWindow.keys.url": "edit URL",
  "browserWindow.keys.copyUrl": "copy URL",
  "browserWindow.keys.external": "external browser",
  "browserWindow.keys.login": "login",
  "browserWindow.keys.find": "find",
  "browserWindow.keys.zoomIn": "larger",
  "browserWindow.keys.zoomOut": "smaller",
  "browserWindow.keys.zoomReset": "original size",
  "browserWindow.keys.bookmark": "bookmark",
  "browserWindow.keys.bookmarks": "bookmarks",
  "browserWindow.keys.devtools": "DevTools",
  "browserWindow.foot.nav": { ja: "移動", en: "Navigate" },
  "browserWindow.foot.page": { ja: "このページ", en: "This page" },
  "browserWindow.newTabTitle": { ja: "新しいタブ", en: "New tab" },
  "browserWindow.incognito": { ja: "シークレット", en: "Private" },
  "browserWindow.loading": {
    ja: "読み込み中 {percent}%",
    en: "Loading {percent}%",
  },
  "browserWindow.loadFailed": {
    ja: "読み込めませんでした",
    en: "Could not load",
  },
  "browserWindow.proxy": { ja: "通信を記録中", en: "Recording traffic" },
  "browserWindow.zoom": { ja: "表示 {percent}%", en: "Zoom {percent}%" },
  "browserWindow.why.noPage": {
    ja: "まだページがありません",
    en: "No page is open in this tab yet",
  },
  "browserWindow.why.noBack": {
    ja: "戻る先がありません",
    en: "Nothing to go back to",
  },
  "browserWindow.why.noForward": {
    ja: "進む先がありません",
    en: "Nothing to go forward to",
  },
  "browserWindow.why.notZoomed": {
    ja: "元の大きさです",
    en: "Already at the original size",
  },
  "browserWindow.why.notLoading": {
    ja: "読み込み中ではありません",
    en: "The page is not loading",
  },
} as const satisfies Entries;

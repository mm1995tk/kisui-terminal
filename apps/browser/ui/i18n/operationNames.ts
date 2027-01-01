// 内蔵ブラウザの App の文のうち、日本語の画面でも英語のままにする操作の名前のキー。何が操作の名前かと、キーの名前で決まるものは、
// desktop/src/i18n/operationNames.ts にある。
import type { en } from "./en.ts";

export const OPERATION_NAME_KEYS: readonly (keyof typeof en)[] = [
  "newTab.title",
  "newTab.incognito",
  "pageAsk.ok",
  "pageAsk.block",
  "browser.loadFailed.retry",
  "bookmarks.title",
];

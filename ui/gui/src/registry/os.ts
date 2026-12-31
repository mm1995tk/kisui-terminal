// App の登録表のうち、Tab に置く App が外（Tauri の殻）に頼むことの本物。index.tsx が画面に渡す。
// 言葉を決める前に読み込まれるので、文を使うもの（部品など）は、ここから読まない。

import { tauriBrowser } from "#apps/browser/ui/gui/frontend/infrastructure/browser.ts";
import { tauriDetachedPage } from "#apps/browser/ui/gui/frontend/infrastructure/detachedPage.ts";
import { PAGE_INSET } from "#apps/browser/ui/gui/frontend/ui/overlay.ts";
import { tauriDbConfig } from "#apps/db/ui/gui/frontend/infrastructure/dbConfig.ts";
import {
  tauriDbRelay,
  tauriDetachedDb,
} from "#apps/db/ui/gui/frontend/infrastructure/detachedDb.ts";
import { tauriExportFile } from "#apps/db/ui/gui/frontend/infrastructure/export.ts";
import type { DetachedTabAppsOs } from "./detached.tsx";
import type { TabAppsOs } from "./tabApps.ts";

/** Main Window の分。 */
export const tauriTabApps: TabAppsOs = {
  browser: tauriBrowser,
  saveFile: tauriExportFile,
  dbConfig: tauriDbConfig,
  dbRelay: tauriDbRelay,
};

/** Detached Window（label）の分。 */
export const tauriDetachedTabApps = (label: string): DetachedTabAppsOs => ({
  page: tauriDetachedPage(label),
  db: (tab) => tauriDetachedDb(label, tab),
});

/** App が使う、画面の全体に効く CSS の値を入れる。 */
export function setAppStyles(root: HTMLElement): void {
  // ページ（子の webview）は、Pane の縁の線の内側に置く
  root.style.setProperty("--pane-page-inset", `${PAGE_INSET}px`);
}

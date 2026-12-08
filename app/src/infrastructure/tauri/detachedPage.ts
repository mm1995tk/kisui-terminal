// DetachedPageOs（features/browser/detachedPage.ts）の本物。Detached Window の画面が、自分の Window にある内蔵ブラウザの
// タブのページについて呼ぶ、Tauri の殻（src-tauri/src/browser.rs）の命令と知らせ（#608）。
//
// 知らせは、自分の Window 宛てのものだけを、自分のラベルを宛先に指定して受ける（宛先を指定しない listen は、ほかの
// Window 宛ての知らせも受け取る。docs/design/detached-window.md の「知らせの受け方の決まり」）。

import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type { DetachedPageOs } from "../../features/browser/detachedPage.ts";
import type { KeyLike } from "../../features/commands/guiKeys.ts";

/** Window `label`（この画面の Detached Window のラベル）の DetachedPageOs。 */
export function tauriDetachedPage(label: string): DetachedPageOs {
  return {
    placePage: (b) => invoke("detached_browser_bounds", { ...b }),
    layerPage: (overlay) => invoke("detached_browser_layer", { overlay }),
    focusPage: () => invoke("detached_browser_focus"),
    onPageHeld: (h) =>
      listen("detached-window-browser-held", () => h(), { target: label }),
    onPageKey: (h) =>
      listen<KeyLike>("detached-window-browser-key", (e) => h(e.payload), {
        target: label,
      }),
  };
}

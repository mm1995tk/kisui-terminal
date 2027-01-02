// DetachedPageOs（pane-apps/browser/ui/features/detached_page.ts）の本物。Detached Window の画面が、自分の Window にある内蔵ブラウザの
// タブのページについて呼ぶ、Tauri の native 側（pane-apps/browser/native/src/browser.rs）の命令と知らせ（#608）。
//
// 知らせは、自分の Window 宛てのものだけを、自分のラベルを宛先に指定して受ける（宛先を指定しない listen は、ほかの
// Window 宛ての知らせも受け取る。docs/design/detached-window.md の「知らせの受け方の決まり」）。

import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type { DetachedPageOs } from "../features/detached_page.ts";
import type { PageAskEvent } from "../features/page_ask.ts";
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";

/** Window `label`（この画面の Detached Window のラベル）の DetachedPageOs。 */
export function tauriDetachedPage(label: string): DetachedPageOs {
  return {
    placePage: (tab, b) => invoke("detached_browser_bounds", { tab, ...b }),
    hidePage: (tab) => invoke("detached_browser_hide", { tab }),
    layerPages: (overlay) => invoke("detached_browser_layer", { overlay }),
    focusPage: (tab) => invoke("detached_browser_focus", { tab }),
    answerPage: (tab, id, { ok, text, block }) =>
      invoke("detached_browser_dialog_answer", { tab, id, ok, text, block }),
    onPageAsk: (h) =>
      listen<PageAskEvent>(
        "detached-window-browser-dialog",
        (e) => h(e.payload),
        { target: label },
      ),
    onPageHeld: (h) =>
      listen("detached-window-browser-held", () => h(), { target: label }),
    onPageGround: (h) =>
      listen<{ tab: string; color: string }>(
        "detached-window-browser-ground",
        (e) => h(e.payload.tab, e.payload.color),
        { target: label },
      ),
    onPageFocus: (h) =>
      listen<{ tab: string }>(
        "detached-window-browser-focus",
        (e) => h(e.payload.tab),
        { target: label },
      ),
    onPageKey: (h) =>
      listen<KeyLike>("detached-window-browser-key", (e) => h(e.payload), {
        target: label,
      }),
  };
}

// タブを Detached Window へ移す・戻す操作（features/workspaces/detach.ts）の、native 側とのやりとりの本物（#614）。
// Tauri の native 側（app/desktop/native/）の命令と知らせ。タブの種類ごとの命令は、土台（#608 browser.rs・#609 detached_term.rs・#611 detached_db.rs）が持つ。
import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type {
  DetachedAskEvent,
  DetachedRequest,
  DetachOs,
} from "../../features/workspaces/detach.ts";

/** Main Window の画面の DetachOs。 */
export const tauriDetach: DetachOs = {
  detach: (tab, into) =>
    tab.kind === "term"
      ? invoke("term_detach", { machine: tab.target, workspace: tab.ws, into })
      : invoke(tab.kind === "db" ? "db_detach" : "browser_detach", {
          tab: tab.id,
          into,
        }),
  attach: async (tab) => {
    if (tab.kind === "term")
      await invoke("term_attach", { machine: tab.target, workspace: tab.ws });
    else if (tab.kind === "db") await invoke("db_attach", { tab: tab.id });
    else await invoke("browser_attach", { tab: tab.id });
  },
  closePage: (tab) => invoke("browser_close", { tab: tab.id }),
  focusWindow: (label) => invoke("detached_window_focus", { label }),
  focusMain: () => invoke("main_window_focus"),
  onRequest: (h) =>
    listen<DetachedAskEvent>("detached-request", (e) => h(e.payload)),
};

/** Detached Window の画面が、キーを受けられるようになったことを知らせる（native 側の detached_window_ready）。 */
export const tauriDetachedReady = (): Promise<void> =>
  invoke("detached_window_ready");

/** Detached Window の画面が、Main Window の画面に頼む（native 側の detached_request。タブを戻す・ワークスペースやタブを切り替える）。 */
export function tauriDetachedRequest(): (op: DetachedRequest) => Promise<void> {
  return (op) => invoke("detached_request", { op });
}

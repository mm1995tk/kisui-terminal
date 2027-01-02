// Detached Window に出している Tab の並びの中継（features/workspaces/detached_tab.ts・detached_tab_screen.ts）の、native 側とのやりとりの本物（#753）。
// Tauri の native 側（native/src/detached_tab.rs）の命令と知らせ。Detached Window の画面は、自分の Window 宛ての知らせだけを、自分のラベルを
// 宛先に指定して受ける（docs/design/detached-window.md の「知らせの受け方の決まり」）。
import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type {
  DetachedTabState,
  FromDetachedTab,
  TabRelayOs,
} from "../../features/workspaces/detached_tab.ts";
import type { DetachedTabOs } from "../../features/workspaces/detached_tab_screen.ts";

/** Main Window の画面の TabRelayOs。 */
export const tauriTabRelay: TabRelayOs = {
  deliver: (label, state) => invoke("detached_tab_deliver", { label, state }),
  onFromDetached: (h) =>
    listen<{ label: string; message: FromDetachedTab }>(
      "tab-from-detached",
      (e) => h(e.payload),
    ),
};

/** Window `label`（この画面の Detached Window のラベル）の DetachedTabOs。 */
export function tauriDetachedTab(label: string): DetachedTabOs {
  return {
    send: (message) => invoke("detached_tab_send", { message }),
    onState: (h) =>
      listen<DetachedTabState>("detached-window-tab", (e) => h(e.payload), {
        target: label,
      }),
    onClosePane: (h) =>
      listen("detached-window-close-pane", () => h(), { target: label }),
  };
}

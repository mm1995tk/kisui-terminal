// Detached Window に置いた Database tab の中継（pane-apps/db-client/ui/features/detached_relay-messages.ts）の、native 側とのやりとりの本物（#611）。
// Tauri の native 側（pane-apps/db-client/native/src/detached_db.rs）の命令と知らせ。設計は docs/design/detached-window.md の「Database tab を移す」。
//
// Detached Window の画面は、自分の Window 宛ての知らせだけを、自分のラベルを宛先に指定して受ける（宛先を指定しない listen は、
// ほかの Window 宛ての知らせも受け取る。同じ文書の「知らせの受け方の決まり」）。

import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type { DetachedDbOs } from "../features/detached_relay-client.ts";
import type {
  DbDetachedEvent,
  DbRelayOs,
} from "../features/detached_relay-main_window.ts";
import type {
  FromDetachedDb,
  Refused,
  ToDetachedDb,
} from "../features/detached_relay-messages.ts";

/** Window `label`（この画面の Detached Window のラベル）にある Database tab `tab` の DetachedDbOs。 */
export function tauriDetachedDb(label: string, tab: string): DetachedDbOs {
  return {
    send: (messages) =>
      invoke<Refused[]>("detached_db_send", { tab, messages }),
    onMessages: (h) =>
      listen<{ tab: string; messages: ToDetachedDb[] }>(
        "detached-window-db",
        // ほかの Database tab（同じ Window に並べたもの）宛てのものは捨てる
        ({ payload: p }) => p.tab === tab && h(p.messages),
        { target: label },
      ),
    onHeld: (h) =>
      listen("detached-window-db-held", () => h(), { target: label }),
  };
}

/** Main Window の画面の DbRelayOs。 */
export const tauriDbRelay: DbRelayOs = {
  deliver: (label, tab, messages) =>
    invoke("detached_db_deliver", { label, tab, messages }),
  release: (tab) => invoke("db_attach", { tab }),
  focusMain: () => invoke("main_window_focus"),
  focusWindow: (label) => invoke("detached_window_focus", { label }),
  onFromDetached: (h) =>
    listen<{ label: string; tab: string; messages: FromDetachedDb[] }>(
      "db-from-detached",
      (e) => h(e.payload),
    ),
  onDbDetached: (h) =>
    listen<DbDetachedEvent>("db-detached", (e) => h(e.payload)),
  onCloseRequested: (h) =>
    listen<{ tab: string; label: string }>("db-detached-close", (e) =>
      h(e.payload),
    ),
};

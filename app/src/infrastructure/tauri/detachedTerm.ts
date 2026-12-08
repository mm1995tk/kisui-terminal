// Detached Window に置いた Terminal tab の中継（features/terminal/detachedRelay.ts）の、殻とのやりとりの本物（#609）。
// Tauri の殻（src-tauri/src/detached_term.rs）の命令と知らせ。設計は docs/design/detached-window.md の「Terminal tab を移す」。
//
// Detached Window の画面は、自分の Window 宛ての知らせだけを、自分のラベルを宛先に指定して受ける（宛先を指定しない listen は、
// ほかの Window 宛ての知らせも受け取る。同じ文書の「知らせの受け方の決まり」）。

import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type {
  DetachedTermOs,
  FromDetached,
  Refused,
  TermDetachedEvent,
  TermRelayOs,
  ToDetached,
} from "../../features/terminal/detachedRelay.ts";

/** Window `label`（この画面の Detached Window のラベル）の DetachedTermOs。 */
export function tauriDetachedTerm(label: string): DetachedTermOs {
  return {
    send: (messages) => invoke<Refused[]>("detached_term_send", { messages }),
    onMessages: (h) =>
      listen<ToDetached[]>("detached-window-term", (e) => h(e.payload), {
        target: label,
      }),
    onHeld: (h) =>
      listen("detached-window-term-held", () => h(), { target: label }),
    onClosePane: (h) =>
      listen("detached-window-close-pane", () => h(), { target: label }),
  };
}

/** Main Window の画面の TermRelayOs。 */
export const tauriTermRelay: TermRelayOs = {
  deliver: (label, messages) =>
    invoke("detached_term_deliver", { label, messages }),
  closeWindow: (label) => invoke("detached_window_close", { label }),
  onFromDetached: (h) =>
    listen<{ label: string; messages: FromDetached[] }>(
      "term-from-detached",
      (e) => h(e.payload),
    ),
  onTermDetached: (h) =>
    listen<TermDetachedEvent>("term-detached", (e) => h(e.payload)),
  onCloseRequested: (h) =>
    listen<{ machine: string; workspace: string; label: string }>(
      "term-detached-close",
      (e) => h(e.payload),
    ),
};

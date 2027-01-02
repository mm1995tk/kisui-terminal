// Detached Window に置いた Terminal tab の中継（app/desktop/src/features/serve_panes/detached_relay.ts）の、native 側とのやりとりの本物（#609）。
// Tauri の native 側（native/src/detached_term.rs）の命令と知らせ。設計は docs/design/detached-window.md の「Terminal tab を移す」。
//
// Detached Window の画面は、自分の Window 宛ての知らせだけを、自分のラベルを宛先に指定して受ける（宛先を指定しない listen は、
// ほかの Window 宛ての知らせも受け取る。同じ文書の「知らせの受け方の決まり」）。

import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type {
  FromDetached,
  RelayTab,
  TermDetachedEvent,
  TermRelayOs,
  ToDetached,
} from "../../features/serve_panes/detached_relay.ts";
import type {
  DetachedTermOs,
  Refused,
} from "../../features/serve_panes/detached_relay-client.ts";

/** Window `label`（この画面の Detached Window のラベル）にある Terminal tab `tab` の DetachedTermOs。 */
export function tauriDetachedTerm(
  label: string,
  { machine, workspace }: RelayTab,
): DetachedTermOs {
  return {
    send: (messages) =>
      invoke<Refused[]>("detached_term_send", { machine, workspace, messages }),
    onMessages: (h) =>
      listen<RelayTab & { messages: ToDetached[] }>(
        "detached-window-term",
        ({ payload: p }) => {
          // 同じ Window に並べた、ほかの Terminal tab のもの
          if (p.machine !== machine || p.workspace !== workspace) return;
          h(p.messages);
        },
        { target: label },
      ),
    onHeld: (h) =>
      listen("detached-window-term-held", () => h(), { target: label }),
  };
}

/** Main Window の画面の TermRelayOs。 */
export const tauriTermRelay: TermRelayOs = {
  deliver: (label, { machine, workspace }, messages) =>
    invoke("detached_term_deliver", { label, machine, workspace, messages }),
  release: ({ machine, workspace }) =>
    invoke("term_attach", { machine, workspace }),
  onFromDetached: (h) =>
    listen<RelayTab & { label: string; messages: FromDetached[] }>(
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

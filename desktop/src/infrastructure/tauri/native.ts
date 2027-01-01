// NativeApi の本物。Tauri のコマンドとイベントを呼ぶ。
import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type { ConfigMachine } from "../../features/sessions/machines.ts";
import type { GuiConfig, NativeApi } from "../../features/sessions/native.ts";

export const tauriNative: NativeApi = {
  listSshHosts: () => invoke<string[]>("list_ssh_hosts"),
  configGui: () => invoke<GuiConfig>("config_gui"),
  editMachine: (edit) =>
    invoke<ConfigMachine[]>("config_machine_edit", { edit }),
  editLocalTerminal: ({ startDir, shell }) =>
    invoke("config_local_terminal_edit", { startDir, shell }),
  connect: (id, target) => invoke("connect", { id, target }),
  send: (id, text) => invoke("send", { id, text }),
  disconnect: (id) => invoke("disconnect", { id }),
  installPlan: () => invoke("install_plan"),
  installRemote: (id, target) => invoke("install_remote", { id, target }),
  installCancel: (id) => invoke("install_cancel", { id }),
  askpassReply: (requestId, value) =>
    invoke("askpass_reply", { requestId, value }),
  onLine: (h) =>
    listen<{ id: string; line: string }>("shj-line", (e) => h(e.payload)),
  onClosed: (h) => listen("shj-closed", (e) => h(e.payload as never)),
  onAskpass: (h) => listen("askpass", (e) => h(e.payload as never)),
  onAskpassDone: (h) => listen<number>("askpass-done", (e) => h(e.payload)),
  onCloseRequest: (h) => listen("close-request", () => h()),
  windowClose: () => invoke("window_close"),
};

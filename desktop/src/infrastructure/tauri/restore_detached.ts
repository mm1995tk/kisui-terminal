// 前の起動で Detached Window にあったタブを開き直す（features/workspaces/restore_detached.ts）の、native 側とのやりとりの本物（#616）。
// native 側の命令は native/src/detached_place.rs。位置と大きさは native 側が持ち、画面には渡さない。
import { invoke } from "@tauri-apps/api/core";

import type {
  RestoreDetachedOs,
  SavedTab,
} from "../../features/workspaces/restore_detached.ts";

/** Main Window の画面の RestoreDetachedOs。 */
export const tauriRestoreDetached: RestoreDetachedOs = {
  saved: () => invoke<SavedTab[]>("detached_saved"),
  drop: (tab) => invoke("detached_saved_drop", { tab }),
};

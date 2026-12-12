// 前の起動で Detached Window にあったタブを開き直す（features/workspaces/restoreDetached.ts）の、殻とのやりとりの本物（#616）。
// 殻の命令は src-tauri/src/detached_place.rs。位置と大きさは殻が持ち、画面には渡さない。
import { invoke } from "@tauri-apps/api/core";

import type {
  RestoreDetachedOs,
  SavedTab,
} from "../../features/workspaces/restoreDetached.ts";

/** Main Window の画面の RestoreDetachedOs。 */
export const tauriRestoreDetached: RestoreDetachedOs = {
  saved: () => invoke<SavedTab[]>("detached_saved"),
  drop: (tab) => invoke("detached_saved_drop", { tab }),
};

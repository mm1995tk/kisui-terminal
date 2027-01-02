// UpdatesOs（features/updates/store.ts）の本物。新しい版を調べる・入れ替えるのは native 側（native/src/update.rs）。
import { invoke } from "@tauri-apps/api/core";

import type { UpdatesOs } from "../../features/updates/store.ts";

/** UpdatesOs の本物。native 側の `update_*` の命令を呼ぶ。 */
export const tauriUpdates: UpdatesOs = {
  check: () => invoke("update_check"),
  checkNow: () => invoke("update_check_now"),
  install: () => invoke("update_install"),
};

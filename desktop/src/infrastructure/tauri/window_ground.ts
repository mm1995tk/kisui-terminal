// WindowGroundOs（features/window_ground.ts）の本物。Tauri の native 側（native/src/window_ground.rs）の命令と知らせ。
import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type { WindowGroundOs } from "../../features/window_ground.ts";

/** Window `label`（この画面の Window のラベル）の WindowGroundOs。知らせは、自分の Window 宛てのものだけを受ける。 */
export function tauriWindowGround(label: string): WindowGroundOs {
  return {
    state: () => invoke("window_ground"),
    onFullscreen: (h) =>
      listen<boolean>("window-fullscreen", (e) => h(e.payload), {
        target: label,
      }),
    plates: (plates, vw, vh) => invoke("window_plates", { plates, vw, vh }),
    image: async () =>
      new Uint8Array(await invoke<ArrayBuffer>("window_image")),
  };
}

// SettingsOs（features/settings/controller.ts）の本物。設定ファイルを読み書きするのは Rust 側（config_settings.rs）。
import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import type { SettingsOs } from "../../features/settings/controller.ts";

/** SettingsOs の本物。 */
export const tauriSettings: SettingsOs = {
  read: () => invoke("config_settings"),
  write: (id, value) => invoke("config_setting_edit", { id, value }),
  writeShortcut: (key, command) =>
    invoke("config_shortcut_edit", { key, command }),
  sounds: () => invoke("notification_sounds"),
  restart: () => invoke("app_restart"),
};

/** 設定の画面で変えた設定の名前（どの Window の画面にも来る）。 */
export function onSettingWritten(h: (id: string) => void): Promise<unknown> {
  return listen<string>("setting-written", (e) => h(e.payload));
}

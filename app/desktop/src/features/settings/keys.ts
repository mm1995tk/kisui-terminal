// 設定の Dialog と、その Shortcut の Dialog の中のキーの判定。入力欄の中のキーは、入力欄が受ける。案内（place_keys.ts）がこれと合っていることは、app/desktop/tests/place_keys.ts が確かめる。
import type { KeyLike } from "../commands/gui_keys.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import { pickerKey, type PickerKey } from "../sessions/machine_list.ts";

/** 設定の Dialog の一覧のキーが表す動き。 */
export type SettingsKey =
  | PickerKey
  /** 選んでいる設定を、前・次の値にする */
  | { kind: "step"; by: 1 | -1 }
  /** 上から n 番目の区画へ移る（0 から） */
  | { kind: "section"; n: number }
  /** 選んでいる設定を、元の値に戻す */
  | { kind: "reset" }
  /** 再起動する */
  | { kind: "restart" };

/** 区画の数（番号のキーで移れる）。 */
export const SETTING_SECTIONS = 4;

const plain = (e: KeyLike) =>
  !e.ctrlKey && !e.metaKey && !e.altKey && !isComposingKey(e);

/** 設定の Dialog の一覧で押したキー。 */
export function settingsKey(e: KeyLike): SettingsKey | null {
  const k = pickerKey(e);
  if (k) return k;
  if (!plain(e)) return null;
  if (e.key === "h" || e.key === "ArrowLeft") return { kind: "step", by: -1 };
  if (e.key === "l" || e.key === "ArrowRight") return { kind: "step", by: 1 };
  if (e.key === "d") return { kind: "reset" };
  if (e.key === "R") return { kind: "restart" };
  const n = Number(e.key) - 1;
  return Number.isInteger(n) && n >= 0 && n < SETTING_SECTIONS
    ? { kind: "section", n }
    : null;
}

/** Shortcut の Dialog の一覧のキーが表す動き。 */
export type ShortcutsKey = PickerKey | { kind: "add" } | { kind: "remove" };

/** Shortcut の Dialog の一覧で押したキー。 */
export function shortcutsKey(e: KeyLike): ShortcutsKey | null {
  const k = pickerKey(e);
  if (k) return k;
  if (!plain(e)) return null;
  if (e.key === "a") return { kind: "add" };
  return e.key === "d" ? { kind: "remove" } : null;
}

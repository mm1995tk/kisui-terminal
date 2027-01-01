// macOS の Edit メニューのキー（Cmd+A・C・X・Z・Shift+Z）を、ターミナルが自分で受けたときの動き。
//
// ターミナルの字は WebView の選択ではないので、メニューに任せると、Cmd+A は見えない入力欄を選ぶだけになり、何も選んでいない
// Cmd+C は警告音が鳴る。

import { isComposingKey } from "#ui-kit/ime.ts";
import type { KeyLike } from "#desktop/features/commands/guiKeys.ts";

/** all：全部選ぶ。copy：選んである字をコピーする。nothing：ターミナルでは何もしない（音も鳴らさない） */
export type MacEditKey = "all" | "copy" | "nothing";

/**
 * キー e の動き。Edit メニューのキーでなければ undefined。
 * programTakesMouse は、中のプログラムがマウスを受けているか。その間は、クリックで選択を消せないので、全部選ばない。
 */
export function macEditKey(
  e: KeyLike,
  programTakesMouse: boolean,
): MacEditKey | undefined {
  if (isComposingKey(e) || !e.metaKey || e.ctrlKey || e.altKey)
    return undefined;
  const key = e.key.toLowerCase();
  if (key === "z") return "nothing";
  if (e.shiftKey) return undefined;
  switch (key) {
    case "a":
      return programTakesMouse ? "nothing" : "all";
    case "c":
      return "copy";
    case "x":
      return "nothing";
  }
  return undefined;
}

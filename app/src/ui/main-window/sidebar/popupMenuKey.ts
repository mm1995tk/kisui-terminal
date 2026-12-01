// PopupMenu（PopupMenu.tsx）が開いている間のキーが表す動き。画面の仕組み（Solid）に依らないので、node --test で確かめる。
import { isComposingKey } from "../../../features/commands/ime.ts";
import type { KeyLike } from "../../../features/commands/guiKeys.ts";

export type PopupMenuKey =
  /** メニューだけを閉じる（Esc） */
  | { kind: "close" }
  /** 選んでいる項目を動かす（↑ ↓。端では反対の端へ回る） */
  | { kind: "move"; to: "next" | "prev" }
  /** その項目に決める（項目の字。index は items の位置） */
  | { kind: "pick"; index: number };

/**
 * メニューが開いている間のキー。keys は項目ごとの字（無い項目は undefined。使えない項目の字は受けないよう、呼んだ側が undefined にして渡す）。
 * 字は大文字と小文字を分ける（b と B）。変換中のキーと、Ctrl・Cmd・Alt を重ねたものは受けない。Enter は、選んでいる項目のボタンが受ける。
 */
export function popupMenuKey(
  e: KeyLike,
  keys: readonly (string | undefined)[],
): PopupMenuKey | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.key === "Escape") return { kind: "close" };
  if (e.key === "ArrowDown") return { kind: "move", to: "next" };
  if (e.key === "ArrowUp") return { kind: "move", to: "prev" };
  const index = keys.findIndex((k) => k !== undefined && k === e.key);
  return index >= 0 ? { kind: "pick", index } : null;
}

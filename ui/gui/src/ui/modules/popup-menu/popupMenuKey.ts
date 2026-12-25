// PopupMenu（PopupMenu.tsx）が開いている間のキーが表す動き。画面の仕組み（Solid）に依らないので、node --test で確かめる。
import { isComposingKey } from "../../../features/commands/ime.ts";
import type { KeyLike } from "../../../features/commands/guiKeys.ts";

export type PopupMenuKey =
  /** メニューだけを閉じる（Esc） */
  | { kind: "close" }
  /** 選んでいる項目を動かす（↑ ↓。端では反対の端へ回る） */
  | { kind: "move"; to: "next" | "prev" };

/**
 * メニューが開いている間のキー。変換中のキーと、Ctrl・Cmd・Alt を重ねたものは受けない。Enter は、選んでいる項目のボタンが受ける。
 */
export function popupMenuKey(e: KeyLike): PopupMenuKey | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.key === "Escape") return { kind: "close" };
  if (e.key === "ArrowDown") return { kind: "move", to: "next" };
  if (e.key === "ArrowUp") return { kind: "move", to: "prev" };
  return null;
}

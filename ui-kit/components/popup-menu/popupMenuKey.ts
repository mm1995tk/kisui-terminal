// PopupMenu（PopupMenu.tsx）が開いている間のキーが表す動き。画面の仕組み（Solid）に依らない。
import { isComposingKey } from "../../ime.ts";
import type { ConfirmKeyLike } from "../confirm/confirmKey.ts";

export type PopupMenuKey =
  /** メニューだけを閉じる（Esc） */
  | { kind: "close" }
  /** 選んでいる項目を動かす（↑ ↓。端では反対の端へ回る） */
  | { kind: "move"; to: "next" | "prev" };

/**
 * メニューが開いている間のキー。変換中のキーと、Ctrl・Cmd・Alt を重ねたものは受けない。Enter は、選んでいる項目のボタンが受ける。
 */
export function popupMenuKey(e: ConfirmKeyLike): PopupMenuKey | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.key === "Escape") return { kind: "close" };
  if (e.key === "ArrowDown") return { kind: "move", to: "next" };
  if (e.key === "ArrowUp") return { kind: "move", to: "prev" };
  return null;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const key = (
    k: string,
    mods: Partial<ConfirmKeyLike> = {},
  ): ConfirmKeyLike => ({
    key: k,
    ctrlKey: false,
    altKey: false,
    metaKey: false,
    ...mods,
  });

  describe("メニュー（PopupMenu）が開いている間のキー", () => {
    it("Esc で閉じ、↓ ↑ で選んでいる項目を動かす", () => {
      expect(popupMenuKey(key("Escape"))).toStrictEqual({ kind: "close" });
      expect(popupMenuKey(key("ArrowDown"))).toStrictEqual({
        kind: "move",
        to: "next",
      });
      expect(popupMenuKey(key("ArrowUp"))).toStrictEqual({
        kind: "move",
        to: "prev",
      });
    });

    it("Enter は受けない（選んでいる項目のボタンが受ける）。字も受けない", () => {
      for (const k of ["Enter", "t", "j", "Tab"])
        expect(popupMenuKey(key(k)), k).toBeNull();
    });

    it("Ctrl・Cmd・Alt を重ねたものと、変換中のキーは受けない", () => {
      expect(popupMenuKey(key("ArrowDown", { metaKey: true }))).toBeNull();
      expect(popupMenuKey(key("ArrowDown", { ctrlKey: true }))).toBeNull();
      expect(popupMenuKey(key("Escape", { altKey: true }))).toBeNull();
      expect(popupMenuKey(key("Escape", { isComposing: true }))).toBeNull();
      expect(popupMenuKey(key("Escape", { keyCode: 229 }))).toBeNull();
    });
  });
}

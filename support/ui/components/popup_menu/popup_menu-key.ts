// PopupMenu（popup_menu.tsx）が開いている間のキーが表す動き。画面の仕組み（Solid）に依らない。
import { isComposingKey } from "../../ime.ts";
import type { ConfirmKeyLike } from "../confirm/confirm-key.ts";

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
  const { expect, it } = import.meta.vitest;

  const press = (key: string, mods: Partial<ConfirmKeyLike> = {}) =>
    popupMenuKey({
      key,
      ctrlKey: false,
      altKey: false,
      metaKey: false,
      ...mods,
    });

  it("メニューは Esc で閉じ、↓ ↑ で選んでいる項目を動かす", () => {
    expect(press("Escape")).toStrictEqual({ kind: "close" });
    expect(press("ArrowDown")).toStrictEqual({ kind: "move", to: "next" });
    expect(press("ArrowUp")).toStrictEqual({ kind: "move", to: "prev" });
  });

  it("Enter（選んでいる項目のボタンが受ける）・字・Ctrl・Cmd・Alt を重ねたもの・変換中のキーは受けない", () => {
    for (const key of ["Enter", "t", "j", "Tab"])
      expect(press(key), key).toBeNull();
    for (const mods of [
      { metaKey: true },
      { ctrlKey: true },
      { altKey: true },
      { isComposing: true },
    ])
      expect(press("Escape", mods), Object.keys(mods)[0]).toBeNull();
  });
}

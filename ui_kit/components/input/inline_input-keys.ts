// その場の入力欄（input.tsx の InlineInput）のキー。Enter で決め、Esc でやめる。
// かな漢字変換のキー（変換を確定する Enter・取り消す Esc を含む）は何もしない。見分け方は ime.ts の isComposingKey。

import { type ComposingKeyLike, isComposingKey } from "../../ime.ts";

/** その場の入力欄のキーでする操作。submit は決める、cancel はやめる */
export type InlineKeyAction = "submit" | "cancel";

/** 押したキーの操作を返す。Enter は決める、Esc はやめる。かな漢字変換のキーとほかのキーは null（何もしない） */
export function inlineKeyAction(e: ComposingKeyLike): InlineKeyAction | null {
  if (isComposingKey(e)) return null;
  if (e.key === "Enter") return "submit";
  if (e.key === "Escape") return "cancel";
  return null;
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it("Enter で決め、Esc でやめる。ほかのキーと、変換のキーでは何もしない", () => {
    expect(inlineKeyAction({ key: "Enter" })).toBe("submit");
    expect(inlineKeyAction({ key: "Escape" })).toBe("cancel");
    for (const e of [
      { key: "a" },
      { key: "Tab" },
      { key: "Enter", isComposing: true },
      { key: "Escape", isComposing: true },
    ])
      expect(inlineKeyAction(e), e.key).toBeNull();
  });
}

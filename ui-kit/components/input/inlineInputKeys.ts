// その場の入力欄（InlineInput.tsx）のキー。Enter で決め、Esc でやめる。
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
  const { expect, test } = import.meta.vitest;

  test("Enter で決め、Esc でやめる", () => {
    expect(inlineKeyAction({ key: "Enter" })).toBe("submit");
    expect(inlineKeyAction({ key: "Escape" })).toBe("cancel");
  });

  test("変換の途中の Enter・Esc は何もしない", () => {
    expect(inlineKeyAction({ key: "Enter", isComposing: true })).toBeNull();
    expect(inlineKeyAction({ key: "Escape", isComposing: true })).toBeNull();
  });

  test("ほかのキーは何もしない", () => {
    expect(inlineKeyAction({ key: "a" })).toBeNull();
    expect(inlineKeyAction({ key: "Tab" })).toBeNull();
  });

  test("変換を確定する Enter が keyCode 229・Process で来ても、決めない", () => {
    expect(inlineKeyAction({ key: "Enter", keyCode: 229 })).toBeNull();
    expect(inlineKeyAction({ key: "Process", keyCode: 13 })).toBeNull();
    expect(inlineKeyAction({ key: "Enter", keyCode: 13 })).toBe("submit");
  });
}

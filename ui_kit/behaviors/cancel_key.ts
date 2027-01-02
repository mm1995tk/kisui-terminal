// Dialog を Esc で閉じるキーの判定。DOM を使わない。

import { type ComposingKeyLike, isComposingKey } from "../ime.ts";

/** Dialog を閉じる Esc：かな漢字変換の Esc（変換の取り消し）は除く。 */
export function isCancelKey(e: ComposingKeyLike): boolean {
  return e.key === "Escape" && !isComposingKey(e);
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it("Dialog は Esc で閉じる。変換を取り消す Esc と、ほかのキーでは閉じない", () => {
    expect(isCancelKey({ key: "Escape", isComposing: false })).toBe(true);
    expect(isCancelKey({ key: "Escape", isComposing: true })).toBe(false);
    expect(isCancelKey({ key: "Enter", isComposing: false })).toBe(false);
  });
}

// Dialog を Esc で閉じるキーの判定。DOM を使わない。

import { type ComposingKeyLike, isComposingKey } from "../ime.ts";

/** Dialog を閉じる Esc：かな漢字変換の Esc（変換の取り消し）は除く。 */
export function isCancelKey(e: ComposingKeyLike): boolean {
  return e.key === "Escape" && !isComposingKey(e);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("Dialog を閉じるキー", () => {
    it("Esc で閉じる", () => {
      expect(isCancelKey({ key: "Escape", isComposing: false })).toBe(true);
    });
    it("変換中の Esc と、ほかのキーでは閉じない", () => {
      expect(isCancelKey({ key: "Escape", isComposing: true })).toBe(false);
      expect(isCancelKey({ key: "Enter", isComposing: false })).toBe(false);
    });
    it("変換を取り消す Esc が keyCode 229 で来ても閉じない（macOS の WKWebView）", () => {
      expect(isCancelKey({ key: "Escape", keyCode: 229 })).toBe(false);
    });
  });
}

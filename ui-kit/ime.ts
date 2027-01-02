// かな漢字変換（IME）のキーの判定。Dialog（desktop/src）のキーを見る場所は、すべてこの isComposingKey で変換のキーを除く。
//
// e.isComposing だけでは足りない。macOS の WKWebView は、変換を確定する Enter の keydown が compositionend の後に来て、
// isComposing が false・keyCode が 229（key が Process）になることがある。isComposing だけを見ると、この Enter で
// 入力そのもの（名前を決める・URL を開くなど）まで確定してしまう（#172 で 1 か所だけ直し、#298 で全体をここにまとめた）。
//
// 新しく入力欄やキーの判定を足すときも、e.isComposing や e.keyCode を直に読まず、isComposingKey を使う。
// ime.ts の外で isComposing・keyCode を読むと oxlint が止め（oxlint.config.ts）、Enter・Esc を見るファイルが isComposingKey を
// 呼ぶことは tools/checks/window/composingKey.test.ts が確かめる。DOM には触らない。

/** KeyboardEvent のうち、変換のキーかを見分けるのに使う項目。 */
export interface ComposingKeyLike {
  key: string;
  isComposing?: boolean;
  keyCode?: number;
}

/**
 * キー e が、かな漢字変換のためのキー（変換中のキーと、変換を確定する Enter・取り消す Esc）か。
 * 当たるなら、入力欄の確定・取り消しや、Dialog のキーの割り当てに使わない。
 */
export function isComposingKey(e: ComposingKeyLike): boolean {
  return !!e.isComposing || e.key === "Process" || e.keyCode === 229;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("isComposingKey", () => {
    it("変換中のキー（isComposing）は変換のキー", () => {
      expect(isComposingKey({ key: "Enter", isComposing: true })).toBe(true);
      expect(isComposingKey({ key: "Escape", isComposing: true })).toBe(true);
      expect(isComposingKey({ key: "a", isComposing: true })).toBe(true);
    });

    it("compositionend の後に keyCode 229 で来る、変換を確定する Enter も変換のキー（macOS の WKWebView）", () => {
      expect(
        isComposingKey({ key: "Enter", isComposing: false, keyCode: 229 }),
      ).toBe(true);
      expect(isComposingKey({ key: "Enter", keyCode: 229 })).toBe(true);
    });

    it("key が Process のキーも変換のキー", () => {
      expect(isComposingKey({ key: "Process", keyCode: 13 })).toBe(true);
      expect(isComposingKey({ key: "Process" })).toBe(true);
    });

    it("変換をしていない Enter・Esc・字は変換のキーではない", () => {
      expect(isComposingKey({ key: "Enter" })).toBe(false);
      expect(isComposingKey({ key: "Enter", keyCode: 13 })).toBe(false);
      expect(
        isComposingKey({ key: "Escape", isComposing: false, keyCode: 27 }),
      ).toBe(false);
      expect(isComposingKey({ key: "a", keyCode: 65 })).toBe(false);
    });
  });
}

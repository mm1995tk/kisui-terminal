import { describe, expect, it } from "vitest";

import { isCancelKey } from "./cancelKey.ts";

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

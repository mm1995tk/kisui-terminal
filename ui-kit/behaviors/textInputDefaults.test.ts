import { describe, expect, it } from "vitest";
import {
  applyTextInputDefaults,
  type AttrTarget,
} from "./textInputDefaults.ts";

function fakeEl(init: Record<string, string> = {}): AttrTarget & {
  attrs: Map<string, string>;
} {
  const attrs = new Map(Object.entries(init));
  return {
    attrs,
    hasAttribute: (n) => attrs.has(n),
    setAttribute: (n, v) => void attrs.set(n, v),
  };
}

describe("applyTextInputDefaults", () => {
  it("属性の無い欄に、大文字化・自動修正・スペルチェックを切る属性を付ける", () => {
    const el = fakeEl();
    applyTextInputDefaults(el);
    expect(el.attrs.get("autocapitalize")).toBe("off");
    expect(el.attrs.get("autocorrect")).toBe("off");
    expect(el.attrs.get("spellcheck")).toBe("false");
  });

  it("欄が自分で付けた属性は上書きしない", () => {
    const el = fakeEl({ autocapitalize: "sentences", spellcheck: "true" });
    applyTextInputDefaults(el);
    expect(el.attrs.get("autocapitalize")).toBe("sentences");
    expect(el.attrs.get("spellcheck")).toBe("true");
    expect(el.attrs.get("autocorrect")).toBe("off");
  });
});

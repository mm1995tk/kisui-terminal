import { describe, expect, it } from "vitest";

import { nextTabAfterClose } from "./switcherTabActions.ts";

const items = [{ key: "a" }, { key: "b" }, { key: "c" }];

describe("タブを閉じたあとに選ぶタブ", () => {
  it("隣（下）のタブを選び、一番下なら前のタブを選ぶ", () => {
    expect(nextTabAfterClose(items, "a")).toBe("b");
    expect(nextTabAfterClose(items, "b")).toBe("c");
    expect(nextTabAfterClose(items, "c")).toBe("b");
  });

  it("ほかにタブが無いか、閉じるタブが無ければ選ばない", () => {
    expect(nextTabAfterClose([{ key: "a" }], "a")).toBeUndefined();
    expect(nextTabAfterClose(items, "z")).toBeUndefined();
  });
});

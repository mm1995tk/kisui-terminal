import { describe, expect, it } from "vitest";

import type { TabItem } from "../../../../features/workspaces/rows.ts";
import {
  type Hold,
  dropTarget,
  holdItems,
  startPos,
  stepPos,
} from "./switcherHold.ts";

const tab = (key: string): TabItem => ({ key, title: key }) as TabItem;
const items = (...keys: string[]) => keys.map(tab);
// ワークスペース "a" の b（2 番目）をつかんだ
const hold: Hold = { tab: tab("b"), from: "a", index: 1 };

describe("つかんだタブの入る位置", () => {
  it("別のワークスペースへ移ると一番後ろ、つかんだときのワークスペースへ戻ると元の位置", () => {
    expect(startPos(hold, "z", items("x", "y"))).toBe(2);
    expect(startPos(hold, "z", items())).toBe(0);
    expect(startPos(hold, "a", items("a1", "b", "c"))).toBe(1);
  });

  it("1 つずつ動かし、端では止まる", () => {
    expect(stepPos(1, "next", 3)).toBe(2);
    expect(stepPos(3, "next", 3)).toBe(3);
    expect(stepPos(1, "prev", 3)).toBe(0);
    expect(stepPos(0, "prev", 3)).toBe(0);
  });

  it("右の列には、つかんだタブを入る位置に出す", () => {
    const keys = (xs: TabItem[]) => xs.map((t) => t.key);
    expect(keys(holdItems(items("a1", "b", "c"), hold, 1))).toStrictEqual([
      "a1",
      "b",
      "c",
    ]);
    expect(keys(holdItems(items("a1", "b", "c"), hold, 2))).toStrictEqual([
      "a1",
      "c",
      "b",
    ]);
    expect(keys(holdItems(items("x", "y"), hold, 2))).toStrictEqual([
      "x",
      "y",
      "b",
    ]);
    expect(keys(holdItems(items(), hold, 0))).toStrictEqual(["b"]);
  });
});

describe("落とす先", () => {
  it("別のワークスペースの一番後ろへ", () => {
    expect(dropTarget(hold, "z", items("x", "y"), 2)).toStrictEqual({
      gws: "z",
      before: null,
    });
  });

  it("入る位置のタブの前へ（j → l → k）", () => {
    expect(dropTarget(hold, "z", items("x", "y"), 1)).toStrictEqual({
      gws: "z",
      before: "y",
    });
    expect(dropTarget(hold, "z", items("x", "y"), 0)).toStrictEqual({
      gws: "z",
      before: "x",
    });
  });

  it("つかんだときのワークスペースの元の位置のままなら、何も変えない", () => {
    expect(dropTarget(hold, "a", items("a1", "b", "c"), 1)).toBeNull();
  });

  it("つかんだときのワークスペースの中でも、位置が変わっていれば動かす", () => {
    expect(dropTarget(hold, "a", items("a1", "b", "c"), 2)).toStrictEqual({
      gws: "a",
      before: null,
    });
    expect(dropTarget(hold, "a", items("a1", "b", "c"), 0)).toStrictEqual({
      gws: "a",
      before: "a1",
    });
  });
});

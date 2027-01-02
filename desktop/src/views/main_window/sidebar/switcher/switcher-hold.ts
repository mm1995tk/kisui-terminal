// Workspace switcher（create_switcher.ts）で、キーでタブをつかんで別のワークスペースへ移す間の状態（m → j k h l → Enter。#332）。
// つかんでいる間は、並びを変えない。右の列に「つかんだタブが入る位置」を出して見せるだけで、落とすと初めて、呼んだ側が動かす（ドラッグと同じ onTabMove）。
// 位置の計算は DOM も Solid も使わない関数。

import { createSignal } from "solid-js";

import type { TabItem } from "../../../../features/workspaces/rows.ts";

/** つかんでいるタブ。from・index は、つかんだときのワークスペースと位置（やめたら・元に戻ったら、ここへ戻す）。 */
export interface Hold {
  tab: TabItem;
  from: string;
  /** つかんだときの位置（つかんだタブを除いた並びでの、入る位置でもある） */
  index: number;
}

/** 並びからつかんだタブを除いたもの（つかんだタブの入る位置は、この並びの何番目の前かで数える）。 */
export function without<T extends { key: string }>(
  items: readonly T[],
  key: string,
): T[] {
  return items.filter((t) => t.key !== key);
}

/** 移す先のワークスペースを選んだときの、入る位置（元のワークスペースなら元の位置、別なら一番後ろ）。items はそのワークスペースのタブ。 */
export function startPos(
  hold: Hold,
  gws: string,
  items: readonly { key: string }[],
): number {
  return gws === hold.from ? hold.index : without(items, hold.tab.key).length;
}

/** 入る位置を 1 つ動かす（端では止まる）。count は、つかんだタブを除いたタブの数。 */
export function stepPos(pos: number, to: "next" | "prev", count: number) {
  return Math.min(count, Math.max(0, pos + (to === "next" ? 1 : -1)));
}

/** 右の列に出すタブ。つかんだタブを、入る位置に出す。 */
export function holdItems(
  items: readonly TabItem[],
  hold: Hold,
  pos: number,
): TabItem[] {
  const rest = without(items, hold.tab.key);
  const at = Math.min(Math.max(0, pos), rest.length);
  return [...rest.slice(0, at), hold.tab, ...rest.slice(at)];
}

/**
 * 落としたときに動かす先。ワークスペース gws の、before のタブの前（一番後ろなら null）。
 * 元のワークスペースの元の位置のままなら、何も変えないので null を返す。
 */
export function dropTarget(
  hold: Hold,
  gws: string,
  items: readonly { key: string }[],
  pos: number,
): { gws: string; before: string | null } | null {
  if (gws === hold.from && pos === hold.index) return null;
  return {
    gws,
    before: without(items, hold.tab.key)[pos]?.key ?? null,
  };
}

/** つかんでいる間の状態（held・pos）。並びは持たない。 */
export function createSwitcherHold() {
  const [held, setHeld] = createSignal<Hold>();
  const [pos, setPos] = createSignal(0);
  return {
    held,
    pos,
    setPos,
    /** つかむ（入る位置は、今の位置から） */
    start(tab: TabItem, from: string, index: number) {
      setPos(index);
      setHeld({ tab, from, index });
    },
    /** つかむのをやめる（元の所へ戻すのは呼んだ側） */
    stop: () => setHeld(undefined),
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}

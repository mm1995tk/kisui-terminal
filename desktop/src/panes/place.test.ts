// Pane と Pane border の場所の計算（place.ts）を確かめる。
import { describe, expect, it } from "vitest";

import {
  barPlace,
  behindOf,
  draggedRatio,
  keepOrder,
  OTHERS_HEIGHT,
  panePlace,
} from "./place.ts";
import { layoutBars, layoutRects, type PaneLayout } from "./tree.ts";

/** 左に a、右の上に b、右の下に c。 */
const tree: PaneLayout = {
  dir: "right",
  ratio: 0.25,
  a: { pane: "a" },
  b: { dir: "down", ratio: 0.5, a: { pane: "b" }, b: { pane: "c" } },
};
const rects = layoutRects(tree);

describe("panePlace", () => {
  it("隣と接する縁だけ、すき間の半分を引く", () => {
    expect(panePlace(rects, "a", false, 8)).toStrictEqual({
      left: "calc(0% + 0px)",
      top: "calc(0% + 0px)",
      width: "calc(25% - 4px)",
      height: "calc(100% - 0px)",
    });
    expect(panePlace(rects, "c", false, 8)).toStrictEqual({
      left: "calc(25% + 4px)",
      top: "calc(50% + 4px)",
      width: "calc(75% - 4px)",
      height: "calc(50% - 4px)",
    });
  });

  it("両側に隣があれば、両側から引く", () => {
    const row = layoutRects({
      dir: "right",
      ratio: 0.25,
      a: { pane: "a" },
      b: { dir: "right", ratio: 0.5, a: { pane: "b" }, b: { pane: "c" } },
    });
    expect(panePlace(row, "b", false, 8).width).toBe("calc(37.5% - 8px)");
  });

  it("1 つだけのときは全体に広げ、木に無い Pane は出さない", () => {
    const one = layoutRects({ pane: "a" });
    expect(panePlace(one, "a", false, 8)).toStrictEqual({ inset: "0" });
    expect(panePlace(one, "a", true, 8)).toStrictEqual({ inset: "0" });
    expect(panePlace(rects, "x", false, 8)).toStrictEqual({ display: "none" });
  });

  it("1 つだけを出しているときは、隠している数を出す行を上に空けて広げる", () => {
    expect(panePlace(rects, "b", true, 8)).toStrictEqual({
      inset: `${OTHERS_HEIGHT}px 0 0`,
    });
  });
});

describe("behindOf", () => {
  const [a, b, c] = [{ id: "a" }, { id: "b" }, { id: "c" }];

  it("残している Tab が無ければ、どの Pane も出している Tab のもの（Tab を読むたびに作り直して渡しても）", () => {
    expect(behindOf({ panes: [a] }, [], a)).toBeUndefined();
    expect(behindOf({ panes: [] }, [], a)).toBeUndefined();
  });

  it("残している Tab だけにある Pane は、その Tab のもの。出している Tab にもあれば、出している Tab のもの", () => {
    const behind = [{ panes: [b] }, { panes: [a, c] }];
    expect(behindOf({ panes: [a] }, behind, b)).toBe(behind[0]);
    expect(behindOf({ panes: [a] }, behind, c)).toBe(behind[1]);
    expect(behindOf({ panes: [a] }, behind, a)).toBeUndefined();
  });
});

describe("keepOrder", () => {
  it("残るものは前の順のまま、増えたものは後ろに足し、重なったものは 1 つにする", () => {
    expect(keepOrder(["a", "b", "c"], ["c", "d", "a", "d"])).toStrictEqual([
      "a",
      "c",
      "d",
    ]);
    expect(keepOrder([], ["b", "a"])).toStrictEqual(["b", "a"]);
  });
});

describe("barPlace", () => {
  const [right, down] = layoutBars(tree);

  it("つまみは、すき間の真ん中に重なる", () => {
    expect(barPlace(right, 8)).toStrictEqual({
      left: "calc(25% - 4px)",
      top: "0%",
      width: "8px",
      height: "100%",
    });
    expect(barPlace(down, 8)).toStrictEqual({
      left: "25%",
      top: "calc(50% - 4px)",
      width: "75%",
      height: "8px",
    });
  });

  it("すき間が 0 でも、つかめる幅を残す", () => {
    expect(barPlace(right, 0).width).toBe("6px");
    expect(barPlace(right, 0).left).toBe("calc(25% - 3px)");
  });
});

describe("draggedRatio", () => {
  const [right, down] = layoutBars(tree);
  const size = { width: 1000, height: 400 };

  it("動かした px を、その節の幅か高さに対する割合にして足す", () => {
    expect(draggedRatio(right, size, { x: 100, y: 50 })).toBe(0.35);
    expect(draggedRatio(down, size, { x: 100, y: -100 })).toBe(0.25);
  });

  it("まだ大きさが無くても、数になる", () => {
    const none = { width: 0, height: 0 };
    expect(draggedRatio(right, none, { x: 0, y: 0 })).toBe(0.25);
  });
});

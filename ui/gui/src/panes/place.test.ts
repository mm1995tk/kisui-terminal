// Pane と Pane border の場所の計算（place.ts）を確かめる。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.deepEqual(panePlace(rects, "a", false, 8), {
      left: "calc(0% + 0px)",
      top: "calc(0% + 0px)",
      width: "calc(25% - 4px)",
      height: "calc(100% - 0px)",
    });
    assert.deepEqual(panePlace(rects, "c", false, 8), {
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
    assert.equal(panePlace(row, "b", false, 8).width, "calc(37.5% - 8px)");
  });

  it("1 つだけのときは全体に広げ、木に無い Pane は出さない", () => {
    const one = layoutRects({ pane: "a" });
    assert.deepEqual(panePlace(one, "a", false, 8), { inset: "0" });
    assert.deepEqual(panePlace(one, "a", true, 8), { inset: "0" });
    assert.deepEqual(panePlace(rects, "x", false, 8), { display: "none" });
  });

  it("1 つだけを出しているときは、隠している数を出す行を上に空けて広げる", () => {
    assert.deepEqual(panePlace(rects, "b", true, 8), {
      inset: `${OTHERS_HEIGHT}px 0 0`,
    });
  });
});

describe("behindOf", () => {
  const [a, b, c] = [{ id: "a" }, { id: "b" }, { id: "c" }];

  it("残している Tab が無ければ、どの Pane も出している Tab のもの（Tab を読むたびに作り直して渡しても）", () => {
    assert.equal(behindOf({ panes: [a] }, [], a), undefined);
    assert.equal(behindOf({ panes: [] }, [], a), undefined);
  });

  it("残している Tab だけにある Pane は、その Tab のもの。出している Tab にもあれば、出している Tab のもの", () => {
    const behind = [{ panes: [b] }, { panes: [a, c] }];
    assert.equal(behindOf({ panes: [a] }, behind, b), behind[0]);
    assert.equal(behindOf({ panes: [a] }, behind, c), behind[1]);
    assert.equal(behindOf({ panes: [a] }, behind, a), undefined);
  });
});

describe("keepOrder", () => {
  it("残るものは前の順のまま、増えたものは後ろに足し、重なったものは 1 つにする", () => {
    assert.deepEqual(keepOrder(["a", "b", "c"], ["c", "d", "a", "d"]), [
      "a",
      "c",
      "d",
    ]);
    assert.deepEqual(keepOrder([], ["b", "a"]), ["b", "a"]);
  });
});

describe("barPlace", () => {
  const [right, down] = layoutBars(tree);

  it("つまみは、すき間の真ん中に重なる", () => {
    assert.deepEqual(barPlace(right, 8), {
      left: "calc(25% - 4px)",
      top: "0%",
      width: "8px",
      height: "100%",
    });
    assert.deepEqual(barPlace(down, 8), {
      left: "25%",
      top: "calc(50% - 4px)",
      width: "75%",
      height: "8px",
    });
  });

  it("すき間が 0 でも、つかめる幅を残す", () => {
    assert.equal(barPlace(right, 0).width, "6px");
    assert.equal(barPlace(right, 0).left, "calc(25% - 3px)");
  });
});

describe("draggedRatio", () => {
  const [right, down] = layoutBars(tree);
  const size = { width: 1000, height: 400 };

  it("動かした px を、その節の幅か高さに対する割合にして足す", () => {
    assert.equal(draggedRatio(right, size, { x: 100, y: 50 }), 0.35);
    assert.equal(draggedRatio(down, size, { x: 100, y: -100 }), 0.25);
  });

  it("まだ大きさが無くても、数になる", () => {
    const none = { width: 0, height: 0 };
    assert.equal(draggedRatio(right, none, { x: 0, y: 0 }), 0.25);
  });
});

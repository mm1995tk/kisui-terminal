import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  fitFloat,
  FLOAT_MIN,
  fromFloat,
  nudgeFloat,
  wholeBorder,
} from "./float.ts";
import { keepPanes, layoutBars, layoutRects, type PaneLayout } from "./tree.ts";

const p = (pane: string): PaneLayout => ({ pane });
const split = (
  dir: "right" | "down",
  a: PaneLayout,
  b: PaneLayout,
): PaneLayout => ({ dir, ratio: 0.5, a, b });

describe("浮かせた Pane の場所", () => {
  it("はみ出したら、大きさを変えずに内側へ戻す", () => {
    assert.deepEqual(fitFloat({ x: 0.9, y: -0.2, w: 0.5, h: 0.5 }), {
      x: 0.5,
      y: 0,
      w: 0.5,
      h: 0.5,
    });
  });

  it("小さすぎる・大きすぎる大きさは、範囲に収める", () => {
    assert.deepEqual(fitFloat({ x: 0, y: 0, w: 0.01, h: 2 }), {
      x: 0,
      y: 0,
      w: FLOAT_MIN,
      h: 1,
    });
  });

  it("キーで大きさを変えても、左上は動かず、並びの端で止まる", () => {
    const at = { x: 0.5, y: 0.5, w: 0.4, h: 0.4 };
    assert.ok(nudgeFloat(at, "left", 1).w < at.w);
    assert.ok(nudgeFloat(at, "up", 1).h < at.h);
    assert.deepEqual(nudgeFloat(at, "right", 100), { ...at, w: 0.5 });
    assert.deepEqual(nudgeFloat(at, "down", 100), { ...at, h: 0.5 });
  });

  it("向きの側にある、いちばん近い Pane を選ぶ", () => {
    const rects = layoutRects(
      split("right", p("a"), split("down", p("b"), p("c"))),
    );
    const at = { x: 0.5, y: 0.45, w: 0.4, h: 0.5 };
    assert.equal(fromFloat(rects, at, "left"), "a");
    assert.equal(fromFloat(rects, at, "up"), "b");
    assert.equal(fromFloat(rects, { ...at, x: 0.6 }, "right"), undefined);
  });
});

describe("外した木の Pane border を、元の木で指す", () => {
  // a | (f / b) / c
  const whole = split(
    "right",
    p("a"),
    split("down", split("down", p("f"), p("b")), p("c")),
  );

  it("B 側の左上が外した Pane なら、その Pane が key になる", () => {
    const bars = layoutBars(keepPanes(whole, (id) => id !== "f"));
    assert.deepEqual(
      bars.map((b) => [b.key, wholeBorder(whole, "f", b.key)]),
      [
        ["b", "f"],
        ["c", "c"],
      ],
    );
  });

  it("無い key は undefined", () => {
    assert.equal(wholeBorder(whole, "f", "a"), undefined);
  });
});

// 移っている途中の状態の変わり方（moving.ts）のテスト
import { describe, expect, it } from "vitest";

import { stepMoving, type Move, type Moving } from "./moving.ts";

const move = (id: string, over: Partial<Move> = {}): Move => ({
  to: { target: "local", id },
  takesKeys: true,
  hidden: [],
  ...over,
});
/** 移ると頼んだあとの、待っている移動 */
const asked = (now: Moving, m: Move): Move =>
  stepMoving(now, { kind: "asked", move: m }).now!;
const hiddenIn = (gid: string): Move["hidden"][number] => ({
  gid,
  page: { kind: "browser", id: `b-${gid}` },
});

describe("stepMoving", () => {
  it("待っている移動は 1 つだけで、後から頼んだものが代わる。代わられた移動の返事は、何も起こさない", () => {
    const b = asked(null, move("b"));
    const c = asked(b, move("c"));
    expect(c.to.id).toBe("c");
    for (const kind of ["accepted", "failed"] as const)
      expect(stepMoving(c, { kind, of: b })).toStrictEqual({
        now: c,
        dropKeys: false,
        showAgain: [],
        mine: false,
      });
    expect(stepMoving(c, { kind: "accepted", of: c }).now).toBeNull();
  });

  it("同じ所へ頼み直しても、前に頼んだ分の返事とは見分ける", () => {
    const first = asked(null, move("b"));
    const again = asked(first, move("b"));
    expect(stepMoving(again, { kind: "accepted", of: first }).mine).toBe(false);
  });

  it("打たれたキーは、移れなかった・やめた・キーを向けない移動に代わられたときに捨てる", () => {
    const b = asked(null, move("b"));
    const drops = (e: Parameters<typeof stepMoving>[1]) =>
      stepMoving(b, e).dropKeys;
    expect(drops({ kind: "accepted", of: b })).toBe(false);
    expect(drops({ kind: "asked", move: move("c") })).toBe(false);
    expect(
      drops({ kind: "asked", move: move("c", { takesKeys: false }) }),
    ).toBe(true);
    expect(drops({ kind: "failed", of: b })).toBe(true);
    expect(drops({ kind: "canceled" })).toBe(true);
    expect(stepMoving(null, { kind: "canceled" }).dropKeys).toBe(false);
  });

  it("隠したページは、移れなかったときだけまた出す。代わりの移動は、前の移動が隠した分も引き継ぐ", () => {
    const b = asked(null, move("b", { hidden: [hiddenIn("g1")] }));
    const c = asked(b, move("c", { hidden: [hiddenIn("g2")] }));
    const again = (e: Parameters<typeof stepMoving>[1]) =>
      stepMoving(c, e).showAgain.map((h) => h.gid);
    expect(again({ kind: "failed", of: c })).toStrictEqual(["g1", "g2"]);
    expect(again({ kind: "accepted", of: c })).toStrictEqual([]);
    expect(again({ kind: "canceled" })).toStrictEqual([]);
  });
});

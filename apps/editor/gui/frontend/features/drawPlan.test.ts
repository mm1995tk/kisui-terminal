import { describe, expect, it } from "vitest";

import { planDraw } from "./drawPlan.ts";

// 1 行 14px、かたまりは 50 行なので 700px
const plan = (top: number, down: boolean, total = 10_000) =>
  planDraw({ top, height: 700, down }, total, 14);

describe("planDraw", () => {
  it("下へ進むときは、下を広く作り、近い方から順に、下、上の順で作る", () => {
    expect(plan(7000, true)).toStrictEqual({
      first: 10,
      last: 10,
      from: 9,
      to: 14,
      rest: [11, 12, 13, 14, 9],
    });
  });

  it("上へ進むときは、上を広く作り、近い方から順に、上、下の順で作る", () => {
    expect(plan(7000, false)).toStrictEqual({
      first: 10,
      last: 10,
      from: 7,
      to: 12,
      rest: [9, 8, 7, 11, 12],
    });
  });

  it("かたまりの途中が上端なら、またがる 2 つが見えている", () => {
    const p = plan(7001, true);
    expect([p.first, p.last]).toStrictEqual([10, 11]);
  });

  it("ファイルの始めと終わりを越えない", () => {
    expect(plan(0, false).from).toStrictEqual(0);
    const p = plan(700, true, 120);
    expect([p.first, p.last, p.to, p.rest]).toStrictEqual([1, 1, 2, [2, 0]]);
  });
});

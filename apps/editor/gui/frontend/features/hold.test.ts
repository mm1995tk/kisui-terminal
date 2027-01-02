import { describe, expect, it } from "vitest";

import { AHEAD, BEHIND, Holder, NEAR } from "./hold.ts";

const TOTAL = 100_000;
const r = (from: number, to: number) => ({ from, to });

describe("Holder", () => {
  it("行が無い所へ動いたら、近くを先に頼み、届いたら広く頼む", () => {
    const h = new Holder();
    const near = h.next(r(5000, 5050), true, r(0, 200), TOTAL);
    expect(near).toStrictEqual(r(5000 - NEAR, 5050 + NEAR));
    // 届くまでは頼み直さない
    expect(h.next(r(5010, 5060), true, r(0, 200), TOTAL)).toBeUndefined();
    const wide = h.next(r(5010, 5060), true, near!, TOTAL);
    expect(wide).toStrictEqual(r(5010 - BEHIND, 5060 + AHEAD));
    expect(h.next(r(5010, 5060), true, wide!, TOTAL)).toBeUndefined();
  });

  it("進む先の残りが半分を切ったら、続きを頼む。戻るときは上を広くする", () => {
    const h = new Holder();
    const have = r(4600, 6050);
    expect(h.next(r(5000, 5050), true, have, TOTAL)).toBeUndefined();
    expect(h.next(r(5600, 5650), true, have, TOTAL)).toStrictEqual(
      r(5600 - BEHIND, 5650 + AHEAD),
    );
    const up = new Holder();
    expect(up.next(r(5000, 5050), false, have, TOTAL)).toStrictEqual(
      r(5000 - AHEAD, 5050 + BEHIND),
    );
  });

  it("文章の端まで持っていれば、頼まない", () => {
    const h = new Holder();
    expect(h.next(r(0, 50), false, r(0, 80), 80)).toBeUndefined();
    expect(h.next(r(30, 95), true, r(0, 80), 80)).toBeUndefined();
    expect(h.next(r(0, 50), true, r(0, 0), 0)).toBeUndefined();
  });

  it("頼んだ所の外へ動いたら、待たずに頼み直す", () => {
    const h = new Holder();
    h.next(r(5000, 5050), true, r(0, 200), TOTAL);
    expect(h.next(r(9000, 9050), true, r(0, 200), TOTAL)).toStrictEqual(
      r(9000 - NEAR, 9050 + NEAR),
    );
  });

  it("行の間 100ms で届くまま、1 秒に 640 行進んでも、見えている行が切れない", () => {
    const h = new Holder();
    let have = r(0, 1050);
    let coming: { at: number; r: { from: number; to: number } }[] = [];
    let asks = 0;
    for (let ms = 0; ms < 20_000; ms += 16) {
      const top = Math.floor((ms * 640) / 1000);
      for (const c of coming.filter((c) => c.at <= ms)) have = c.r;
      coming = coming.filter((c) => c.at > ms);
      const seen = r(top, top + 60);
      expect(
        have.from <= seen.from && have.to >= seen.to,
        `${top} 行目`,
      ).toBeTruthy();
      const ask = h.next(seen, true, have, TOTAL);
      if (ask) {
        asks++;
        coming.push({ at: ms + 100, r: ask });
      }
    }
    expect(asks < 40, `${asks} 回頼んだ`).toBeTruthy();
  });
});

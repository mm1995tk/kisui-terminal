// 手元に持っておく行の範囲を決める。スクロールは手元の行だけで動くので、返事に時間がかかっても足りなくならないうちに、続きを頼む。

/** 進む向きに持っておく行の数。1 秒に 640 行進んでも、頼み直すまでに 0.8 秒ある。 */
export const AHEAD = 1000;
/** 戻る向きに持っておく行の数。 */
export const BEHIND = 400;
/** 見えている所の行が無いとき、先に頼む前後の行の数。少ない行だけ先にもらい、早く出す。 */
export const NEAR = 150;

/** 行の範囲 [from, to)。 */
export interface Range {
  from: number;
  to: number;
}

const inside = (a: Range, b: Range) => a.from >= b.from && a.to <= b.to;

/** 次に頼む範囲を決める。 */
export class Holder {
  private asked: Range | undefined;

  /** 頼んだことを忘れる（別の文章になった・つなぎ直した）。 */
  reset(): void {
    this.asked = undefined;
  }

  /**
   * 見えている行 seen と、進む向き down、持っている行 have、全部の行の数 total から、今頼む範囲を返す。足りていれば undefined。
   */
  next(
    seen: Range,
    down: boolean,
    have: Range,
    total: number,
  ): Range | undefined {
    if (total <= 0) return undefined;
    const clip = (from: number, to: number): Range => ({
      from: Math.max(0, Math.min(from, total)),
      to: Math.max(0, Math.min(to, total)),
    });
    const view = clip(seen.from, seen.to);
    const wide = clip(
      view.from - (down ? BEHIND : AHEAD),
      view.to + (down ? AHEAD : BEHIND),
    );
    const asked = this.asked && clip(this.asked.from, this.asked.to);
    const waiting = asked !== undefined && !inside(asked, have);
    if (waiting) {
      // 頼んだ範囲が届くまで待つ。ただし、その外へ動いたら頼み直す
      if (inside(view, asked)) return undefined;
      return this.ask(
        inside(view, have) ? wide : clip(view.from - NEAR, view.to + NEAR),
      );
    }
    if (!inside(view, have))
      return this.ask(clip(view.from - NEAR, view.to + NEAR));
    const base = asked ?? have;
    const short = (want: number, left: number, atEnd: boolean) =>
      !atEnd && left < want / 2;
    const above = view.from - base.from;
    const below = base.to - view.to;
    if (
      short(down ? BEHIND : AHEAD, above, base.from <= 0) ||
      short(down ? AHEAD : BEHIND, below, base.to >= total)
    )
      return this.ask(wide);
    return undefined;
  }

  private ask(r: Range): Range {
    this.asked = r;
    return r;
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}

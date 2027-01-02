// shj に頼まれたスクロールの動かし方。離れた 1 回の頼みは、少しならすぐ、遠ければ短く動かす。続けて頼まれている間（Ctrl+D を押したままなど）は、
// 速さを途切れさせずに追いかける。動いている途中に近くへ頼まれたとき（Ctrl+D を離してすぐ k など）も、同じに追いかける。頼みは、行の単位で、間隔も届く時刻もばらついて来るので、そのまま動かすとかくつく。

/** 離れた頼みを動かす時間（ms）。 */
export const EASE_MS = 100;
/** この行の数までは、すぐ動かす。 */
export const SNAP_ROWS = 3;
/** 動いている途中なら、この行の数までは、向きが変わっても、間が空いても、今の速さから追いかける。 */
export const CARRY_ROWS = 10;
/** 同じ向きの頼みが、この間隔（ms）までに次々に来れば、続けて頼まれているとみなす。 */
export const CHAIN_MS = 150;
/** 追いかける強さ（1/ms）。小さいほど滑らかで、遅れる。同じ速さで続く頼みからは、2 / CHASE ms 遅れて動く。 */
const CHASE = 0.03;
/** 追いかけていて、ここまで近づいたら着いたことにする（px）。 */
const NEAR_PX = 0.5;
/** 動いて見せる長さの上限（見えている高さに対する倍率）。もっと離れた所へは、手前まで飛んでから動かす。 */
const MAX_TRAVEL = 1.5;

export interface ScrollPos {
  top: number;
  left: number;
}

/** 決まった時間で from から to へ動く。 */
interface Dash {
  kind: "dash";
  from: ScrollPos;
  to: ScrollPos;
  start: number;
}

/** 今の所 top と速さ v（px/ms）から、to を追いかける。 */
interface Chase {
  kind: "chase";
  top: number;
  v: number;
  to: ScrollPos;
  time: number;
}

export class ScrollEase {
  private move: Dash | Chase | undefined;
  /** 前の頼み：時刻、行き先、その前の行き先から動いた分 */
  private last: { time: number; top: number; step: number } | undefined;

  /** 動いているか。 */
  get active(): boolean {
    return this.move !== undefined;
  }

  /** 向かっている所。動いていなければ undefined。 */
  get goal(): ScrollPos | undefined {
    return this.move?.to;
  }

  /**
   * now の位置から to へ動かし始める。すぐ置く位置を返す（すぐ動かすなら to、続けて動かすなら出発する所）。
   * height は見えている高さ、rowPx は行の高さ（px）。still が真なら、いつもすぐ動かす。
   */
  start(
    time: number,
    now: ScrollPos,
    to: ScrollPos,
    o: { height: number; rowPx: number; still: boolean },
  ): ScrollPos {
    const dy = to.top - now.top;
    const far = MAX_TRAVEL * o.height;
    // 続いた頼みの速さ。続いていなければ undefined
    const pace = this.pace(time, to.top, dy);
    const carried = this.active && Math.abs(dy) <= CARRY_ROWS * o.rowPx;
    if (!o.still && (carried || (pace !== undefined && Math.abs(dy) <= far))) {
      const chase = this.chase(time, now.top, to, pace ?? 0);
      this.move = chase;
      return { top: chase.top, left: to.left };
    }
    // すぐ動かすのは、動きを減らす設定か、別の文章に替わったとき。次の頼みは、続きとみなさない
    if (o.still) this.last = undefined;
    if (o.still || Math.abs(dy) <= SNAP_ROWS * o.rowPx + 0.5) {
      this.move = undefined;
      return to;
    }
    const from = {
      top: Math.abs(dy) > far ? to.top - Math.sign(dy) * far : now.top,
      left: now.left,
    };
    this.move = { kind: "dash", from, to, start: time };
    return from;
  }

  /** time の位置。着いたら、その位置を返して終わる。動いていなければ undefined。 */
  at(time: number): ScrollPos | undefined {
    const m = this.move;
    if (!m) return undefined;
    return m.kind === "dash" ? this.dash(m, time) : this.follow(m, time);
  }

  /** やめる（人がスクロールし始めた）。 */
  cancel(): void {
    this.move = undefined;
    this.last = undefined;
  }

  /** 頼みを控え、前の頼みから同じ向きに続いていれば、その速さ（px/ms）を返す。 */
  private pace(time: number, top: number, dy: number): number | undefined {
    const { last } = this;
    const step = last ? top - last.top : dy;
    this.last = { time, top, step };
    if (
      last === undefined ||
      time - last.time > CHAIN_MS ||
      step * dy <= 0 ||
      step * last.step <= 0
    )
      return undefined;
    return step / Math.max(1, time - last.time);
  }

  /** 今の動きの速さのまま、止まっていれば頼みの続く速さ pace で、to を追いかけ始める。 */
  private chase(time: number, now: number, to: ScrollPos, pace: number): Chase {
    const m = this.move;
    const top = m?.kind === "chase" ? m.top : now;
    // 行き先を通り過ぎない速さまで
    const most = CHASE * Math.abs(to.top - top);
    return {
      kind: "chase",
      top,
      v: Math.max(-most, Math.min(this.speed(time) ?? pace, most)),
      to,
      time: m?.kind === "chase" ? m.time : time,
    };
  }

  /** time での動きの速さ（px/ms）。止まっていれば undefined。 */
  private speed(time: number): number | undefined {
    const m = this.move;
    if (m?.kind !== "dash") return m?.v;
    const t = Math.min(1, Math.max(0, (time - m.start) / EASE_MS));
    return (3 * (1 - t) ** 2 * (m.to.top - m.from.top)) / EASE_MS;
  }

  private dash(m: Dash, time: number): ScrollPos {
    const t = Math.min(1, Math.max(0, (time - m.start) / EASE_MS));
    if (t >= 1) {
      this.move = undefined;
      return m.to;
    }
    const k = 1 - (1 - t) ** 3;
    return {
      top: m.from.top + (m.to.top - m.from.top) * k,
      left: m.from.left + (m.to.left - m.from.left) * k,
    };
  }

  /** 行き過ぎずに、いちばん早く着くばね（臨界減衰）の、time での所。 */
  private follow(m: Chase, time: number): ScrollPos {
    const dt = Math.max(0, time - m.time);
    const gap = m.top - m.to.top;
    const k = (m.v + CHASE * gap) * dt;
    const decay = Math.exp(-CHASE * dt);
    const top = m.to.top + (gap + k) * decay;
    if (dt > 0 && Math.abs(top - m.to.top) < NEAR_PX) {
      this.move = undefined;
      return m.to;
    }
    const v = (m.v - CHASE * k) * decay;
    this.move = { ...m, top, v, time: Math.max(time, m.time) };
    return { top, left: m.to.left };
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const o = { height: 700, rowPx: 14, still: false };
  const p = (top: number) => ({ top, left: 0 });

  describe("ScrollEase", () => {
    it("3 行までは、すぐ動かす", () => {
      const e = new ScrollEase();
      expect(e.start(0, p(100), p(142), o)).toStrictEqual(p(142));
      expect(e.active).toBe(false);
    });

    it("それより遠ければ、短く動かして着く", () => {
      const e = new ScrollEase();
      expect(e.start(0, p(0), p(700), o)).toStrictEqual(p(0));
      const mid = e.at(EASE_MS / 2)!.top;
      expect(mid > 350 && mid < 700).toBeTruthy();
      expect(e.at(EASE_MS)).toStrictEqual(p(700));
      expect(e.active).toBe(false);
      expect(e.at(EASE_MS + 1)).toBeUndefined();
    });

    it("動いている間に逆向きの頼みが来たら、今の所から向かい直す", () => {
      const e = new ScrollEase();
      e.start(0, p(100), p(800), o);
      const now = e.at(50)!;
      expect(e.start(50, now, p(100), o)).toStrictEqual(now);
      expect(e.goal).toStrictEqual(p(100));
      expect(e.at(50 + EASE_MS)).toStrictEqual(p(100));
    });

    /** 頼み asks（時刻と行）が来る間、60Hz で描いたときの、1 コマごとに動いた px。 */
    const frames = (
      asks: readonly (readonly [number, number])[],
      end: number,
    ) => {
      const e = new ScrollEase();
      const left = [...asks];
      const moved: number[] = [];
      let at = p(0);
      for (let t = 0; t <= end; t += 1000 / 60) {
        const was = at.top;
        while (left.length > 0 && left[0]![0] <= t) {
          const [time, row] = left.shift()!;
          at = e.start(time, at, p(row * 14), o);
        }
        at = e.at(t) ?? at;
        moved.push(at.top - was);
      }
      return { moved, at: at.top, active: e.active };
    };

    it("1 行ずつの頼みが続く間は、届く間隔がばらついても、速さをそろえて動かす", () => {
      // 17ms ごとの頼みが、50ms ごとにまとまって届く
      const asks = Array.from(
        { length: 90 },
        (_, i) => [Math.ceil((i * 17) / 50) * 50, i + 1] as const,
      );
      const { moved, at, active } = frames(asks, 2000);
      const steady = moved.slice(20, 80);
      const mean = steady.reduce((a, b) => a + b) / steady.length;
      expect(
        Math.abs(mean - (14 * 1000) / 60 / 17) < 0.5,
        `${mean}`,
      ).toBeTruthy();
      for (const d of steady)
        expect(Math.abs(d - mean) < mean / 3, `${d}`).toBeTruthy();
      // 行き過ぎも戻りもせず、最後の行にちょうど着く
      expect(moved.every((d) => d >= 0)).toBeTruthy();
      expect(at).toBe(90 * 14);
      expect(active).toBe(false);
    });

    it("半画面ずつの頼みが続いても、止まりかけない", () => {
      const asks = Array.from(
        { length: 30 },
        (_, i) => [i * 33, i * 25] as const,
      );
      const steady = frames(asks, 950).moved.slice(20, 50);
      expect(
        Math.min(...steady) > Math.max(...steady) * 0.6,
        `${steady}`,
      ).toBeTruthy();
    });

    it("続く頼みの出だしで、止まらない", () => {
      const asks = Array.from(
        { length: 12 },
        (_, i) => [i * 33, i + 1] as const,
      );
      // 2 行目が届いてからは、毎コマ動く
      const moving = frames(asks, 400).moved.slice(3, 20);
      expect(Math.min(...moving) > 2, `${moving}`).toBeTruthy();
    });

    /** Ctrl+D を押したままにした後、gap ms 空けて、k で上へ 1 行ずつ動かす。 */
    const turn = (gap: number) => {
      const down = Array.from(
        { length: 25 },
        (_, i) => [i * 16, i + 1] as const,
      );
      const from = 24 * 16 + gap;
      const up = Array.from(
        { length: 9 },
        (_, i) => [from + i * 33, 24 - i] as const,
      );
      return frames([...down, ...up], 1200);
    };

    it("動いている途中に近くへ頼まれたら、飛ばずに、今の速さから向かい直す", () => {
      for (const gap of [20, 60, 100, 180]) {
        const { moved, at, active } = turn(gap);
        // Ctrl+D の間は、1 コマに 1 行ほど（14px）動く
        for (const d of moved)
          expect(Math.abs(d) < 18, `${gap}: ${moved}`).toBeTruthy();
        const jolts = moved.slice(1).map((d, i) => Math.abs(d - moved[i]!));
        expect(
          Math.max(...jolts.slice(20)) < 14,
          `${gap}: ${moved}`,
        ).toBeTruthy();
        expect(at).toBe(16 * 14);
        expect(active).toBe(false);
      }
    });

    it("間の空いた頼みは、続きとみなさない", () => {
      const e = new ScrollEase();
      e.start(0, p(0), p(14), o);
      expect(e.start(CHAIN_MS + 1, p(14), p(28), o)).toStrictEqual(p(28));
      expect(e.active).toBe(false);
    });

    it("とても遠い所へは、手前まで飛んでから動かす", () => {
      const e = new ScrollEase();
      expect(e.start(0, p(0), p(100_000), o)).toStrictEqual(p(100_000 - 1050));
      expect(e.start(0, p(100_000), p(0), o)).toStrictEqual(p(1050));
    });

    it("動きを減らす設定では、いつもすぐ動かす", () => {
      const e = new ScrollEase();
      expect(e.start(0, p(0), p(7000), { ...o, still: true })).toStrictEqual(
        p(7000),
      );
    });
  });
}

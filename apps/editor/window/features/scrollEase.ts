// shj に頼まれたスクロールの動かし方。離れた 1 回の頼みは、少しならすぐ、遠ければ短く動かす。続けて頼まれている間（Ctrl+D を押したままなど）は、
// 速さを途切れさせずに追いかける。頼みは、行の単位で、間隔も届く時刻もばらついて来るので、そのまま動かすとかくつく。

/** 離れた頼みを動かす時間（ms）。 */
export const EASE_MS = 100;
/** この行の数までは、すぐ動かす。 */
export const SNAP_ROWS = 3;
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
    const chained = this.chained(time, to.top, dy) && Math.abs(dy) <= far;
    if (!o.still && chained) {
      const chase = this.chase(time, now.top, to);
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

  /** 頼みを控え、前の頼みから同じ向きに続いているかを返す。 */
  private chained(time: number, top: number, dy: number): boolean {
    const { last } = this;
    const step = last ? top - last.top : dy;
    this.last = { time, top, step };
    return (
      last !== undefined &&
      time - last.time <= CHAIN_MS &&
      step * dy > 0 &&
      step * last.step > 0
    );
  }

  /** 今の動きの速さのまま、to を追いかけ始める。 */
  private chase(time: number, now: number, to: ScrollPos): Chase {
    const m = this.move;
    if (m?.kind === "chase") return { ...m, to };
    const left = to.top - now;
    // 短く動かしている途中なら、その速さを引き継ぐ。行き先を通り過ぎない速さまで
    const t = m ? Math.min(1, Math.max(0, (time - m.start) / EASE_MS)) : 1;
    const v = m ? (3 * (1 - t) ** 2 * (m.to.top - m.from.top)) / EASE_MS : 0;
    const most = CHASE * Math.abs(left);
    return {
      kind: "chase",
      top: now,
      v: Math.max(-most, Math.min(v, most)),
      to,
      time,
    };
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

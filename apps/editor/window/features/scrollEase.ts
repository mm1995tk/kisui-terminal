// shj に頼まれたスクロールの動かし方。少しの移動はすぐ、離れた所へは短く動かす。動いている間に次の頼みが来たら、今の所から向かい直す。

/** 続けて動かす時間（ms）。 */
export const EASE_MS = 100;
/** この行の数までは、すぐ動かす。 */
export const SNAP_ROWS = 3;
/** 動いて見せる長さの上限（見えている高さに対する倍率）。もっと離れた所へは、手前まで飛んでから動かす。 */
const MAX_TRAVEL = 1.5;

export interface ScrollPos {
  top: number;
  left: number;
}

export class ScrollEase {
  private move: { from: ScrollPos; to: ScrollPos; start: number } | undefined;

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
    if (o.still || Math.abs(dy) <= SNAP_ROWS * o.rowPx + 0.5) {
      this.move = undefined;
      return to;
    }
    const far = MAX_TRAVEL * o.height;
    const from = {
      top: Math.abs(dy) > far ? to.top - Math.sign(dy) * far : now.top,
      left: now.left,
    };
    this.move = { from, to, start: time };
    return from;
  }

  /** time の位置。着いたら、その位置を返して終わる。動いていなければ undefined。 */
  at(time: number): ScrollPos | undefined {
    const m = this.move;
    if (!m) return undefined;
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

  /** やめる（人がスクロールし始めた）。 */
  cancel(): void {
    this.move = undefined;
  }
}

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

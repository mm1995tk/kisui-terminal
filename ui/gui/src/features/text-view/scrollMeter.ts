// 文字のペイン（試作）の、スクロールのなめらかさの物差し。スクロールしている間の、画面の更新の間隔と、
// 行が間に合わずに空いた回数を数える。手元の Mac での動きを、感触のほかに数字でも見るためのもの。

/** 1 回のスクロール（動き始めてから止まるまで）の結果。 */
export interface ScrollResult {
  /** 1 秒あたりの更新の回数 */
  fps: number;
  /** 更新の間隔のうち、いちばん長いもの（ms） */
  worstMs: number;
  /** 見えている所に、まだ届いていない行があった更新の回数 */
  blank: number;
}

/** 動きが無くなってから、止まったとみなすまで（ms）。 */
const STOP_MS = 150;
/** これより短い動きは、数えても意味が無いので出さない（ms）。 */
const MIN_MS = 250;

export class ScrollMeter {
  private start = 0;
  private last = 0;
  private moved = 0;
  private frames = 0;
  private worst = 0;
  private blank = 0;
  private running = false;

  /** 数えている間か。 */
  get active(): boolean {
    return this.running;
  }

  /** スクロールの位置が動いた。 */
  move(now: number): void {
    this.moved = now;
    if (this.running) return;
    this.running = true;
    this.start = this.last = now;
    this.frames = this.worst = this.blank = 0;
  }

  /** 画面を更新するたびに呼ぶ。止まったら結果を返し、数えるのをやめる（短すぎれば結果は無い）。 */
  frame(now: number, blank: boolean): ScrollResult | undefined {
    if (!this.running) return undefined;
    if (now - this.moved > STOP_MS) {
      this.running = false;
      const ms = this.last - this.start;
      return ms < MIN_MS
        ? undefined
        : {
            fps: Math.round((this.frames * 1000) / ms),
            worstMs: Math.round(this.worst),
            blank: this.blank,
          };
    }
    this.frames++;
    this.worst = Math.max(this.worst, now - this.last);
    this.last = now;
    if (blank) this.blank++;
    return undefined;
  }
}

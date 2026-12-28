// 届いたメッセージを当てる回数を、1 回の描画につき 1 回までにする。

/**
 * 届いたものは、すぐに当てる。ただし、当ててから画面が描かれるまでに届いたものは、次の描画でまとめて当てる
 * （キーを押し続けてスクロールする間は、描ける回数より多く届き、当てるたびに並べ直しが起きるため）。
 */
export class FrameBatch {
  private readonly take: (ms: readonly unknown[]) => void;
  private readonly nextFrame: (f: () => void) => () => void;
  /** 前に当ててから、まだ画面が描かれていない間に届いたもの */
  private waiting: unknown[] = [];
  /** 描画を待つのをやめる。待っていなければ undefined */
  private painted: (() => void) | undefined;

  /** take は、届いたものを当てる。nextFrame は、次の描画のときに f を呼び、取り消す関数を返す。 */
  constructor(
    take: (ms: readonly unknown[]) => void,
    nextFrame: (f: () => void) => () => void,
  ) {
    this.take = take;
    this.nextFrame = nextFrame;
  }

  /** ms が届いた。 */
  put(ms: readonly unknown[]): void {
    if (this.painted) {
      this.waiting.push(...ms);
      return;
    }
    this.take(ms);
    this.painted = this.nextFrame(() => {
      this.painted = undefined;
      if (this.waiting.length === 0) return;
      const rest = this.waiting;
      this.waiting = [];
      this.put(rest);
    });
  }

  /** 画面が外れた。以後は、届いても当てない。 */
  stop(): void {
    this.painted?.();
  }
}

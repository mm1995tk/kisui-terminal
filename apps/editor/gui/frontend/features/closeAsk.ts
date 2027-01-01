import type { CloseAnswer } from "#desktop/features/apps/port.ts";

/** 閉じるように頼んでから、返事が無いと見るまでの時間（ms）。 */
export const CLOSE_WAIT_MS = 2000;

/**
 * Pane を閉じる頼みを、shj に回す。保存していないものがあれば shj が確かめるので、こちらから「閉じてよい」と言うのは、頼んだのに
 * 返事が無い（止まっている）ときだけ。確かめている間に何度頼んでも、shj はそのたびに返事をし、利用者が答えるまで閉じない。
 */
export class CloseAsk {
  private readonly send: () => void;
  private readonly now: () => number;
  /** 頼んだ時刻。返事を待っていなければ undefined */
  private asked?: number;

  constructor(send: () => void, now: () => number = () => performance.now()) {
    this.send = send;
    this.now = now;
  }

  /** 閉じる頼みが来た。reachable は、shj とつながっていて、頼みが届くか。 */
  ask(reachable: boolean): CloseAnswer {
    if (!reachable) return "unready";
    if (this.asked !== undefined && this.now() - this.asked > CLOSE_WAIT_MS)
      return "silent";
    this.asked ??= this.now();
    this.send();
    return "asked";
  }

  /** shj から何か届いた・つながりが変わった（頼みは届いていないかもしれない）。次の頼みは、また shj に回す。 */
  reset(): void {
    this.asked = undefined;
  }
}

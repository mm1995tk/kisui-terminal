import type { CloseAnswer } from "#desktop/features/apps/port.ts";

/** 閉じるように頼んでから、返事が無いと見るまでの時間（ms）。 */
const CLOSE_WAIT_MS = 2000;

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

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  /** ask は、wait ms 待ってから閉じるように頼む。s.sent は、shj に回した数。 */
  function setup() {
    const s = { sent: 0, at: 0 };
    const c = new CloseAsk(
      () => s.sent++,
      () => s.at,
    );
    const ask = (wait: number, reachable = true) => {
      s.at += wait;
      return c.ask(reachable);
    };
    return { c, s, ask };
  }

  it("つながっていない間は、shj に聞けていないので、閉じてよいとは言わない。つながったら頼む", () => {
    const { c, s, ask } = setup();
    expect(ask(0, false)).toBe("unready");
    expect(ask(CLOSE_WAIT_MS + 1, false)).toBe("unready");
    expect(s.sent).toBe(0);
    expect(ask(0)).toBe("asked");
    c.reset(); // 返事を待つ間に切れた
    expect(ask(CLOSE_WAIT_MS + 1, false)).toBe("unready");
    expect(ask(0)).toBe("asked");
    expect(s.sent).toBe(2);
  });

  it("頼んで待っても返事が無いときだけ、返事が無いと言う", () => {
    const { c, ask } = setup();
    expect(ask(0)).toBe("asked");
    expect(ask(CLOSE_WAIT_MS)).toBe("asked");
    expect(ask(1)).toBe("silent");
    c.reset(); // 何か届いた
    expect(ask(0)).toBe("asked");
  });
}

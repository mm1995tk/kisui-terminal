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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function setup() {
    const s = { sent: 0, at: 0 };
    const c = new CloseAsk(
      () => s.sent++,
      () => s.at,
    );
    return { c, s };
  }

  describe("CloseAsk", () => {
    it("つながる前は、shj に聞けていないので、閉じてよいとは言わない", () => {
      const { c, s } = setup();
      expect(c.ask(false)).toBe("unready");
      s.at += CLOSE_WAIT_MS + 1;
      expect(c.ask(false)).toBe("unready");
      expect(s.sent).toBe(0);
      expect(c.ask(true)).toBe("asked");
      expect(s.sent).toBe(1);
    });

    it("頼んで待っても返事が無いときだけ、返事が無いと言う", () => {
      const { c, s } = setup();
      expect(c.ask(true)).toBe("asked");
      s.at += CLOSE_WAIT_MS;
      expect(c.ask(true)).toBe("asked");
      s.at += 1;
      expect(c.ask(true)).toBe("silent");
      c.reset(); // 何か届いた
      expect(c.ask(true)).toBe("asked");
    });

    it("返事を待つ間に切れたら、つなぎ直した後に、もう一度頼む", () => {
      const { c, s } = setup();
      expect(c.ask(true)).toBe("asked");
      c.reset(); // 切れた
      s.at += CLOSE_WAIT_MS + 1;
      expect(c.ask(false)).toBe("unready");
      expect(c.ask(true)).toBe("asked");
      expect(s.sent).toBe(2);
    });
  });
}

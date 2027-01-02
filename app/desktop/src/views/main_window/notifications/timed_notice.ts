// 少しの間だけ出て、自分で消える表示。「コピーしました」（CopiedToast）と表示の大きさ（ScaleToast）が使う（どちらも toast.tsx）。

/** 表示が出ている時間（ミリ秒） */
const NOTICE_VISIBLE_MS = 1500;

/**
 * 出して、しばらくしたら自分で消す（押して閉じる必要は無い）。
 * 表示を出す条件は呼ぶ側が決める。
 */
export class TimedNotice {
  private timer: ReturnType<typeof setTimeout> | undefined;
  private readonly set: (visible: boolean) => void;
  private readonly ms: number;

  constructor(set: (visible: boolean) => void, ms = NOTICE_VISIBLE_MS) {
    this.set = set;
    this.ms = ms;
  }

  /** 出す。出ている間にもう一度呼ぶと、そこから数え直す。 */
  show(): void {
    if (this.timer !== undefined) clearTimeout(this.timer);
    this.set(true);
    this.timer = setTimeout(() => {
      this.timer = undefined;
      this.set(false);
    }, this.ms);
  }
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  describe("TimedNotice", () => {
    beforeEach(() =>
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
    );
    afterEach(() => vi.useRealTimers());

    it("出して、時間が経つと自分で消える", () => {
      const log: boolean[] = [];
      const n = new TimedNotice((v) => log.push(v), 10);
      n.show();
      expect(log).toStrictEqual([true]);
      vi.advanceTimersByTime(10);
      expect(log).toStrictEqual([true, false]);
    });

    it("出ている間にもう一度出すと、数え直す", () => {
      const log: boolean[] = [];
      const n = new TimedNotice((v) => log.push(v), 30);
      n.show();
      vi.advanceTimersByTime(20);
      n.show();
      vi.advanceTimersByTime(20);
      expect(log).toStrictEqual([true, true]);
      vi.advanceTimersByTime(10);
      expect(log).toStrictEqual([true, true, false]);
    });
  });
}

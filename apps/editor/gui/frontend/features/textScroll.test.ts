import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { EASE_MS, type ScrollPos } from "./scrollEase.ts";
import type { ScrollAsk } from "./store.ts";
import { SETTLE_MS, TextScroll, WAIT_LINES_MS } from "./textScroll.ts";

const CELL = { w: 7, h: 14 };
const HEIGHT = 20 * CELL.h;

/** スクロールする要素の代わり。WebView と同じく端で止まり、隠れている間は動かない。 */
class Box {
  readonly scroll: TextScroll;
  at: ScrollPos = { top: 0, left: 0 };
  height = 0;
  /** 行の数と、文章の幅のうち見えている幅からはみ出す分（桁） */
  rows: number;
  over: number;
  /** 持っている行の終わり */
  held: number;
  /** 頼まれた所より、これだけ手前（px）で止まる（画面の大きさが等倍でないときの、WebView の丸め） */
  readonly short: number;
  readonly views: ScrollAsk[] = [];
  readonly holds: number[] = [];

  constructor(
    o: { rows?: number; over?: number; held?: number; short?: number } = {},
  ) {
    this.rows = o.rows ?? 1000;
    this.over = o.over ?? 0;
    this.held = o.held ?? this.rows;
    this.short = o.short ?? 0;
    this.scroll = new TextScroll(
      {
        write: (to) => {
          if (this.height === 0) return to;
          this.at = this.clip({ ...to, top: to.top - this.short });
          return this.at;
        },
        end: () => this.end,
        has: (top) => (top + this.height) / CELL.h <= this.held,
        hold: (top) => void this.holds.push(top / CELL.h),
        moved: () => {},
        nextFrame: () => {},
        still: () => false,
        report: (at) => void this.views.push(at),
      },
      CELL,
    );
  }

  get end(): ScrollPos {
    return {
      top: Math.max(0, this.rows * CELL.h - this.height),
      left: this.over * CELL.w,
    };
  }

  private clip(to: ScrollPos): ScrollPos {
    return {
      top: Math.max(0, Math.min(to.top, this.end.top)),
      left: Math.max(0, Math.min(to.left, this.end.left)),
    };
  }

  show(height = HEIGHT): this {
    this.height = height;
    this.scroll.resized(height, this.at);
    return this;
  }

  /** 隠す。WebView は位置を失う。 */
  hide(): void {
    this.height = 0;
    this.at = { top: 0, left: 0 };
    this.scroll.resized(0, this.at);
  }

  /** 人が動かす（行と桁）。 */
  byHand(to: Partial<ScrollPos>): void {
    this.at = this.clip({
      top: to.top === undefined ? this.at.top : to.top * CELL.h,
      left: to.left === undefined ? this.at.left : to.left * CELL.w,
    });
    this.scroll.scrolled(this.at);
  }

  /** 今の行と桁。 */
  get seen(): [row: number, col: number] {
    expect({ ...this.scroll.at }, "控えと要素の位置が違う").toStrictEqual(
      this.at,
    );
    return [this.at.top / CELL.h, this.at.left / CELL.w];
  }
}

const ask = (top: number, left = 0, n = 1): ScrollAsk => ({ top, left, n });
/** 続けて動くのを終わらせ、知らせるのを待つ。 */
const settle = (...boxes: Box[]) => {
  for (const b of boxes) b.scroll.step(performance.now() + EASE_MS);
  vi.advanceTimersByTime(SETTLE_MS * 2);
};

describe("TextScroll", () => {
  beforeEach(() =>
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
  );
  afterEach(() => vi.useRealTimers());

  it("shj に頼まれた所へ続けて動き、着くまでは知らせない", () => {
    const b = new Box().show();
    b.scroll.ask(ask(15), false);
    expect(b.scroll.easing).toBe(true);
    b.scroll.step(performance.now() + EASE_MS / 2);
    expect(b.seen[0] > 0 && b.seen[0] < 15).toBeTruthy();
    vi.advanceTimersByTime(SETTLE_MS * 2);
    expect(b.views).toStrictEqual([]);
    settle(b);
    expect(b.seen).toStrictEqual([15, 0]);
  });

  it("行がまだ無ければ頼み、届いてから動かす。届かなければ、待つのをやめて動かす", () => {
    const b = new Box({ held: 100 }).show();
    b.scroll.ask(ask(500), true);
    expect(b.holds).toStrictEqual([500]);
    expect(b.seen).toStrictEqual([0, 0]);
    b.held = 1000;
    b.scroll.linesCame();
    expect(b.seen).toStrictEqual([500, 0]);
    b.held = 600;
    b.scroll.ask(ask(800), true);
    vi.advanceTimersByTime(WAIT_LINES_MS);
    expect(b.seen).toStrictEqual([800, 0]);
  });

  it("WebView が 1px 手前で止めても、頼まれた行にいるものとして、知らせ直さない", () => {
    const b = new Box({ short: 1 }).show();
    b.scroll.ask(ask(20), true);
    settle(b);
    b.scroll.ask(ask(19), true);
    settle(b);
    expect(b.views).toStrictEqual([]);
  });

  it("人が動かしたら、見えている先頭の行を、最後の頼みの番号と一緒に知らせる", () => {
    const b = new Box().show();
    b.scroll.ask(ask(2, 0, 7), false);
    b.byHand({ top: 30.5 });
    settle(b);
    expect(b.views).toStrictEqual([{ top: 30, left: 0, n: 7 }]);
  });

  describe("作り直したとき", () => {
    it("前の位置から始め、同じ位置を知らせ直さない", () => {
      const was = new Box().show();
      was.byHand({ top: 200 });
      settle(was);
      const b = new Box();
      b.scroll.restore(was.scroll.saved);
      b.show();
      settle(b);
      expect(b.seen).toStrictEqual([200, 0]);
      expect(b.views).toStrictEqual([]);
    });

    it("知らせる前に作り直したら、作り直した後に知らせる", () => {
      const was = new Box().show();
      was.byHand({ top: 200 });
      const b = new Box();
      b.scroll.restore(was.scroll.saved);
      was.scroll.dispose();
      b.show();
      settle(was, b);
      expect(was.views).toStrictEqual([]);
      expect(b.views).toStrictEqual([{ top: 200, left: 0, n: 0 }]);
    });

    it("すぐ後に shj が先頭を頼めば、先頭を出す", () => {
      const was = new Box().show();
      was.byHand({ top: 200 });
      settle(was);
      for (const early of [true, false]) {
        const b = new Box();
        b.scroll.restore(was.scroll.saved);
        if (!early) b.show();
        b.scroll.ask(ask(0), true);
        if (early) b.show();
        settle(b);
        expect(b.seen).toStrictEqual([0, 0]);
        expect(b.views).toStrictEqual([]);
      }
    });
  });

  describe("隠れている間", () => {
    it("隠れる前の位置に戻す", () => {
      const b = new Box({ over: 50 }).show();
      b.byHand({ top: 30, left: 10 });
      settle(b);
      b.hide();
      b.show();
      settle(b);
      expect(b.seen).toStrictEqual([30, 10]);
      expect(b.views.length).toBe(1);
    });

    it("shj に頼まれた所は、出したときに見える", () => {
      for (const from of [0, 30]) {
        const b = new Box().show();
        b.byHand({ top: from });
        settle(b);
        b.hide();
        b.scroll.ask(ask(200), false);
        b.show();
        expect(b.seen).toStrictEqual([200, 0]);
        settle(b);
        expect(b.views.slice(from ? 1 : 0)).toStrictEqual([]);
      }
    });

    it("動いている途中で隠れたら、出したときは着いた所にある", () => {
      const [a, b] = [new Box().show(), new Box().show()];
      b.scroll.link(a.scroll);
      a.scroll.ask(ask(15), false);
      a.scroll.step(performance.now() + EASE_MS / 2);
      b.hide();
      a.hide();
      b.show();
      a.show();
      expect([a.seen, b.seen]).toStrictEqual([
        [15, 0],
        [15, 0],
      ]);
    });
  });

  describe("shj の思っている所と違えば知らせる", () => {
    it("shj に頼まれて動いた後、知らせる前に、人が元の所へ戻した", () => {
      const b = new Box().show();
      b.scroll.ask(ask(100), true);
      vi.advanceTimersByTime(SETTLE_MS - 30);
      b.scroll.halt();
      b.byHand({ top: 0 });
      settle(b);
      expect(b.views).toStrictEqual([{ top: 0, left: 0, n: 1 }]);
    });

    it("端で止まって、頼まれた所まで行けなかった", () => {
      const b = new Box({ rows: 100, over: 10 }).show();
      b.scroll.ask(ask(95, 50), true);
      settle(b);
      expect(b.views).toStrictEqual([{ top: 80, left: 10, n: 1 }]);
    });

    it("続けて動いているのを、人が止めた", () => {
      const b = new Box().show();
      b.scroll.ask(ask(15), false);
      b.scroll.halt();
      settle(b);
      expect(b.views).toStrictEqual([{ top: 0, left: 0, n: 1 }]);
    });

    it("頼まれた所に着いただけなら知らせない", () => {
      const b = new Box().show();
      b.scroll.ask(ask(100), true);
      settle(b);
      expect(b.views).toStrictEqual([]);
    });
  });

  describe("左右に並べた差分", () => {
    /** 左は右より短く、横に早く端に着く。 */
    const pair = () => {
      const left = new Box({ over: 12 });
      const right = new Box({ over: 32 });
      right.scroll.link(left.scroll);
      return [left.show(), right.show()] as const;
    };

    it("縦も横も一緒に動く", () => {
      const [left, right] = pair();
      left.byHand({ top: 40, left: 5 });
      expect(right.seen).toStrictEqual([40, 5]);
      right.scroll.drag({ top: 70 * CELL.h });
      expect(left.seen).toStrictEqual([70, 5]);
      settle(left, right);
      expect([...left.views, ...right.views].at(-1)).toStrictEqual({
        top: 70,
        left: 5,
        n: 0,
      });
    });

    it("動いている途中でつなぎ直されても、頼まれた所に着く", () => {
      const [left, right] = pair();
      for (const b of [left, right]) b.scroll.ask(ask(15), false);
      left.scroll.step(performance.now() + EASE_MS / 2);
      right.scroll.link(left.scroll);
      left.scroll.step(performance.now() + EASE_MS * 2);
      settle(left, right);
      expect([left.seen, right.seen, left.views, right.views]).toStrictEqual([
        [15, 0],
        [15, 0],
        [],
        [],
      ]);
    });

    it("短い側が端で止まっても、長い側は頼まれた所まで動く", () => {
      const [left, right] = pair();
      right.scroll.ask(ask(0, 30), true);
      settle(left, right);
      expect([left.seen, right.seen]).toStrictEqual([
        [0, 12],
        [0, 30],
      ]);
      expect([...left.views, ...right.views]).toStrictEqual([]);
    });

    it("短い側を縦に動かしても、長い側の横の位置は変わらない", () => {
      const [left, right] = pair();
      right.byHand({ left: 30 });
      settle(left, right);
      left.byHand({ top: 10 });
      settle(left, right);
      expect([left.seen, right.seen]).toStrictEqual([
        [10, 12],
        [10, 30],
      ]);
      expect(left.views).toStrictEqual([{ top: 10, left: 30, n: 0 }]);
    });

    it("続けて動く間も、長い側の横の位置は変わらない", () => {
      const [left, right] = pair();
      right.byHand({ left: 30 });
      settle(left, right);
      left.scroll.ask(ask(15, 30), false);
      right.scroll.ask(ask(15, 30, 2), false);
      left.scroll.step(performance.now() + EASE_MS / 2);
      expect(right.seen[1]).toBe(30);
      settle(left, right);
      expect(right.seen).toStrictEqual([15, 30]);
    });

    it("短い側を横に動かせば、長い側もそこへ動く", () => {
      const [left, right] = pair();
      right.byHand({ left: 30 });
      left.byHand({ left: 8 });
      expect([left.seen[1], right.seen[1]]).toStrictEqual([8, 8]);
    });

    it("中身が縮んで端に寄せられただけなら、反対側は動かない", () => {
      const [left, right] = pair();
      right.byHand({ left: 30 });
      left.over = 6;
      left.byHand({});
      expect([left.seen[1], right.seen[1]]).toStrictEqual([6, 30]);
    });

    it("外したら、残った側だけで動く", () => {
      const [left, right] = pair();
      right.byHand({ left: 30 });
      right.scroll.dispose();
      left.byHand({ top: 3 });
      settle(left);
      expect(left.views).toStrictEqual([{ top: 3, left: 12, n: 0 }]);
    });
  });

  it("reportNow は、動くのを止め、まだ知らせていない位置をすぐ知らせる", () => {
    const b = new Box().show();
    b.byHand({ top: 100 });
    b.scroll.reportNow();
    b.scroll.reportNow();
    expect(b.views).toStrictEqual([{ top: 100, left: 0, n: 0 }]);
    b.scroll.ask(ask(115), false);
    b.scroll.step(performance.now() + EASE_MS / 2);
    b.scroll.reportNow();
    expect(b.scroll.easing).toBe(false);
    const row = Math.floor(b.seen[0] + 0.02);
    expect(row > 100 && row < 115).toBeTruthy();
    expect(b.views.at(-1)).toStrictEqual({ top: row, left: 0, n: 1 });
    settle(b);
    expect(b.views.length).toBe(2);
  });
});

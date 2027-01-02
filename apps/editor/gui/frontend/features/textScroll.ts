// 文章 1 つのスクロール：今どこにあるか、shj はどこにあると思っているか、どこへ動かすかを持つ。
// 要素に書く・描き直すのは TextSurface（ui/textSurface.ts）に頼む。DOM を使わない。
//
// 位置は、書いたらすぐ、実際に動いた所を読んで控える。だから、後から来るスクロールの知らせのうち、控えと違うものだけが、
// 人か WebView が動かしたもの。

import type { Cell } from "./geometry.ts";
import { ScrollEase, type ScrollPos } from "./scrollEase.ts";
import type { ScrollAsk } from "./store.ts";

/** 人がスクロールしている間、位置を shj に知らせる間隔（ms）。 */
export const REPORT_MS = 50;
/** shj に頼まれて動いた後、落ち着いてから位置を知らせるまでの時間（ms）。続けて頼まれている間は知らせない。 */
export const SETTLE_MS = 150;
/** 頼まれた先の行がまだ無いとき、届くのを待つ時間の上限（ms）。待つ間は、今の所を出しておく。 */
export const WAIT_LINES_MS = 250;
/** WebView が位置を丸める分（px）。 */
const ROUND_PX = 1.5;

/** スクロールする要素と、その中の行に頼むこと。 */
export interface ScrollHost {
  /** 位置を書き、実際に動いた所を返す（端で止まる）。隠れていて動かせなければ、頼んだ所を返す */
  write(to: ScrollPos): ScrollPos;
  /** 動ける端 */
  end(): ScrollPos;
  /** 位置 top（px）で見えるはずの行を、全部持っているか */
  has(top: number): boolean;
  /** 位置 top（px）で見えるはずの行を、足りなければ shj に頼む */
  hold(top: number): void;
  /** 位置が変わった。描き直す */
  moved(): void;
  /** 次の画面の更新で step を呼ぶ */
  nextFrame(): void;
  /** 続けて動かさない設定か */
  still(): boolean;
  /** 見えている先頭の行と、左の桁を、shj に知らせる */
  report(at: ScrollAsk): void;
}

/** 部品を作り直しても引き継ぐもの。 */
export interface SavedScroll extends ScrollPos {
  /** shj が思っている所 */
  known: ScrollAsk;
}

const same = (a: ScrollPos | undefined, b: ScrollPos) =>
  a?.top === b.top && a.left === b.left;

export class TextScroll {
  private readonly host: ScrollHost;
  private readonly cell: Cell;
  /** 見えている高さ（px）。隠れている間と、大きさが分かるまでは 0 */
  private height = 0;
  private pos: ScrollPos = { top: 0, left: 0 };
  /** shj が思っている所（行と桁）：shj が頼んだ所か、こちらが最後に知らせた所。n は、最後に受け取った頼みの番号 */
  private known: ScrollAsk = { top: 0, left: 0, n: 0 };
  private goingDown = true;
  private readonly ease = new ScrollEase();
  /** shj に頼まれて、行が届くのを待っている所 */
  private waiting:
    | {
        to: ScrollPos;
        jump: boolean;
        timer: ReturnType<typeof setTimeout> | undefined;
      }
    | undefined;
  private reportTimer: ReturnType<typeof setTimeout> | undefined;
  private settleTimer: ReturnType<typeof setTimeout> | undefined;
  /** 一緒にスクロールする文章（差分の反対側） */
  private peer: TextScroll | undefined;

  constructor(host: ScrollHost, cell: Cell) {
    this.host = host;
    this.cell = cell;
  }

  /** 今の位置（px）。隠れている間は、次に出したときの位置。 */
  get at(): Readonly<ScrollPos> {
    return this.pos;
  }

  /** 下へ進んでいるか。 */
  get down(): boolean {
    return this.goingDown;
  }

  /** 続けて動いている途中か。 */
  get easing(): boolean {
    return this.ease.active;
  }

  /** 続けて動いている途中なら、着く所（px）までの残り。上へ動いていれば負の数。 */
  get ahead(): number {
    const goal = this.ease.goal ?? this.peer?.ease.goal;
    return goal ? goal.top - this.pos.top : 0;
  }

  /** これから見る行の位置（px）。 */
  get next(): number {
    return this.waiting?.to.top ?? this.pos.top;
  }

  get saved(): SavedScroll {
    return { ...this.pos, known: this.known };
  }

  /** 前の部品が出していた所から始める。 */
  restore({ top, left, known }: SavedScroll): void {
    this.pos = { top, left };
    this.known = known;
  }

  /** 差分の反対側とつなぎ、同じ所を出す。もうつながっていれば、何もしない（動いている途中を止めない）。 */
  link(peer: TextScroll): void {
    if (this.peer === peer && peer.peer === this) return;
    this.peer = peer;
    peer.peer = this;
    this.drive(this.both());
  }

  dispose(): void {
    this.stop();
    clearTimeout(this.reportTimer);
    clearTimeout(this.settleTimer);
    if (this.peer?.peer === this) this.peer.peer = undefined;
    this.peer = undefined;
  }

  // ---- 動かす ----

  /** shj に頼まれて動かす。jump なら続けて動かさない。行がまだ無ければ、頼んで、届いてから動かす。 */
  ask(to: ScrollAsk, jump: boolean): void {
    this.know(to);
    const px = this.within({
      top: to.top * this.cell.h,
      left: to.left * this.cell.w,
    });
    // もう着いている・向かっている。差分の反対側が向かっていれば、付いて動く
    if (same(this.heading ?? this.both(), px)) return;
    // 隠れている間は動かせない。出したときに、そこから始める
    if (this.height === 0) return this.drive(px);
    clearTimeout(this.waiting?.timer);
    this.waiting = { to: px, jump, timer: undefined };
    this.start();
  }

  /** 行が届いた。待っていた所が揃っていれば動かす。 */
  linesCame(): void {
    this.start();
  }

  /** 人が、スクロールバーで動かした。 */
  drag(to: Partial<ScrollPos>): void {
    this.halt();
    this.drive({ ...this.both(), ...to });
    this.reportSoon();
  }

  /** 頼まれた動きをやめ、今の所にとどまる（人がスクロールし始めた）。 */
  halt(): void {
    this.stop();
    this.peer?.stop();
  }

  /** 続けて動かしている途中なら、time の所へ進める。 */
  step(time: number): void {
    const to = this.ease.at(time);
    if (to) this.drive(to);
  }

  /** 要素が at にスクロールしたという知らせ。 */
  scrolled(at: ScrollPos): void {
    if (this.height === 0 || same(this.pos, at)) return;
    const was = this.pos;
    const end = this.host.end();
    this.set(at);
    // 中身が縮んで端に寄せられただけなら、反対側は動かさない
    const led = (k: keyof ScrollPos) =>
      at[k] !== was[k] && (at[k] > was[k] || at[k] < end[k] - ROUND_PX);
    if (led("top") || led("left"))
      this.peer?.follow({
        ...(led("top") && { top: at.top }),
        ...(led("left") && { left: at.left }),
      });
    this.reportSoon();
    this.host.moved();
  }

  /** 見えている高さが変わった（0 なら、隠れた）。at は、要素の今の位置。 */
  resized(height: number, at: ScrollPos): void {
    const was = this.height;
    const goal = this.goal;
    this.height = height;
    if (height === 0) {
      // 向かっていた所を、次に出したときの所にする
      if (goal) this.drive(goal);
      return this.stop();
    }
    if (was > 0) return this.scrolled(at);
    // 隠れている間に、WebView が位置を失っていることがある
    this.set(this.host.write(this.pos));
    this.settle();
  }

  /** 最初から始まった。頼みの番号も数え直しになる。 */
  renew(): void {
    this.stop();
    this.known = { ...this.known, n: 0 };
  }

  /** 続けて動いている・行を待っているのをやめる。 */
  stop(): void {
    this.ease.cancel();
    this.rest();
  }

  /** 行を待つのをやめる。 */
  private rest(): void {
    clearTimeout(this.waiting?.timer);
    this.waiting = undefined;
  }

  private get goal(): ScrollPos | undefined {
    return this.waiting?.to ?? this.ease.goal;
  }

  /** 左右のどちらかが向かっている所。 */
  private get heading(): ScrollPos | undefined {
    return this.goal ?? this.peer?.goal;
  }

  /** 左右を合わせた位置。短い側は、自分の端で止まっている。 */
  private both(): ScrollPos {
    const { pos, peer } = this;
    if (!peer) return pos;
    return {
      top: Math.max(pos.top, peer.pos.top),
      left: Math.max(pos.left, peer.pos.left),
    };
  }

  private within(to: ScrollPos): ScrollPos {
    return this.height === 0
      ? to
      : { ...to, top: Math.min(to.top, this.host.end().top) };
  }

  private start(): void {
    const w = this.waiting;
    if (!w || this.height === 0) return;
    if (this.host.has(w.to.top)) return this.go();
    this.host.hold(w.to.top);
    w.timer ??= setTimeout(() => this.go(), WAIT_LINES_MS);
  }

  /** 待っていた所へ動き始める。 */
  private go(): void {
    const w = this.waiting;
    if (!w) return;
    // 動いている途中なら、その速さを ease が引き継ぐ
    this.rest();
    this.drive(
      this.ease.start(performance.now(), this.both(), this.within(w.to), {
        height: this.height,
        rowPx: this.cell.h,
        still: w.jump || this.host.still(),
      }),
    );
    if (this.ease.active) this.host.nextFrame();
    this.settle();
  }

  /** 左右を動かす。位置を書くとレイアウトが走るので、両方を書いてから描き直す。 */
  private drive(to: ScrollPos): void {
    this.peer?.stop();
    this.place(to);
    this.peer?.place(to);
    this.host.moved();
    this.peer?.host.moved();
  }

  /** 反対側が動いたので、合わせる。 */
  private follow(to: Partial<ScrollPos>): void {
    this.stop();
    this.place({ ...this.pos, ...to });
    this.host.moved();
  }

  private place(to: ScrollPos): void {
    this.set(this.height === 0 ? to : this.host.write(to));
  }

  private set(to: ScrollPos): void {
    if (to.top !== this.pos.top) this.goingDown = to.top > this.pos.top;
    this.pos = { top: to.top, left: to.left };
  }

  // ---- 知らせる ----

  /** 動いているのを止め、まだ知らせていない位置があれば、すぐ知らせる。 */
  reportNow(): void {
    this.halt();
    this.report();
  }

  private reportSoon(): void {
    this.reportTimer ??= setTimeout(() => {
      this.reportTimer = undefined;
      // shj に頼まれて動いている間は、着いてから知らせる
      if (!this.heading) this.report();
    }, REPORT_MS);
  }

  private settle(): void {
    clearTimeout(this.settleTimer);
    this.settleTimer = setTimeout(() => {
      if (this.heading) this.settle();
      else this.report();
    }, SETTLE_MS);
  }

  private report(): void {
    if (this.height === 0) return;
    const { top, left } = this.both();
    const at = {
      // 行の途中で止まっているときは、少しでも見えている行を先頭とする。WebView が丸めて 1px 手前で読めた分は、途中とみなさない
      // （頼まれた所より 1 行上にいると知らせることになり、次の k で画面が動かず、その次で 2 行動く）
      top: Math.floor((top + ROUND_PX) / this.cell.h),
      left: Math.round(left / this.cell.w),
    };
    if (same(this.known, at)) return;
    this.know(at);
    this.host.report(this.known);
  }

  /** shj が、at にあると思うようになった。差分の左右の位置は、shj の中では 1 つ。 */
  private know(at: ScrollPos | ScrollAsk): void {
    this.known = { ...this.known, ...at };
    const { peer } = this;
    if (peer) peer.known = { ...at, n: peer.known.n };
  }
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;
  const { EASE_MS } = await import("./scrollEase.ts");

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
}

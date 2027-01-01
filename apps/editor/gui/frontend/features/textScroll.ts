// 文章 1 つのスクロール：今どこにあるか、shj はどこにあると思っているか、どこへ動かすかを持つ。
// 要素に書く・描き直すのは TextSurface（ui/textSurface.ts）に頼む。DOM を使わないので node --test で確かめられる。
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

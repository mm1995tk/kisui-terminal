// 文章 1 つの画面。行・行番号・選択・カーソルを置き、スクロールを受け持つ。
//
// - スクロールは WebView のもの（overflow: auto）で、手元に持っている行だけで動く。足りなくなる前に、続きを shj に頼む。
// - 行の DOM は、ここが直に作る（Solid を通さない）。スクロールの間に動くのは、離れたかたまりの出し入れだけ。
// - 大きさは ResizeObserver で受け取って覚え、スクロールの間はレイアウトを測らない。

import { charAt } from "../../../features/editor/cells.ts";
import { planDraw } from "../../../features/editor/drawPlan.ts";
import {
  gutterCols,
  hasSelection,
  hit,
  numberOf,
  selectionStrips,
  type Cell,
  type TextPort,
} from "../../../features/editor/geometry.ts";
import { rowAt } from "../../../features/editor/held.ts";
import { Holder } from "../../../features/editor/hold.ts";
import {
  ScrollEase,
  type ScrollPos,
} from "../../../features/editor/scrollEase.ts";
import type {
  EditorStore,
  HeldText,
  Row,
} from "../../../features/editor/store.ts";
import type {
  Line,
  Place,
  TextView,
  ToEditor,
} from "../../../features/editor/wire.ts";
import { ChunkRows } from "./chunkRows.ts";
import {
  gutterEl,
  guideEls,
  lineWidth,
  rowEl,
  stripEl,
  underEl,
  type RowLook,
} from "./rowDom.ts";
import { ScrollBar } from "./scrollBar.ts";
import { colorOf, SpanMaker } from "./spans.ts";

/** 人がスクロールしている間、位置を shj に知らせる間隔（ms）。 */
const REPORT_MS = 50;
/** shj に頼まれて動いた後、落ち着いてから位置を知らせるまでの時間（ms）。続けて頼まれている間は知らせない。 */
const SETTLE_MS = 150;
/** 頼まれた先の行がまだ無いとき、届くのを待つ時間の上限（ms）。待つ間は、今の所を出しておく。 */
const WAIT_LINES_MS = 250;

/** 置き場の要素。 */
export interface SurfaceEls {
  /** スクロールする所 */
  scroll: HTMLElement;
  body: HTMLElement;
  /** 横にスクロールしても左に残る、行番号の場所 */
  gutter: HTMLElement;
  vbar: HTMLElement;
  hbar: HTMLElement;
}

const layer = (cls: string, host: HTMLElement) => {
  const el = document.createElement("div");
  el.className = cls;
  host.append(el);
  return el;
};

const NO_TEXT: HeldText = { from: 0, rows: [], id: "", total: 0, wide: 0 };

export class TextSurface {
  readonly key: string;
  private readonly els: SurfaceEls;
  private readonly cell: Cell;
  private readonly store: EditorStore;
  private readonly send: (m: ToEditor) => void;
  private readonly onDrawn: () => void;

  private readonly rows: ChunkRows<Row, Line>;
  private readonly band: HTMLElement;
  private readonly under: HTMLElement;
  private readonly selection: HTMLElement;
  private readonly guides: HTMLElement;
  private readonly text: HTMLElement;
  private readonly images: HTMLElement;
  private readonly cursors: HTMLElement;
  private readonly gutterBand: HTMLElement;
  private readonly gutterRows: HTMLElement;
  private readonly current: HTMLElement;
  private readonly vbar: ScrollBar;
  private readonly hbar: ScrollBar;

  private view: TextView;
  private look: RowLook;
  /** 見えている所。スクロールの位置と大きさの控え */
  private readonly port: TextPort = {
    top: 0,
    left: 0,
    height: 0,
    width: 0,
    // applyView が、最初に必ず当てる
    gutter: -1,
  };
  private down = true;
  private raf = 0;
  private overlayRange = { from: 0, to: 0 };
  private readonly holder = new Holder();
  private readonly ease = new ScrollEase();
  /** shj に頼まれて、行が届くのを待っている位置 */
  private waiting: { to: ScrollPos; jump: boolean; timer: number } | undefined;
  private readonly still = matchMedia("(prefers-reduced-motion: reduce)");
  /** 自分で動かした位置。scroll の知らせが来たとき、人が動かしたものと見分ける */
  private set: ScrollPos | undefined;
  /** 反対側に合わせて動かした位置。反対側に返して、動きを戻さないため */
  private led: ScrollPos | undefined;
  private reported: ScrollPos = { top: 0, left: 0 };
  private reportTimer = 0;
  private settle = 0;
  private readonly followers = new Set<() => void>();
  /** 一緒にスクロールする文章（差分の反対側） */
  private peer: TextSurface | undefined;

  constructor(o: {
    key: string;
    els: SurfaceEls;
    cell: Cell;
    store: EditorStore;
    view: TextView;
    colors: Readonly<Record<string, string>>;
    send: (m: ToEditor) => void;
    /** 最初の行を描いた */
    onDrawn: () => void;
  }) {
    this.key = o.key;
    this.els = o.els;
    this.cell = o.cell;
    this.store = o.store;
    this.view = o.view;
    this.send = o.send;
    this.onDrawn = o.onDrawn;
    this.look = {
      spans: new SpanMaker(o.colors),
      cell: o.cell,
      edit: o.view.edit,
      side: o.view.side ?? "",
    };
    const { body, gutter } = o.els;
    this.band = layer("ed-band", body);
    this.under = layer("ed-layer", body);
    this.selection = layer("ed-layer", body);
    this.guides = layer("ed-layer", body);
    this.text = layer("ed-layer ed-lines", body);
    this.images = layer("ed-layer", body);
    this.cursors = layer("ed-layer", body);
    this.gutterBand = layer("ed-band", gutter);
    this.gutterRows = layer("ed-gutter-rows", gutter);
    this.current = layer("ed-current-number", gutter);
    this.rows = new ChunkRows<Row, Line>(this.text, o.cell.h, {
      row: (i) => rowAt(this.held, i),
      key: (r) => r.line,
      build: (r) => rowEl(r.line, this.look),
      blank: () => {
        const el = document.createElement("div");
        el.className = "ed-row";
        return el;
      },
      dress: (first, rows) => this.dress(first, rows),
    });
    const move = (to: Partial<ScrollPos>) => {
      this.stop();
      this.drive({ ...this.position, ...to }, true);
    };
    this.vbar = new ScrollBar(
      o.els.vbar,
      false,
      () => this.port.top,
      (top) => move({ top }),
    );
    this.hbar = new ScrollBar(
      o.els.hbar,
      true,
      () => this.port.left,
      (left) => move({ left }),
    );
    o.els.scroll.addEventListener("scroll", this.onScroll, { passive: true });
    o.els.scroll.addEventListener("wheel", this.onWheel, { passive: true });
    this.applyView();
  }

  private get held(): HeldText {
    return this.store.text(this.key) ?? NO_TEXT;
  }

  /** 今見えている所。 */
  get seen(): Readonly<TextPort> {
    return this.port;
  }

  /** 見えている所が動いた・大きさが変わったときに呼ぶものを足す。返す関数で外す。 */
  follow(f: () => void): () => void {
    this.followers.add(f);
    return () => this.followers.delete(f);
  }

  /** 差分の反対側とつなぎ、同じ位置にスクロールさせる。 */
  link(peer: TextSurface | undefined): void {
    this.peer = peer;
    if (peer) this.lead({ top: peer.port.top, left: peer.port.left }, false);
  }

  /** 大きさ（px）が変わった。隠れている間は 0。 */
  resized(width: number, height: number): void {
    const { port } = this;
    if (width === port.width && height === port.height) return;
    const back = port.height === 0 && port.top > 0;
    port.width = width;
    port.height = height;
    if (height === 0) return;
    this.sizeBody();
    // 隠れている間に位置を失っていたら戻す。大きさが変わると、WebView が位置を直していることもある
    const { scroll } = this.els;
    if (back) scroll.scrollTop = port.top;
    port.top = scroll.scrollTop;
    port.left = scroll.scrollLeft;
    this.leadPeer();
    this.draw();
    this.moved();
  }

  /** 行のほか（カーソル・選択・行番号の幅・印）が変わった。 */
  setView(view: TextView): void {
    this.view = view;
    this.applyView();
    this.draw();
  }

  setColors(colors: Readonly<Record<string, string>>): void {
    this.look = { ...this.look, spans: new SpanMaker(colors) };
    this.rows.clear();
    this.applyView();
    this.draw();
  }

  /** 行が変わった。other なら、別の文章に替わった。 */
  linesChanged(other: boolean): void {
    if (other) {
      this.holder.reset();
      this.stop();
    }
    this.sizeBody();
    this.rows.update(this.held.total);
    this.overlay();
    this.draw();
    if (this.waiting && this.has(this.waiting.to.top)) this.go();
    this.moved();
  }

  /** 画像が届いた。 */
  imagesChanged(): void {
    this.drawImages();
  }

  /** 最初から始まった。頼んだことを忘れる（位置は、この後 shj が決める）。 */
  renew(): void {
    this.holder.reset();
    this.stop();
  }

  /** 今の位置（px）。 */
  get position(): ScrollPos {
    return { top: this.port.top, left: this.port.left };
  }

  /** 前に出していた位置から始める（置き場所が替わって作り直したとき）。 */
  startAt(pos: ScrollPos): void {
    this.put(pos, false);
  }

  /**
   * shj に頼まれて、行 top・桁 left へ動かす。jump なら続けて動かさない（別の文章に替わったとき）。
   * 行がまだ無ければ、頼んで、届いてから動かす。
   */
  scrollTo(top: number, left: number, jump: boolean): void {
    const to = {
      top: Math.min(top * this.cell.h, this.maxTop()),
      left: left * this.cell.w,
    };
    const goal = this.goal;
    if (goal?.top === to.top && goal.left === to.left) return;
    // 差分の反対側が同じ所へ動いている。つないであるので、付いて動く
    if (this.peer?.goal?.top === to.top) return;
    clearTimeout(this.waiting?.timer);
    this.waiting = {
      to,
      jump,
      timer: window.setTimeout(() => this.go(), WAIT_LINES_MS),
    };
    if (this.port.height === 0 || this.has(to.top)) this.go();
    else this.hold(to.top);
  }

  /** 画面の (x, y)（見えている所の左上から。px）の行と桁。 */
  at(x: number, y: number): Place {
    return hit(x, y, this.port, this.cell);
  }

  dispose(): void {
    this.els.scroll.removeEventListener("scroll", this.onScroll);
    this.els.scroll.removeEventListener("wheel", this.onWheel);
    cancelAnimationFrame(this.raf);
    clearTimeout(this.reportTimer);
    clearTimeout(this.settle);
    clearTimeout(this.waiting?.timer);
    this.peer = undefined;
  }

  // ---- スクロール ----

  /** 向かっている位置。 */
  private get goal(): ScrollPos | undefined {
    return this.ease.goal ?? this.waiting?.to;
  }

  /** 反対側に合わせて動かす。 */
  private lead(to: ScrollPos, byUser: boolean): void {
    this.stop();
    this.led = to;
    this.put(to, byUser);
  }

  private maxTop(): number {
    return Math.max(0, this.held.total * this.cell.h - this.port.height);
  }

  /** 位置 top（px）で見えるはずの行を、全部持っているか。 */
  private has(top: number): boolean {
    const h = this.held;
    const first = Math.floor(top / this.cell.h);
    const last = Math.ceil((top + this.port.height) / this.cell.h);
    return first >= h.from && Math.min(last, h.total) <= h.from + h.rows.length;
  }

  /** 待っていた位置へ動き始める。 */
  private go(): void {
    const w = this.waiting;
    if (!w) return;
    clearTimeout(w.timer);
    this.waiting = undefined;
    const to = { ...w.to, top: Math.min(w.to.top, this.maxTop()) };
    this.drive(
      this.ease.start(performance.now(), this.port, to, {
        height: this.port.height,
        rowPx: this.cell.h,
        still: w.jump || this.still.matches,
      }),
      false,
    );
    if (this.ease.active) this.schedule();
    this.settleLater();
  }

  /** 人がスクロールし始めたので、頼まれた動きをやめる。 */
  private stop(): void {
    this.ease.cancel();
    clearTimeout(this.waiting?.timer);
    this.waiting = undefined;
  }

  /** 位置を動かし、反対側も同じ画面の更新で動かす。 */
  private drive(to: ScrollPos, byUser: boolean): void {
    this.led = undefined;
    this.put(to, byUser);
    this.peer?.lead(to, byUser);
  }

  /** 位置を動かす。byUser は、人が動かしたか（知らせ方が違う）。 */
  private put(to: ScrollPos, byUser: boolean): void {
    const { scroll } = this.els;
    if (Math.abs(to.top - this.port.top) >= 0.5) scroll.scrollTop = to.top;
    if (Math.abs(to.left - this.port.left) >= 0.5) scroll.scrollLeft = to.left;
    this.set = byUser ? undefined : to;
  }

  private readonly onWheel = () => this.stop();

  private readonly onScroll = () => {
    const top = this.els.scroll.scrollTop;
    const left = this.els.scroll.scrollLeft;
    const { port } = this;
    if (top === port.top && left === port.left) return;
    if (top !== port.top) this.down = top > port.top;
    port.top = top;
    port.left = left;
    const near = (p: ScrollPos | undefined) =>
      p && Math.abs(top - p.top) < 1.5 && Math.abs(left - p.left) < 1.5;
    if (!near(this.led)) this.led = undefined;
    // 自分で動かした分は、落ち着いてから知らせる
    if (near(this.set)) this.settleLater();
    else {
      this.set = undefined;
      this.reportSoon();
    }
    this.leadPeer();
    this.draw();
    this.moved();
  };

  /** 見えている所が動いたことを、付いて動くものに伝える。 */
  private moved(): void {
    this.vbar.place(this.port.top);
    this.hbar.place(this.port.left);
    for (const f of this.followers) f();
  }

  /** 反対側を、同じ位置に動かす。位置を書くとレイアウトが走るので、行を置き換える前に呼ぶ。 */
  private leadPeer(): void {
    const { peer, port } = this;
    if (!peer || this.led) return;
    if (
      Math.abs(peer.port.top - port.top) >= 0.5 ||
      Math.abs(peer.port.left - port.left) >= 0.5
    )
      peer.lead(this.position, !this.set);
  }

  private reportSoon(): void {
    if (this.reportTimer) return;
    this.reportTimer = window.setTimeout(() => {
      this.reportTimer = 0;
      // shj に頼まれて動いている間は、着いてから知らせる
      if (!this.goal) this.report();
    }, REPORT_MS);
  }

  private settleLater(): void {
    clearTimeout(this.settle);
    this.settle = window.setTimeout(() => {
      if (this.ease.active || this.waiting) this.settleLater();
      else this.report();
    }, SETTLE_MS);
  }

  private report(): void {
    if (this.port.height === 0) return;
    // 行の途中で止まっているときは、少しでも見えている行を先頭とする
    const at = {
      top: Math.floor(this.port.top / this.cell.h + 0.02),
      left: Math.round(this.port.left / this.cell.w),
    };
    if (at.top === this.reported.top && at.left === this.reported.left) return;
    this.reported = at;
    this.send({ t: "view", key: this.key, ...at });
  }

  // ---- 描く ----

  /** 次の画面の更新で、続けて動かし、作り残したかたまりを作る。 */
  private schedule(): void {
    if (this.raf) return;
    this.raf = requestAnimationFrame((now) => {
      this.raf = 0;
      const to = this.ease.at(now);
      if (to) {
        this.drive(to, false);
        this.schedule();
      }
      this.draw();
    });
  }

  /** 今の位置の周りのかたまりをそろえ、足りない行を頼む。 */
  private draw(): void {
    const { port, cell, held } = this;
    if (port.height === 0) return;
    if (held.total > 0) {
      const v = { top: port.top, height: port.height, down: this.down };
      if (this.rows.arrange(planDraw(v, held.total, cell.h))) this.schedule();
      if (held.rows.length > 0) this.onDrawn();
    }
    const range = this.rows.range();
    if (
      range.from !== this.overlayRange.from ||
      range.to !== this.overlayRange.to
    )
      this.overlay();
    this.hold(this.waiting?.to.top ?? port.top);
  }

  /** 位置 top（px）を見るのに要る行を、足りなければ頼む。 */
  private hold(top: number): void {
    const { held, cell, port } = this;
    const ask = this.holder.next(
      {
        from: Math.floor(top / cell.h),
        to: Math.ceil((top + port.height) / cell.h),
      },
      this.down,
      { from: held.from, to: held.from + held.rows.length },
      held.total,
    );
    if (ask) this.send({ t: "hold", key: this.key, ...ask });
  }

  /** view のうち、行の中身に関わらないものを当てる。 */
  private applyView(): void {
    const { view, port, look } = this;
    const was = look.edit;
    const edit = view.edit;
    this.look = { ...look, edit, side: view.side ?? "" };
    const gutter = gutterCols(edit);
    if (gutter !== port.gutter) {
      port.gutter = gutter;
      this.els.body.style.setProperty("--ed-gutter", `${gutter}ch`);
      this.els.gutter.hidden = gutter === 0;
      this.sizeBody();
    }
    // 行番号の数え方が変わったときだけ、行番号を作り直す
    const base = (e: typeof edit) =>
      e && (e.relative ? `${e.no}|${e.row}|${e.lit}` : "");
    if (base(was) !== base(edit) || look.side !== (view.side ?? ""))
      this.rows.redress();
    this.text.toggleAttribute("data-dim", !!view.dim);
    this.vbar.setMarks(
      view.bar,
      this.held.total,
      this.cell.h,
      this.look.spans.colors,
    );
    this.overlay();
  }

  private sizeBody(): void {
    const { port, cell, held } = this;
    const height = held.total * cell.h;
    // 幅の数え方の端数で 1 桁に満たないはみ出しが出ても、横には動かさない
    const text = (port.gutter + held.wide) * cell.w;
    const width = text > port.width + cell.w ? text + cell.w : 0;
    const { style } = this.els.body;
    style.height = `${height}px`;
    style.width = width ? `${width}px` : "100%";
    style.setProperty("--ed-view", `${port.width}px`);
    this.vbar.resize(port.height, height, port.height);
    this.vbar.place(port.top);
    this.hbar.resize(port.width, width, port.width);
    this.hbar.place(port.left);
    this.vbar.setMarks(
      this.view.bar,
      held.total,
      cell.h,
      this.look.spans.colors,
    );
  }

  /** かたまりに添える、行番号・地・インデントの線。 */
  private dress(first: number, rows: (Row | undefined)[]): HTMLElement[] {
    const { look, cell } = this;
    const top = `${first * cell.h}px`;
    const out: HTMLElement[] = [];
    const put = (host: HTMLElement, el: HTMLElement) => {
      el.style.top = top;
      host.append(el);
      out.push(el);
    };
    if (look.edit) put(this.gutterRows, gutterEl(first, rows, look));
    const under: HTMLElement[] = [];
    rows.forEach((r, i) => {
      const el = r && underEl(r.line, look);
      if (!el) return;
      el.style.top = `${i * cell.h}px`;
      under.push(el);
    });
    const group = (els: HTMLElement[], host: HTMLElement) => {
      if (els.length === 0) return;
      const el = document.createElement("div");
      el.className = "ed-chunk";
      el.append(...els);
      put(host, el);
    };
    group(under, this.under);
    group(guideEls(rows, look), this.guides);
    return out;
  }

  /** カーソル・選択・今の行の強調・画像を、置いてある行の範囲に描き直す。 */
  private overlay(): void {
    const { look, cell } = this;
    const { edit } = look;
    const colors = look.spans.colors;
    const range = this.rows.range();
    this.overlayRange = range;
    const inRange = (row: number) => row >= range.from && row < range.to;
    const px = (row: number) => `${row * cell.h}px`;
    this.drawImages();
    if (!edit) {
      for (const el of [this.band, this.gutterBand, this.current])
        el.hidden = true;
      this.selection.replaceChildren();
      this.cursors.replaceChildren();
      return;
    }
    const row = rowAt(this.held, edit.row);
    const lit = edit.lit && edit.row >= 0;
    const band = lit && !hasSelection(edit) && !row?.line.bg;
    for (const el of [this.band, this.gutterBand]) {
      el.hidden = !band;
      el.style.top = px(edit.row);
    }
    this.current.hidden = !lit || !row;
    this.current.style.top = px(edit.row);
    if (row) this.current.textContent = numberOf(row, edit.row, edit);

    this.selection.replaceChildren(
      ...selectionStrips(edit.selected ?? [], range.from, range.to, (r) => {
        const line = rowAt(this.held, r)?.line;
        // 差分の消した行・番号の無い行は、選べない
        if (!line || line.no < 0 || line.note) return undefined;
        if (look.side === "unified" && line.bg === "diff.del.bg")
          return undefined;
        return lineWidth(line);
      }).map((s) => {
        const el = stripEl("ed-selected", s.from, s.to);
        el.style.top = px(s.row);
        return el;
      }),
    );
    const color = colorOf(colors, edit.color) ?? "";
    this.cursors.replaceChildren(
      ...(edit.focused ? (edit.cursors ?? []) : [])
        .filter((c) => inRange(c.row))
        .map((c) => {
          const el = stripEl("ed-cursor", c.col, c.col + c.w);
          el.style.top = px(c.row);
          el.style.background = color;
          el.append(
            ...look.spans.all([
              { s: charAt(rowAt(this.held, c.row)?.line.t, c.col) },
            ]),
          );
          return el;
        }),
    );
  }

  private drawImages(): void {
    const range = this.rows.range();
    const seen = (this.view.images ?? []).filter(
      (im) => im.row < range.to && im.row + im.rows > range.from,
    );
    for (const im of seen)
      if (this.store.wantsImage(im.blob))
        this.send({ t: "blob", blob: im.blob });
    // 同じ画像を作り直すと、ちらつく
    const key = JSON.stringify(
      seen.map((im) => [im, !!this.store.image(im.blob)]),
    );
    if (this.images.dataset.key === key) return;
    this.images.dataset.key = key;
    this.images.replaceChildren(
      ...seen.flatMap((im) => {
        const src = this.store.image(im.blob);
        return src ? [imageEl(im, src, this.cell)] : [];
      }),
    );
  }
}

/** 行の上に置く画像 1 枚。 */
export function imageEl(
  im: NonNullable<TextView["images"]>[number],
  src: string,
  cell: Cell,
): HTMLImageElement {
  const el = document.createElement("img");
  el.className = "ed-image";
  el.src = src;
  el.alt = "";
  el.style.top = `${im.row * cell.h}px`;
  el.style.height = `${im.rows * cell.h}px`;
  el.style.left = `${im.col}ch`;
  el.style.width = `calc(var(--ed-view, 100%) - ${im.col}ch)`;
  return el;
}

// 文章 1 つの画面。行・行番号・選択・カーソルを置き、スクロールを受け持つ。
//
// - スクロールは WebView のもの（overflow: auto）で、手元に持っている行だけで動く。足りなくなる前に、続きを shj に頼む。
// - 行の DOM は、ここが直に作る（Solid を通さない）。スクロールの間に動くのは、離れたかたまりの出し入れだけ。
// - 大きさは ResizeObserver で受け取って覚え、スクロールの間はレイアウトを測らない。

import { charAt } from "../features/cells.ts";
import { planDraw } from "../features/draw_plan.ts";
import {
  gutterCols,
  hasSelection,
  hit,
  onRightHalf,
  selectionStrips,
  type Cell,
  type TextPort,
} from "../features/geometry.ts";
import { rowAt } from "../features/held.ts";
import { Holder } from "../features/hold.ts";
import type { ScrollPos } from "../features/scroll_ease.ts";
import type {
  EditorStore,
  HeldText,
  Row,
  ScrollAsk,
} from "../features/store.ts";
import { TextScroll, type SavedScroll } from "../features/text_scroll.ts";
import type { Line, Place, TextView, ToEditor } from "../../schema/wire.ts";
import { ChunkRows } from "./chunk_rows.ts";
import { inCols } from "./cell_size.ts";
import {
  gutterEl,
  guideEls,
  lineWidth,
  rowEl,
  stripEl,
  underEl,
  type RowLook,
  numberOf,
} from "./row_dom.ts";
import { ScrollBar } from "./scroll_bar.ts";
import { colorOf, SpanMaker } from "./spans.ts";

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
  /** 見えている高さと幅（px）、行番号の場所の幅（桁） */
  private readonly size = {
    height: 0,
    width: 0,
    // applyView が、最初に必ず当てる
    gutter: -1,
  };
  /** 動ける端（px） */
  private end: ScrollPos = { top: 0, left: 0 };
  private readonly scroll: TextScroll;
  private raf = 0;
  private overlayRange = { from: 0, to: 0 };
  /** 前に頼まれたときの、先頭の行とカーソルの行 */
  private asked = { top: 0, row: -1 };
  /** カーソルが、文章と一緒に動く代わりに、画面の同じ高さに留まっているか（Ctrl+D を押したままなど） */
  private riding = false;
  private readonly holder = new Holder();
  private readonly still = matchMedia("(prefers-reduced-motion: reduce)");
  private readonly followers = new Set<() => void>();

  constructor(o: {
    key: string;
    els: SurfaceEls;
    cell: Cell;
    store: EditorStore;
    view: TextView;
    colors: Readonly<Record<string, string>>;
    send: (m: ToEditor) => void;
  }) {
    this.key = o.key;
    this.els = o.els;
    this.cell = o.cell;
    this.store = o.store;
    this.view = o.view;
    this.send = o.send;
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
    const { scroll } = o.els;
    this.scroll = new TextScroll(
      {
        write: (to) => {
          scroll.scrollTop = to.top;
          scroll.scrollLeft = to.left;
          // 隠れている間は、書いても動かず、0 と読める
          return scroll.clientHeight > 0 ? this.read() : to;
        },
        end: () => this.end,
        has: (top) => this.has(top),
        hold: (top) => this.hold(top),
        moved: () => this.moved(),
        nextFrame: () => this.schedule(),
        still: () => this.still.matches,
        report: (at) => this.send({ t: "view", key: this.key, ...at }),
      },
      o.cell,
    );
    this.vbar = new ScrollBar(
      o.els.vbar,
      false,
      () => this.scroll.at.top,
      (top) => this.scroll.drag({ top }),
    );
    this.hbar = new ScrollBar(
      o.els.hbar,
      true,
      () => this.scroll.at.left,
      (left) => this.scroll.drag({ left }),
    );
    scroll.addEventListener("scroll", this.onScroll, { passive: true });
    scroll.addEventListener("wheel", this.onWheel, { passive: true });
    this.applyView();
  }

  private get held(): HeldText {
    return this.store.text(this.key) ?? NO_TEXT;
  }

  /** 今見えている所。 */
  get seen(): Readonly<TextPort> {
    return { ...this.size, ...this.scroll.at };
  }

  /** 見えている所が動いた・大きさが変わったときに呼ぶものを足す。返す関数で外す。 */
  follow(f: () => void): () => void {
    this.followers.add(f);
    return () => this.followers.delete(f);
  }

  /** 差分の反対側とつなぎ、同じ位置にスクロールさせる。 */
  link(peer: TextSurface): void {
    this.scroll.link(peer.scroll);
  }

  /** 大きさ（px）が変わった。隠れている間は 0。 */
  resized(width: number, height: number): void {
    const { size } = this;
    if (width === size.width && height === size.height) return;
    size.width = width;
    size.height = height;
    if (height > 0) this.sizeBody();
    // 大きさが変わると、WebView が位置を直していることがある
    this.scroll.resized(height, this.read());
    if (height > 0) this.moved();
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
      this.scroll.stop();
    }
    this.sizeBody();
    this.rows.update(this.held.total);
    this.overlay();
    this.moved();
    this.scroll.linesCame();
  }

  /** 画像が届いた。 */
  imagesChanged(): void {
    this.drawImages();
  }

  /** 最初から始まった。頼んだことを忘れる（位置は、この後 shj が決める）。 */
  renew(): void {
    this.holder.reset();
    this.scroll.renew();
  }

  /** 今の位置。作り直した部品に startAt で渡す。 */
  get position(): SavedScroll {
    return this.scroll.saved;
  }

  /** 前に出していた位置から始める（置き場所が替わって作り直したとき）。 */
  startAt(pos: SavedScroll): void {
    this.scroll.restore(pos);
  }

  /** shj に頼まれて、行 top・桁 left へ動かす。jump なら続けて動かさない（別の文章に替わったとき）。 */
  scrollTo(to: ScrollAsk, jump: boolean): void {
    const row = this.view.edit?.row ?? -1;
    const { asked } = this;
    // カーソルと文章が同じ行数だけ動くなら、カーソルは画面の上では動かない。滑らかに動かす間も、そこに留める
    this.riding = !jump && row >= 0 && row - asked.row === to.top - asked.top;
    this.asked = { top: to.top, row };
    this.scroll.ask(to, jump);
    this.ride();
  }

  /** 留まっているカーソルを、動いている途中の文章の上で、着いたときの高さに置く。 */
  private ride(): void {
    const by = this.riding ? -this.scroll.ahead : 0;
    const at = by === 0 ? "" : `translateY(${by}px)`;
    for (const el of [this.cursors, this.band, this.gutterBand])
      if (el.style.transform !== at) el.style.transform = at;
    // 番号は、下を流れる行番号と重なって読めないので、着くまで出さない
    this.current.style.opacity = at && "0";
  }

  /** 動いていれば今の所で止め、まだ shj に知らせていない位置があれば、すぐ知らせる。 */
  reportNow(): void {
    this.scroll.reportNow();
  }

  /** 画面の (x, y)（見えている所の左上から。px）の行と桁。 */
  at(x: number, y: number): Place {
    return hit(x, y, this.seen, this.cell);
  }

  /** 画面の横の位置 x が、その桁の右半分にあるか。 */
  onRightHalf(x: number): boolean {
    return onRightHalf(x, this.seen, this.cell);
  }

  dispose(): void {
    this.els.scroll.removeEventListener("scroll", this.onScroll);
    this.els.scroll.removeEventListener("wheel", this.onWheel);
    cancelAnimationFrame(this.raf);
    this.scroll.dispose();
  }

  // ---- スクロール ----

  private read(): ScrollPos {
    const { scrollTop, scrollLeft } = this.els.scroll;
    return { top: scrollTop, left: scrollLeft };
  }

  /** 位置 top（px）で見えるはずの行を、全部持っているか。 */
  private has(top: number): boolean {
    const h = this.held;
    const first = Math.floor(top / this.cell.h);
    const last = Math.ceil((top + this.size.height) / this.cell.h);
    return first >= h.from && Math.min(last, h.total) <= h.from + h.rows.length;
  }

  private readonly onWheel = () => this.scroll.halt();

  private readonly onScroll = () => this.scroll.scrolled(this.read());

  /** 見えている所が動いた。描き直し、付いて動くものに伝える。 */
  private moved(): void {
    const { top, left } = this.scroll.at;
    this.ride();
    this.draw();
    this.vbar.place(top);
    this.hbar.place(left);
    for (const f of this.followers) f();
  }

  // ---- 描く ----

  /** 次の画面の更新で、続けて動かし、作り残したかたまりを作る。 */
  private schedule(): void {
    if (this.raf) return;
    this.raf = requestAnimationFrame((now) => {
      this.raf = 0;
      this.scroll.step(now);
      if (this.scroll.easing) this.schedule();
      this.draw();
    });
  }

  /** 今の位置の周りのかたまりをそろえ、足りない行を頼む。 */
  private draw(): void {
    const { scroll, cell, held } = this;
    const { height } = this.size;
    if (height === 0) return;
    if (held.total > 0) {
      const v = { top: scroll.at.top, height, down: scroll.down };
      if (this.rows.arrange(planDraw(v, held.total, cell.h))) this.schedule();
    }
    const range = this.rows.range();
    if (
      range.from !== this.overlayRange.from ||
      range.to !== this.overlayRange.to
    )
      this.overlay();
    this.hold(scroll.next);
  }

  /** 位置 top（px）を見るのに要る行を、足りなければ頼む。 */
  private hold(top: number): void {
    const { held, cell } = this;
    const ask = this.holder.next(
      {
        from: Math.floor(top / cell.h),
        to: Math.ceil((top + this.size.height) / cell.h),
      },
      this.scroll.down,
      { from: held.from, to: held.from + held.rows.length },
      held.total,
    );
    if (ask) this.send({ t: "hold", key: this.key, ...ask });
  }

  /** view のうち、行の中身に関わらないものを当てる。 */
  private applyView(): void {
    const { view, size, look } = this;
    const was = look.edit;
    const edit = view.edit;
    this.look = { ...look, edit, side: view.side ?? "" };
    const gutter = gutterCols(edit);
    if (gutter !== size.gutter) {
      size.gutter = gutter;
      this.els.body.style.setProperty("--ed-gutter", inCols(gutter));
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
    const { size, cell, held } = this;
    const height = held.total * cell.h;
    // 幅の数え方の端数で 1 桁に満たないはみ出しが出ても、横には動かさない
    const text = (size.gutter + held.wide) * cell.w;
    const width = text > size.width + cell.w ? text + cell.w : 0;
    this.end = {
      top: Math.max(0, height - size.height),
      left: Math.max(0, width - size.width),
    };
    const { style } = this.els.body;
    style.height = `${height}px`;
    style.width = width ? `${width}px` : "100%";
    style.setProperty("--ed-view", `${size.width}px`);
    this.vbar.resize(size.height, height, size.height);
    this.vbar.place(this.scroll.at.top);
    this.hbar.resize(size.width, width, size.width);
    this.hbar.place(this.scroll.at.left);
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

  /** 行 row の地の色（CSS）。本文の地のままなら空。 */
  groundOf(row: number): string {
    const { edit, spans } = this.look;
    const bg = colorOf(spans.colors, rowAt(this.held, row)?.line.bg);
    return bg ?? (edit?.lit && edit.row === row ? "var(--ed-curline)" : "");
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
    // モードは、カーソルの色の名前で届く
    const typing = edit.color === "mode.insert";
    this.cursors.replaceChildren(
      ...(edit.focused ? (edit.cursors ?? []) : [])
        .filter((c) => inRange(c.row))
        .map((c) => {
          const el = stripEl("ed-cursor", c.col, c.col + c.w);
          el.style.top = px(c.row);
          el.style.background = color;
          if (typing) {
            el.dataset.line = c.col === 0 ? "first" : "";
            el.style.width = "";
            return el;
          }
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
  el.style.left = inCols(im.col);
  el.style.width = `calc(var(--ed-view, 100%) - ${inCols(im.col)})`;
  return el;
}

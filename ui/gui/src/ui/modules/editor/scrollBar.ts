// 文章に重ねる細いスクロールバー。つまみは、スクロールのたびに transform だけを書き換える。

import { barMarks, thumb } from "../../../features/editor/geometry.ts";
import type { Scroll, MarkKind } from "../../../features/editor/wire.ts";

const MARK_COLOR: Readonly<Record<MarkKind, string>> = {
  "": "",
  added: "diff.add.sign",
  deleted: "diff.del.sign",
  modified: "diff.mod.sign",
  // スクロールバーには出ない
  diag: "",
  thread: "",
  note: "",
};

export class ScrollBar {
  private readonly el: HTMLElement;
  private readonly knob: HTMLElement;
  private readonly marksEl: HTMLElement;
  private readonly across: boolean;
  private seen = 0;
  private all = 0;
  private track = 0;
  private size = 0;
  private wasMarks = "";

  /** el はバーの場所。across なら横のバー。onMove は、つまみを動かした・バーを押したときに行きたい位置（px）で呼ぶ。 */
  constructor(
    el: HTMLElement,
    across: boolean,
    pos: () => number,
    onMove: (pos: number) => void,
  ) {
    this.el = el;
    this.across = across;
    this.marksEl = document.createElement("div");
    this.knob = document.createElement("div");
    this.knob.className = "ed-knob";
    el.append(this.knob, this.marksEl);
    el.addEventListener("pointerdown", (e) => {
      if (e.button !== 0) return;
      e.preventDefault();
      e.stopPropagation();
      const at = (ev: PointerEvent) => {
        const r = el.getBoundingClientRect();
        return across ? ev.clientX - r.left : ev.clientY - r.top;
      };
      // つまみの外を押したら、そこを真ん中にして、続けて動かせる
      if (e.target !== this.knob)
        onMove((at(e) / this.track) * this.all - this.seen / 2);
      const from = { at: at(e), pos: pos() };
      const ratio = () =>
        (this.all - this.seen) / Math.max(1, this.track - this.size);
      el.setPointerCapture(e.pointerId);
      const move = (ev: PointerEvent) =>
        onMove(from.pos + (at(ev) - from.at) * ratio());
      const end = () => {
        el.removeEventListener("pointermove", move);
        el.removeEventListener("pointerup", end);
        el.removeEventListener("pointercancel", end);
      };
      el.addEventListener("pointermove", move);
      el.addEventListener("pointerup", end);
      el.addEventListener("pointercancel", end);
    });
  }

  /** 見えている長さ seen・全体の長さ all・バーの長さ track（px）が変わった。 */
  resize(seen: number, all: number, track: number): void {
    Object.assign(this, { seen, all, track });
    const t = thumb(0, seen, all, track);
    this.size = t?.size ?? 0;
    this.knob.hidden = !t;
    this.knob.style[this.across ? "width" : "height"] = `${this.size}px`;
    if (this.across) this.el.hidden = !t;
  }

  /** 位置 pos（px）にスクロールした。 */
  place(pos: number): void {
    const t = thumb(pos, this.seen, this.all, this.track);
    if (!t) return;
    this.knob.style.transform = this.across
      ? `translateX(${t.at}px)`
      : `translateY(${t.at}px)`;
  }

  /** 変更の印。 */
  setMarks(
    bar: Scroll | undefined,
    total: number,
    rowPx: number,
    colors: Readonly<Record<string, string>>,
  ): void {
    const marks = barMarks(bar?.marks ?? [], total, this.track, rowPx);
    const key = JSON.stringify([marks, bar?.dim, colors["dim"]]);
    if (key === this.wasMarks) return;
    this.wasMarks = key;
    this.marksEl.replaceChildren(
      ...marks.map((m) => {
        const el = document.createElement("div");
        el.className = "ed-bar-mark";
        el.style.top = `${m.top}px`;
        el.style.height = `${m.height}px`;
        el.style.background =
          colors[bar?.dim ? "dim" : MARK_COLOR[m.kind]] ?? "";
        return el;
      }),
    );
  }
}

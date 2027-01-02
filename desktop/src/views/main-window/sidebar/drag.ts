// サイドバーの帯とタブの行を、つかむ所（.grip）からのドラッグで上下に並べ替える（#236, #259）。
// 動くのは上下だけ。つかんだ行はマウスについて動き、ほかの行は入る場所を空けるようによける（どちらも transform。よける動きの速さは CSS の transition）。
// 落とし先は、つかんだ行の端が、隣の行の 4 分の 1 を越えたかで決める（下へなら下端、上へなら上端。越えたら、その行はよける）。
// つかんだ行は不透明で、手を離すと落ちる先までなめらかに動いてから並べ替える（#311）。落ちる先には、薄い枠を出す。
// 並びそのものは持たない（落とし先を「どの行の前か」で呼ぶ側に返し、features/workspaces/ の controller が model.ts の moveBefore・moveTabBefore で動かして覚える）。
// DOM を触るのは startDrag だけ。落とし先を決める dropBefore、よける量を決める layoutShifts と、自動のスクロールの量 edgeScroll は DOM を使わない。
//
// 行の DOM は、ドラッグの途中でも作り直される（サイドバーの行は、ターミナルの題名や git の知らせで作り直される）。
// そのため、行の要素を覚えず、動くたびに items() で引き直す。動かしている行も、そのたびに印を付け直す。
//
// 行はサイドバーの zoom の中にある（sidebar.css の .sidebar）。位置・移動量はここでは全部、画面の値（getBoundingClientRect・clientY）で数える。
// zoom の中の CSS の値（transform）とやり取りする所（currentShift で読む・applyDrag と landThenSettle で書く）でだけ、cssZoom.ts で直す（#711）。

import { isComposingKey } from "#ui-kit/ime.ts";
import {
  cssToScreen,
  effectiveZoom,
  screenBox,
  screenPoint,
  screenToCss,
} from "../cssZoom.ts";

/** 並びの 1 行（key は行を指すもの、mid は画面での縦の真ん中、span は真ん中を測った要素の高さ）。 */
export interface DragItem {
  key: string;
  mid: number;
  span: number;
}

/** つかんだ行の端が、隣の行のこの割合に入ったら、その行はよける。 */
export const DODGE_FRACTION = 0.25;

/**
 * y に落としたとき、どの行の前に入るか（一番後ろなら null）。
 * 動かしている行（self）は数えない。items は上から順。
 * y は、下へ動かしているとき（down）はつかんだ行の下端、上へなら上端。隣の行の端から DODGE_FRACTION だけ入ったところで、その行を越えたことにする。
 */
export function dropBefore(
  items: readonly DragItem[],
  self: string,
  y: number,
  down = false,
): string | null {
  for (const it of items) {
    if (it.key === self) continue;
    const quarter = it.span * DODGE_FRACTION;
    // 下へは行の上端から 4 分の 1、上へは行の下端から 4 分の 1 の位置
    const trigger = down
      ? it.mid - it.span / 2 + quarter
      : it.mid + it.span / 2 - quarter;
    if (trigger > y) return it.key;
  }
  return null;
}

/** 並びの 1 行の、動かす前の縦の位置（top は画面での上端、height は高さ）。 */
export interface DragSlot {
  key: string;
  top: number;
  height: number;
}

/**
 * i 番目の行が占める 1 行分の幅（行間も）。次の行の上端までの距離。一番後ろなら、行の高さに前の行との間を足す（前の行も無ければ行の高さ）。
 * よける量（layoutShifts）と落ちる先の位置（dropTop）が、同じ幅で計算するための関数。
 */
function slotSpan(items: readonly DragSlot[], i: number): number {
  const s = items[i]!;
  const next = items[i + 1];
  const prev = items[i - 1];
  if (next) return next.top - s.top;
  return prev ? s.height + (s.top - (prev.top + prev.height)) : s.height;
}

/**
 * つかんだ行（self）が before の行の前に入るとき、ほかの行がよける量（px。下へなら正）。
 * items は動かす前の位置で、上から順（self も含む）。つかんだ行が抜けた空きと、入る空きの間にある行だけが、1 行分（行間も）動く。
 */
export function layoutShifts(
  items: readonly DragSlot[],
  self: string,
  before: string | null,
): Map<string, number> {
  const out = new Map<string, number>();
  const i = items.findIndex((it) => it.key === self);
  if (i < 0) return out;
  const s = items[i]!;
  const others = items.filter((it) => it.key !== self);
  if (others.length === 0) return out;
  const slot = slotSpan(items, i);
  const found =
    before === null ? -1 : others.findIndex((o) => o.key === before);
  const j = found < 0 ? others.length : found;
  others.forEach((o, k) => {
    let d = 0;
    if (k < i && k >= j) d = slot;
    else if (k >= i && k < j) d = -slot;
    out.set(o.key, d);
  });
  return out;
}

/** 動かしてよいほど離れたか（押しただけ・少し手が触れただけでは始めない）。 */
export const DRAG_THRESHOLD = 4;

/** 一覧の端から、この距離（px）に入ると、一覧を自動でスクロールする。 */
export const EDGE = 28;

/**
 * 押している位置 y のときの、1 フレームのスクロール量（上なら負、下なら正、端から離れていれば 0）。
 * top・bottom は一覧の上端・下端。端に近いほど速い。
 */
export function edgeScroll(y: number, top: number, bottom: number): number {
  if (y < top + EDGE) return -Math.ceil((top + EDGE - y) / 3);
  if (y > bottom - EDGE) return Math.ceil((y - (bottom - EDGE)) / 3);
  return 0;
}

/** つかんだ行の、動かした量と、落とし先を決める位置。 */
export interface DragPosition {
  /** つかんだ行の移動量（px。下へなら正） */
  shift: number;
  /** この位置を、ほかの行の端と比べて落とし先を決める */
  probe: number;
  /** 下へ動かしているか（probe がつかんだ行の下端か、上端か） */
  down: boolean;
}

/**
 * つかんだ行（self）を want（px）動かしたいときの、実際の移動量と落とし先を決める位置。
 * 下へ動かすときは、つかんだ行の下端を、上へ動かすときは上端を、ほかの行と比べる（背の高い行でも、空く場所とつかんだ行の位置が合う。上下とも、隣の行の 4 分の 1 に入るとよける。confine で端に止めたときも、端の行の前後に入れる）。
 * confine なら、全部の行の上端から下端までの内に収める（タブの行が、帯の外で切れて見えなくならないように）。
 */
export function dragPosition(
  items: readonly DragSlot[],
  self: string,
  want: number,
  confine: boolean,
): DragPosition | null {
  const s = items.find((it) => it.key === self);
  if (!s) return null;
  let shift = want;
  if (confine) {
    const first = items[0]!;
    const last = items[items.length - 1]!;
    shift = Math.min(
      Math.max(shift, first.top - s.top),
      last.top + last.height - (s.top + s.height),
    );
  }
  return {
    shift,
    probe: shift > 0 ? s.top + shift + s.height : s.top + shift,
    down: shift > 0,
  };
}

/**
 * つかんだ行が、落ちる先に収まったときの上端（画面での位置）。items は動かす前の位置で上から順（self も含む）、shifts は layoutShifts の結果。
 * before の行が空けた場所に入る。一番後ろなら、いちばん後ろの行の下に、行間をあけて入る。
 */
export function dropTop(
  items: readonly DragSlot[],
  self: string,
  before: string | null,
  shifts: ReadonlyMap<string, number>,
): number {
  const i = items.findIndex((it) => it.key === self);
  const s = items[i]!;
  const slot = slotSpan(items, i);
  const b = before === null ? undefined : items.find((it) => it.key === before);
  if (b && b.key !== self) return b.top + (shifts.get(b.key) ?? 0) - slot;
  const last = items.filter((it) => it.key !== self).at(-1);
  if (!last) return s.top;
  return (
    last.top + (shifts.get(last.key) ?? 0) + last.height + (slot - s.height)
  );
}

/** 並びの 1 行の、いまの DOM。 */
export interface DragRow {
  key: string;
  /** 動かす要素（transform を掛ける。つかんだ行に data-dragging、よける行に data-shift を付ける） */
  el: HTMLElement;
  /** 落とし先を決めるために、縦の真ん中を測る要素（el の中） */
  ref: HTMLElement;
}

/** el にいま掛かっている縦の移動量（画面の px）。transition の途中なら、途中の値。transform は zoom の中の CSS の値なので、zoom 倍する。 */
function currentShift(el: HTMLElement, zoom: number): number {
  const t = getComputedStyle(el).transform;
  return t && t !== "none"
    ? cssToScreen(new DOMMatrixReadOnly(t).m42, zoom)
    : 0;
}

/** 行の、動く前の（transform を除いた）位置。transition の途中でも、いまの移動量を引けば元の位置が分かる。 */
function measureRows(rows: readonly DragRow[], zoom: number) {
  return rows.map((r) => {
    const shift = currentShift(r.el, zoom);
    const b = screenBox(r.el);
    const m = screenBox(r.ref);
    return {
      key: r.key,
      el: r.el,
      top: b.top - shift,
      height: b.height,
      mid: m.top - shift + m.height / 2,
      span: m.height,
    };
  });
}

/** el の transform と印を外す。 */
function clearRow(el: HTMLElement) {
  el.removeAttribute("data-dragging");
  el.removeAttribute("data-shift");
  el.removeAttribute("data-dropping");
  el.style.transform = "";
}

/** 落ちる先の枠。画面に固定して重ね（行の DOM を増やすと作り直しの見張りが反応する）、ポインタは通す。 */
function makeSlotMarker(): HTMLElement {
  const m = document.createElement("div");
  m.className = "drag-drop-slot";
  m.setAttribute("aria-hidden", "true");
  document.body.appendChild(m);
  return m;
}

/**
 * 落ちる先の枠を、画面の top（上端）に置く。left・width・height はつかんだ行と同じ。
 * 一覧（scroller）の見えている範囲にだけ出す（一覧の外に、枠だけが浮かないように。上に固定した帯の下までは避けない）。
 */
function placeSlotMarker(
  marker: HTMLElement,
  rect: DOMRect,
  top: number,
  scroller: HTMLElement,
): void {
  const view = screenBox(scroller);
  const t = Math.max(top, view.top);
  const b = Math.min(top + rect.height, view.bottom);
  // zoom-outside: 枠は document.body の直下（makeSlotMarker）で、.sidebar の zoom の外なので、画面の値のまま書く
  marker.style.display = b > t ? "" : "none";
  marker.style.left = `${rect.left}px`;
  marker.style.width = `${rect.width}px`;
  marker.style.top = `${t}px`;
  marker.style.height = `${Math.max(b - t, 0)}px`;
}

/**
 * 手を離したら、つかんだ行（self）を、落ちる先まで（landing px）なめらかに動かしてから settle（片付けと並べ替え）を呼ぶ。
 * 視差効果を減らす設定のときは、動かさずにすぐ settle を呼ぶ。
 */
function landThenSettle(
  self: HTMLElement | undefined,
  landing: number,
  zoom: number,
  settle: () => void,
): void {
  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (!self || reduce) {
    settle();
    return;
  }
  self.setAttribute("data-dropping", "");
  self.style.transform = `translateY(${screenToCss(landing, zoom)}px)`;
  setTimeout(settle, DROP_MS + 20);
}

/** 手を離したとき、つかんだ行が落ちる先まで動くのにかける時間（ms）。CSS の transition（data-dropping）と合わせる。 */
export const DROP_MS = 150;

/** つかんだ行に selfShift、ほかの行に shifts の量（どちらも画面の px）の transform と印を掛ける。transform には zoom で割った CSS の値を入れる。掛けた要素を返す。 */
function applyDrag(
  zoom: number,
  measured: readonly { key: string; el: HTMLElement }[],
  self: string,
  selfShift: number,
  shifts: ReadonlyMap<string, number>,
): HTMLElement[] {
  for (const n of measured) {
    if (n.key === self) {
      n.el.setAttribute("data-dragging", "");
      n.el.removeAttribute("data-shift");
      n.el.style.transform = `translateY(${screenToCss(selfShift, zoom)}px)`;
    } else {
      n.el.removeAttribute("data-dragging");
      n.el.setAttribute("data-shift", "");
      n.el.style.transform = `translateY(${screenToCss(shifts.get(n.key) ?? 0, zoom)}px)`;
    }
  }
  return measured.map((n) => n.el);
}

export interface DragSpec {
  /** 一覧（スクロールする要素）。作り直されない */
  scroller: HTMLElement;
  /** 動かす行のキー */
  self: string;
  /** 並びの全部の行（動かしている行も）を、いまの DOM から引き直して返す。呼ぶたびに引き直すこと */
  rows: () => DragRow[];
  /** true なら、つかんだ行を、全部の行の上端から下端までの内でしか動かさない（タブの行。帯の外で切れて見えなくならないように） */
  confine?: boolean;
  /** 落とした（before は、その行の前。一番後ろなら null）。動かさずに離したときは呼ばない */
  onDrop: (before: string | null) => void;
}

/**
 * つかむ所を押したときに呼ぶ。以降の pointermove / pointerup / Esc を受け持ち、終われば全部外す。
 */
export function startDrag(e: PointerEvent, spec: DragSpec): void {
  if (e.button !== 0) return;
  e.preventDefault(); // 文字の選択やスクロールを始めない
  const startY = screenPoint(e).y;
  let y = startY;
  let active = false;
  let frame = 0;
  let before: string | null = null;
  let grabOffset: number | null = null; // つかんだ行の上端から、押した位置までの距離
  let marked: HTMLElement[] = [];
  let marker: HTMLElement | null = null;
  let zoom = 1; // 行に掛かっている zoom（update のたびに測り直す）
  let landing = 0; // 落ちる先の上端と、つかんだ行の元の上端の差（手を離したときに、ここまで動かす）

  // 行を動かす。行は作り直されることがあるので、毎回いまの DOM から引き直して掛け直す
  const update = () => {
    zoom = effectiveZoom(spec.scroller);
    const measured = measureRows(spec.rows(), zoom);
    const self = measured.find((n) => n.key === spec.self);
    if (!self) return;
    grabOffset ??= startY - self.top;
    const pos = dragPosition(
      measured,
      spec.self,
      y - grabOffset - self.top,
      spec.confine === true,
    )!;
    before = dropBefore(measured, spec.self, pos.probe, pos.down);
    const shifts = layoutShifts(measured, spec.self, before);
    const now = applyDrag(zoom, measured, spec.self, pos.shift, shifts);
    const top = dropTop(measured, spec.self, before, shifts);
    landing = top - self.top;
    marker ??= makeSlotMarker();
    placeSlotMarker(marker, screenBox(self.el), top, spec.scroller);
    for (const el of marked) if (!now.includes(el)) clearRow(el);
    marked = now;
  };

  // 行が作り直されたら（題名や git の知らせ）、新しい行にも掛け直す
  const observer = new MutationObserver(() => {
    if (active) update();
  });
  observer.observe(spec.scroller, { childList: true, subtree: true });

  // 一覧の端にいるあいだは、フレームごとにスクロールする
  const tick = () => {
    frame = 0;
    if (!active) return;
    const r = screenBox(spec.scroller);
    const dy = edgeScroll(y, r.top, r.bottom);
    if (dy === 0) return;
    spec.scroller.scrollTop += dy;
    update();
    frame = requestAnimationFrame(tick);
  };

  const move = (ev: PointerEvent) => {
    y = screenPoint(ev).y;
    if (!active) {
      if (Math.abs(y - startY) < DRAG_THRESHOLD) return;
      active = true;
      document.body.style.cursor = "grabbing";
    }
    update();
    if (frame === 0) frame = requestAnimationFrame(tick);
  };

  const finish = (drop: boolean) => {
    const wasActive = active;
    active = false;
    window.removeEventListener("pointermove", move, true);
    window.removeEventListener("pointerup", up, true);
    window.removeEventListener("pointercancel", cancel, true);
    window.removeEventListener("keydown", key, true);
    window.removeEventListener("blur", cancel);
    if (frame !== 0) cancelAnimationFrame(frame);
    observer.disconnect();
    document.body.style.cursor = "";
    const settle = () => {
      marker?.remove();
      marker = null;
      for (const el of marked) clearRow(el);
      for (const r of spec.rows()) clearRow(r.el);
      if (wasActive && drop) spec.onDrop(before);
    };
    if (wasActive && drop) {
      landThenSettle(
        marked.find((el) => el.hasAttribute("data-dragging")),
        landing,
        zoom,
        settle,
      );
    } else {
      settle();
    }
  };
  const up = () => finish(true);
  const cancel = () => finish(false);
  const key = (ev: KeyboardEvent) => {
    if (isComposingKey(ev)) return;
    if (ev.key !== "Escape") return;
    ev.preventDefault();
    ev.stopPropagation();
    finish(false);
  };

  window.addEventListener("pointermove", move, true);
  window.addEventListener("pointerup", up, true);
  window.addEventListener("pointercancel", cancel, true);
  window.addEventListener("keydown", key, true);
  window.addEventListener("blur", cancel);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const items = [
    { key: "a", mid: 10, span: 20 },
    { key: "b", mid: 30, span: 20 },
    { key: "c", mid: 50, span: 20 },
  ];

  describe("dropBefore", () => {
    // 高さ 20 の行が上端 0・20・40 にある（隣の行の 4 分の 1 は 5px）
    it("上へ動かすとき、行の下端から 4 分の 1 に上端が入ると、その行の前に入る", () => {
      expect(dropBefore(items, "x", 14)).toBe("a");
      expect(dropBefore(items, "x", 15)).toBe("b");
      expect(dropBefore(items, "x", 34)).toBe("b");
      expect(dropBefore(items, "x", 35)).toBe("c");
    });
    it("下へ動かすとき、行の上端から 4 分の 1 に下端が入ると、その行はよける", () => {
      expect(dropBefore(items, "x", 4, true)).toBe("a");
      expect(dropBefore(items, "x", 5, true)).toBe("b");
      expect(dropBefore(items, "x", 24, true)).toBe("b");
      expect(dropBefore(items, "x", 25, true)).toBe("c");
    });
    it("どの行も越えていなければ、一番後ろ（null）", () => {
      expect(dropBefore(items, "x", 80)).toBeNull();
      expect(dropBefore(items, "x", 80, true)).toBeNull();
    });
    it("動かしている行は数えない", () => {
      expect(dropBefore(items, "b", 20)).toBe("c");
      expect(dropBefore(items, "c", 80)).toBeNull();
    });
  });

  describe("dropTop", () => {
    const slots = [
      { key: "a", top: 0, height: 20 },
      { key: "b", top: 24, height: 20 },
      { key: "c", top: 48, height: 20 },
      { key: "d", top: 72, height: 20 },
    ];
    const at = (self: string, before: string | null) =>
      dropTop(slots, self, before, layoutShifts(slots, self, before));
    it("元の場所に落とすなら、元の上端", () => {
      expect(at("b", "c")).toBe(24);
      expect(at("d", null)).toBe(72);
    });
    it("下へ落とすと、前の行が空けた場所の上端", () => {
      expect(at("a", "c")).toBe(24);
      expect(at("a", null)).toBe(72);
    });
    it("上へ落とすと、その行がいた場所の上端", () => {
      expect(at("d", "b")).toBe(24);
      expect(at("d", "a")).toBe(0);
    });
  });

  describe("edgeScroll", () => {
    it("端から離れていれば 0", () => {
      expect(edgeScroll(200, 0, 400)).toBe(0);
    });
    it("上の端に寄ると負、下の端に寄ると正で、端に近いほど速い", () => {
      expect(edgeScroll(20, 0, 400) < 0).toBeTruthy();
      expect(edgeScroll(380, 0, 400) > 0).toBeTruthy();
      expect(edgeScroll(0, 0, 400) < edgeScroll(20, 0, 400)).toBeTruthy();
      expect(edgeScroll(400, 0, 400) > edgeScroll(380, 0, 400)).toBeTruthy();
    });
  });

  describe("layoutShifts", () => {
    // 高さ 20・行間 4 の 4 行
    const slots = [
      { key: "a", top: 0, height: 20 },
      { key: "b", top: 24, height: 20 },
      { key: "c", top: 48, height: 20 },
      { key: "d", top: 72, height: 20 },
    ];
    const obj = (m: Map<string, number>) => Object.fromEntries(m);

    it("元の場所のままなら、だれもよけない", () => {
      expect(obj(layoutShifts(slots, "b", "c"))).toStrictEqual({
        a: 0,
        c: 0,
        d: 0,
      });
    });
    it("下へ動かすと、間にある行が 1 行分（行間も）上へよける", () => {
      expect(obj(layoutShifts(slots, "a", "d"))).toStrictEqual({
        b: -24,
        c: -24,
        d: 0,
      });
      expect(obj(layoutShifts(slots, "a", null))).toStrictEqual({
        b: -24,
        c: -24,
        d: -24,
      });
    });
    it("上へ動かすと、間にある行が 1 行分下へよける", () => {
      expect(obj(layoutShifts(slots, "d", "b"))).toStrictEqual({
        a: 0,
        b: 24,
        c: 24,
      });
      expect(obj(layoutShifts(slots, "c", "a"))).toStrictEqual({
        a: 24,
        b: 24,
        d: 0,
      });
    });
    it("一番後ろの行は、前の行との間を行間として使う", () => {
      expect(obj(layoutShifts(slots, "d", "a"))).toStrictEqual({
        a: 24,
        b: 24,
        c: 24,
      });
    });
    it("動かす行しか無ければ何も返さない", () => {
      expect(layoutShifts([slots[0]!], "a", null).size).toBe(0);
    });
  });

  describe("dragPosition", () => {
    // 高さ 20・行間 4。a は背が高く（高さ 60）、ヘッダー（真ん中）は上から 10
    const slots = [
      { key: "a", top: 0, height: 60, mid: 10, span: 20 },
      { key: "b", top: 64, height: 20, mid: 74, span: 20 },
      { key: "c", top: 88, height: 20, mid: 98, span: 20 },
    ];
    it("上へは上端、下へは下端を比べる", () => {
      expect(dragPosition(slots, "b", -10, false)).toStrictEqual({
        shift: -10,
        probe: 54,
        down: false,
      });
      expect(dragPosition(slots, "a", 20, false)).toStrictEqual({
        shift: 20,
        probe: 80,
        down: true,
      });
    });
    it("背の高い行は、下端が下の行の 4 分の 1 に入るまで、下の行がよけない", () => {
      const p = dragPosition(slots, "a", 4, false)!;
      expect(dropBefore(slots, "a", p.probe, p.down)).toBe("b");
      const q = dragPosition(slots, "a", 10, false)!;
      expect(dropBefore(slots, "a", q.probe, q.down)).toBe("c");
    });
    it("confine なら、全部の行の上端から下端までの内に収める", () => {
      expect(dragPosition(slots, "b", -500, true)!.shift).toBe(-64);
      expect(dragPosition(slots, "b", 500, true)!.shift).toBe(24);
      expect(dragPosition(slots, "b", 500, false)!.shift).toBe(500);
    });
    it("つかんだ行が無ければ null", () => {
      expect(dragPosition(slots, "x", 0, false)).toBeNull();
    });
  });

  describe("dragPosition: 一番上へ動かす", () => {
    // 2 行目より下には上の枠（1px）があり、真ん中が行の上端から 11px の所にある
    const tabs = [
      { key: "a", top: 0, height: 20, mid: 10, span: 20 },
      { key: "b", top: 21, height: 20, mid: 32, span: 20 },
    ];
    it("confine で一番上に止めても、一番上の行の前に入れる", () => {
      const p = dragPosition(tabs, "b", -500, true)!;
      expect(p.shift).toBe(-21);
      expect(dropBefore(tabs, "b", p.probe, p.down)).toBe("a");
    });
  });
}

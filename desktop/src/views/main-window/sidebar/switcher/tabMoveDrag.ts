// Workspace switcher（createSwitcher.ts。リーダーの w）の右の列のタブの行を、つかむ所からのドラッグで動かす（#308）。
// 同じワークスペースの中での並べ替えと、別のワークスペースへの移動を、同じドラッグでする。
// サイドバーの行の並べ替え（../drag.ts）は「1 つの列の中で、行がよけて場所を空ける」作りで、つかんだ行が列の中に居続けることを前提にしている。
// ここでは、ドラッグ中に右の列が別のワークスペースのタブに替わる（つかんだ行は列から居なくなる）ので、別の作りにした：
// つかんだ行の写し（ゴースト）がポインタについて動き、入る位置には線を出す。行はよけない。
// - 左のワークスペースの行の上へ来たら onOver を呼ぶ（Workspace switcher がその行を選び、右の列がそのワークスペースのタブに替わる）。
// - 右の列の上で離すと、線の位置（ポインタの高さより下にある最初の行の前。無ければ一番後ろ）に入る。空のワークスペースでは一番後ろ（＝最初）。
// - 左の行の上で離すと、そのワークスペースの一番後ろに入る。
// - それ以外の所で離す・Esc・Window からフォーカスが外れたら、やめる（onCancel）。
// 並びそのものは持たない（落とし先を呼ぶ側に返し、features/workspaces/tabs/controller.ts の moveTab が動かして覚える）。
// 落とし先を決めるのは、DOM を使わない関数（workspaceAt・dropTarget・insertBefore）。
// DOM を触るのは、行を測る measure*・結果を画面に出す show*・イベントを受け持つ startTabDrag。

import { isComposingKey } from "#ui-kit/ime.ts";
import { effectiveZoom, screenBox, screenPoint } from "../../cssZoom.ts";
import { DRAG_THRESHOLD, edgeScroll } from "../drag.ts";

/** 右の列の 1 行（key は行を指すもの、top・bottom は画面での上端・下端）。 */
export interface InsertItem {
  key: string;
  top: number;
  bottom: number;
}

/** 入る位置（before は、その行のすぐ前。一番後ろなら null。y は線を出す高さ）。 */
export interface InsertAt {
  before: string | null;
  y: number;
}

/**
 * 高さ y に落としたとき、どの行の前に入るかと、線を出す高さ。items は上から順（つかんだ行 self も含んでよい）。
 * 行の真ん中より上なら、その行の前。つかんだ行は数えない（同じ列の中で動かすとき、自分の前には入れない）。
 * どの行の真ん中よりも下なら一番後ろ（線は最後の行の下端）。行が無ければ一番後ろで、線は emptyY（列の上端）。
 */
export function insertBefore(
  items: readonly InsertItem[],
  self: string,
  y: number,
  emptyY: number,
): InsertAt {
  const others = items.filter((it) => it.key !== self);
  for (const it of others)
    if (y < (it.top + it.bottom) / 2) return { before: it.key, y: it.top };
  const last = others.at(-1);
  return { before: null, y: last ? last.bottom : emptyY };
}

export interface TabDragSpec {
  /** つかんだタブの行（写しを作る元。ドラッグ中に作り直されてもよい） */
  row: HTMLElement;
  /** つかんだタブのキー（右の列の li.tab-row の data-key） */
  self: string;
  /** 左の一覧（ワークスペースの行 li.switch-row[data-gws] を持ち、スクロールする） */
  left: HTMLElement;
  /** 右の列（タブの行 li.tab-row[data-key] を持ち、スクロールする） */
  right: HTMLElement;
  /** 右の列が、いま出しているワークスペースの id */
  shown: () => string | undefined;
  /** 左のワークスペースの行の上へ来た。右の列を、そのワークスペースのタブに替える */
  onOver: (gws: string) => void;
  /** 落とした（ワークスペース gws の、before のタブの前。一番後ろなら null） */
  onDrop: (gws: string, before: string | null) => void;
  /** やめた（Esc・落とせない所で離した・Window からフォーカスが外れた） */
  onCancel: () => void;
}

/** 画面での矩形（DOMRect のうち、使う 4 つ）。 */
export interface Box {
  left: number;
  right: number;
  top: number;
  bottom: number;
}

const inside = (r: Box, x: number, y: number) =>
  x >= r.left && x <= r.right && y >= r.top && y <= r.bottom;

/**
 * ポインタ（x, y）の下にある、左の一覧のワークスペースの行の id。無ければ undefined。
 * 左の一覧（list）はスクロールする。一覧からはみ出して見えていない行の矩形は一覧の箱の外にあるので、ポインタが一覧の中に無ければ当てない。
 */
export function workspaceAt(
  x: number,
  y: number,
  list: Box,
  rows: readonly { gws: string; box: Box }[],
): string | undefined {
  if (!inside(list, x, y)) return undefined;
  return rows.find((r) => inside(r.box, x, y))?.gws;
}

/** いま離したら入る先（ワークスペース gws の、before のタブの前。一番後ろなら null）。lineY は線を出す高さ（線を出さなければ null）。 */
export interface DropTarget {
  gws: string;
  before: string | null;
  lineY: number | null;
}

/**
 * ポインタ（x, y）で離したら入る先。落とせない所なら null。
 * - 左のワークスペースの行の上（over がある）：そのワークスペースの一番後ろ。線は出さない。
 * - 右の列（right）の中：右の列が出しているワークスペース（shown）の、insertBefore の位置。線は、右の列の見えている範囲に収める。
 * - どちらでもない：落とせない。
 * tabs は右の列のタブの行（上から順）、self はつかんだタブ。
 */
export function dropTarget(p: {
  x: number;
  y: number;
  over: string | undefined;
  shown: string | undefined;
  right: Box;
  tabs: readonly InsertItem[];
  self: string;
}): DropTarget | null {
  if (p.over !== undefined) return { gws: p.over, before: null, lineY: null };
  if (p.shown === undefined || !inside(p.right, p.x, p.y)) return null;
  const at = insertBefore(p.tabs, p.self, p.y, p.right.top);
  return {
    gws: p.shown,
    before: at.before,
    lineY: Math.min(Math.max(at.y, p.right.top), p.right.bottom),
  };
}

/** 左の一覧の、ワークスペースの行（いまの DOM）。 */
const leftRows = (left: HTMLElement) => [
  ...left.querySelectorAll<HTMLElement>("li.switch-row[data-gws]"),
];

/** 右の列の、タブの行（いまの DOM）。 */
const tabRows = (right: HTMLElement) => [
  ...right.querySelectorAll<HTMLElement>("li.tab-row[data-key]"),
];

/** ポインタの下にある、左の一覧のワークスペースの行の id（いまの DOM を測る）。 */
function measureOver(left: HTMLElement, x: number, y: number) {
  return workspaceAt(
    x,
    y,
    screenBox(left),
    leftRows(left).map((el) => ({
      gws: el.dataset.gws!,
      box: screenBox(el),
    })),
  );
}

/** 右の列のタブの行の位置（いまの DOM を測る）。 */
function measureTabs(right: HTMLElement): InsertItem[] {
  return tabRows(right).map((el) => {
    const r = screenBox(el);
    return { key: el.dataset.key!, top: r.top, bottom: r.bottom };
  });
}

/** 落とすと入るワークスペースの行（over）と、つかんだタブの元の行（self）に印を付ける。ほかの行の印は外す。 */
function showMarks(
  spec: Pick<TabDragSpec, "left" | "right">,
  over: string | undefined,
  self: string | undefined,
) {
  for (const el of leftRows(spec.left))
    el.toggleAttribute(
      "data-drop-target",
      over !== undefined && el.dataset.gws === over,
    );
  for (const el of tabRows(spec.right))
    el.toggleAttribute(
      "data-drag-source",
      self !== undefined && el.dataset.key === self,
    );
}

/** 入る位置の線を、右の列の幅で、高さ y に出す（y が null なら隠す）。 */
function showLine(line: HTMLElement, right: Box, y: number | null) {
  line.style.display = y === null ? "none" : "";
  if (y === null) return;
  // zoom-outside: 線は body の直下に置くので、画面の値のまま書く
  line.style.left = `${right.left}px`;
  line.style.width = `${right.right - right.left}px`;
  line.style.top = `${y}px`;
}

/** つかんだ行の写し。ポインタについて動く。元の行と同じ大きさになるよう、行の zoom（sidebar.css の .sidebar）を掛ける。 */
function makeGhost(row: HTMLElement): HTMLElement {
  const rect = screenBox(row);
  const box = document.createElement("div");
  box.className = "tab-drag-ghost";
  // 字の色を、元の行（リキッドグラスの面の上）と同じにする
  Object.assign(box.dataset, { glass: "on" });
  box.setAttribute("aria-hidden", "true");
  // zoom-outside: 写しの箱は body の直下に置くので、画面の値のまま書く（zoom は中の一覧に掛ける）
  box.style.width = `${rect.width}px`;
  box.style.setProperty(
    "--machine-color",
    getComputedStyle(row).getPropertyValue("--machine-color"),
  );
  const ul = document.createElement("ul");
  ul.className = "tab-rows";
  ul.style.zoom = String(effectiveZoom(row));
  ul.style.padding = "0";
  ul.appendChild(row.cloneNode(true));
  box.appendChild(ul);
  document.body.appendChild(box);
  return box;
}

/** 入る位置の線。画面に固定して重ね、ポインタは通す。 */
function makeLine(): HTMLElement {
  const l = document.createElement("div");
  l.className = "tab-drag-line";
  l.setAttribute("aria-hidden", "true");
  document.body.appendChild(l);
  return l;
}

/**
 * タブの行のつかむ所を押したときに呼ぶ。以降の pointermove / pointerup / Esc を受け持ち、終われば全部外す。
 */
export function startTabDrag(e: PointerEvent, spec: TabDragSpec): void {
  if (e.button !== 0) return;
  e.preventDefault(); // 文字の選択やスクロールを始めない
  const { x: startX, y: startY } = screenPoint(e);
  const rect = screenBox(spec.row);
  const grab = { x: startX - rect.left, y: startY - rect.top };
  let x = startX;
  let y = startY;
  let active = false;
  let frame = 0;
  let ghost: HTMLElement | null = null;
  let line: HTMLElement | null = null;
  /** いま離したら入る先。落とせない所なら null */
  let target: DropTarget | null = null;

  // 印と線を、いまのポインタの位置に合わせる。行は作り直されることがあるので、毎回いまの DOM から引き直す
  const update = () => {
    if (!ghost || !line) return;
    // zoom-outside: 写しは body の直下にある
    ghost.style.left = `${x - grab.x}px`;
    ghost.style.top = `${y - grab.y}px`;
    const over = measureOver(spec.left, x, y);
    // 左の行の上へ来たら、右の列をそのワークスペースのタブに替える（Solid はその場で DOM を書き換えるので、このあとに右の列を測る）
    if (over !== undefined && over !== spec.shown()) spec.onOver(over);
    const right = screenBox(spec.right);
    target = dropTarget({
      x,
      y,
      over,
      shown: spec.shown(),
      right,
      tabs: measureTabs(spec.right),
      self: spec.self,
    });
    showMarks(spec, over, spec.self);
    showLine(line, right, target?.lineY ?? null);
  };

  // 一覧の端にいるあいだは、フレームごとにスクロールする（ポインタがある方の一覧）
  const tick = () => {
    frame = 0;
    if (!active) return;
    const scroller = [spec.right, spec.left].find((el) =>
      inside(screenBox(el), x, y),
    );
    if (!scroller) return;
    const r = screenBox(scroller);
    const dy = edgeScroll(y, r.top, r.bottom);
    const before = scroller.scrollTop;
    if (dy !== 0) scroller.scrollTop += dy;
    if (scroller.scrollTop === before) return;
    update();
    frame = requestAnimationFrame(tick);
  };

  const move = (ev: PointerEvent) => {
    ({ x, y } = screenPoint(ev));
    if (!active) {
      if (Math.hypot(x - startX, y - startY) < DRAG_THRESHOLD) return;
      active = true;
      ghost = makeGhost(spec.row);
      line = makeLine();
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
    document.body.style.cursor = "";
    ghost?.remove();
    line?.remove();
    showMarks(spec, undefined, undefined);
    if (!wasActive) return;
    if (drop && target) spec.onDrop(target.gws, target.before);
    else spec.onCancel();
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

  /** 高さ 40 の行を、上端 100 から隙間なく並べる。 */
  const rows = (...keys: string[]): InsertItem[] =>
    keys.map((key, i) => ({ key, top: 100 + i * 40, bottom: 140 + i * 40 }));

  describe("insertBefore（Workspace switcher の、タブの行のドラッグの入る位置。#308）", () => {
    it("行の真ん中より上なら、その行の前。線はその行の上端", () => {
      expect(insertBefore(rows("a", "b", "c"), "x", 110, 0)).toStrictEqual({
        before: "a",
        y: 100,
      });
      expect(insertBefore(rows("a", "b", "c"), "x", 150, 0)).toStrictEqual({
        before: "b",
        y: 140,
      });
    });

    it("どの行の真ん中よりも下なら一番後ろ。線は最後の行の下端", () => {
      expect(insertBefore(rows("a", "b", "c"), "x", 205, 0)).toStrictEqual({
        before: null,
        y: 220,
      });
    });

    it("つかんだ行は数えない（同じワークスペースの中で動かすとき）", () => {
      expect(insertBefore(rows("a", "b", "c"), "a", 110, 0)).toStrictEqual({
        before: "b",
        y: 140,
      });
      expect(insertBefore(rows("a", "b", "c"), "c", 300, 0)).toStrictEqual({
        before: null,
        y: 180,
      });
    });

    it("行が無い（空のワークスペース）なら一番後ろ。線は列の上端", () => {
      expect(insertBefore([], "x", 500, 64)).toStrictEqual({
        before: null,
        y: 64,
      });
      expect(insertBefore(rows("x"), "x", 500, 64)).toStrictEqual({
        before: null,
        y: 64,
      });
    });
  });

  describe("workspaceAt（ポインタの下の、左の一覧のワークスペースの行）", () => {
    // 左の一覧は 0〜200 × 100〜180（2 行ぶん見えている）。3 行目は、一覧からはみ出して見えていない
    const listBox = { left: 0, right: 200, top: 100, bottom: 180 };
    const leftRows = ["g1", "g2", "g3"].map((gws, i) => ({
      gws,
      box: { left: 0, right: 200, top: 100 + i * 40, bottom: 140 + i * 40 },
    }));

    it("ポインタの下の行のワークスペース。行の無い所は undefined", () => {
      expect(workspaceAt(50, 110, listBox, leftRows)).toBe("g1");
      expect(workspaceAt(50, 170, listBox, leftRows)).toBe("g2");
      expect(workspaceAt(300, 110, listBox, leftRows)).toBeUndefined();
    });

    it("一覧からはみ出して見えていない行には当てない（一覧の下のボタンの位置など）", () => {
      expect(workspaceAt(50, 200, listBox, leftRows)).toBeUndefined();
    });
  });

  describe("dropTarget（いま離したら入る先）", () => {
    const right = { left: 220, right: 500, top: 100, bottom: 300 };
    const base = { right, tabs: rows("a", "b", "c"), self: "x", shown: "g2" };

    it("左のワークスペースの行の上なら、そのワークスペースの一番後ろ。線は出さない", () => {
      expect(dropTarget({ ...base, x: 50, y: 110, over: "g1" })).toStrictEqual({
        gws: "g1",
        before: null,
        lineY: null,
      });
    });

    it("右の列の中なら、出しているワークスペースの、ポインタの位置。線はその行の上端", () => {
      expect(
        dropTarget({ ...base, x: 300, y: 150, over: undefined }),
      ).toStrictEqual({
        gws: "g2",
        before: "b",
        lineY: 140,
      });
    });

    it("空のワークスペースの右の列にも落とせる（一番後ろ。線は列の上端）", () => {
      expect(
        dropTarget({ ...base, tabs: [], x: 300, y: 250, over: undefined }),
      ).toStrictEqual({ gws: "g2", before: null, lineY: 100 });
    });

    it("線は、右の列の見えている範囲に収める（スクロールして、行が列の外にあるとき）", () => {
      const scrolled = rows("a", "b", "c").map((r) => ({
        ...r,
        top: r.top - 55,
        bottom: r.bottom - 55,
      }));
      expect(
        dropTarget({
          ...base,
          tabs: scrolled,
          x: 300,
          y: 101,
          over: undefined,
        }),
      ).toStrictEqual({ gws: "g2", before: "b", lineY: 100 });
    });

    it("左の行の上でも右の列の中でもなければ、落とせない", () => {
      expect(
        dropTarget({ ...base, x: 300, y: 400, over: undefined }),
      ).toBeNull();
      expect(
        dropTarget({
          ...base,
          shown: undefined,
          x: 300,
          y: 150,
          over: undefined,
        }),
      ).toBeNull();
    });
  });
}

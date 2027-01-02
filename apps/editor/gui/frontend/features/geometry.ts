// 文章の行・桁と、画面の px の間の計算。文章に重ねるもの（選択・カーソル・ポップアップ・打つ所）の場所も、これで決まる。DOM を使わない。

import type { Area, Edit, Place } from "../../schema/wire.ts";

/** 字 1 つの大きさ（px）。 */
export interface Cell {
  /** 半角 1 文字の幅 */
  w: number;
  /** 行の高さ */
  h: number;
}

/** 行番号の場所の、番号のほかの幅（桁）：印と、番号の左右の空き。 */
const BESIDE_NUMBERS = 5;

/** 行番号の場所の幅（桁）。行番号の無い文章では 0。 */
export function gutterCols(edit: Edit | undefined): number {
  return edit ? String(edit.numbers).length + BESIDE_NUMBERS : 0;
}

/** 文章の見えている所。 */
export interface TextPort {
  /** 見えている所の左上（文章の左上から。px） */
  top: number;
  left: number;
  /** 見えている高さと幅（px） */
  height: number;
  width: number;
  /** 行番号の場所の幅（桁） */
  gutter: number;
}

/**
 * 見えている所の左上から (x, y) px の場所の行と桁。行番号の上では、桁は負の数（一番左の印が -gutter）。
 * 見えている所の外も指してよい。
 */
export function hit(x: number, y: number, p: TextPort, cell: Cell): Place {
  const gutter = p.gutter * cell.w;
  return {
    row: Math.floor((p.top + y) / cell.h),
    col: Math.floor((x < gutter ? x - gutter : x - gutter + p.left) / cell.w),
  };
}

/** hit の x が、その桁の右半分にあるか。 */
export function onRightHalf(x: number, p: TextPort, cell: Cell): boolean {
  const { col } = hit(x, 0, p, cell);
  const left = col < 0 ? p.gutter * cell.w : p.gutter * cell.w - p.left;
  return x - left >= (col + 0.5) * cell.w;
}

/** 行 row・桁 col の左上の、見えている所の左上からの場所（px）。 */
export function spot(
  row: number,
  col: number,
  p: TextPort,
  cell: Cell,
): { x: number; y: number } {
  return {
    x: (p.gutter + col) * cell.w - p.left,
    y: row * cell.h - p.top,
  };
}

/** 画面の box に置いた文章の、行 row・桁 col の左上の、画面の左上からの場所（px）。文章からはみ出す所は、端に寄せる。 */
export function caretSpot(
  at: Place,
  box: Box,
  seen: TextPort,
  cell: Cell,
): { x: number; y: number } {
  const p = spot(at.row, at.col, seen, cell);
  const inside = (x: number, most: number) => Math.max(0, Math.min(x, most));
  return {
    x: box.left + inside(p.x, box.right - box.left - cell.w),
    y: box.top + inside(p.y, box.bottom - box.top - cell.h),
  };
}

/** 入力欄に重ねる、打つ所の場所と大きさ（px）。indent は、1 行目を始める所。above は、欄の上にはみ出していて見せない高さ。 */
export interface FieldSpot {
  x: number;
  y: number;
  width: number;
  height: number;
  indent: number;
  above: number;
}

/**
 * 入力欄 box に重ねる、打つ所。カーソルのある行（行の中の字の場所が at）から欄の下の端までを、欄と同じ幅で覆う。幅がそろうので、
 * 長い字も、欄と同じ所で切れるか折り返す。scrolled は欄を縦にスクロールした量、line は行の高さ。
 */
export function fieldSpot(
  box: Box,
  at: Box,
  scrolled: number,
  line: number,
): FieldSpot {
  const top = box.top - scrolled;
  const row = Math.floor(((at.top + at.bottom) / 2 - top) / line);
  const y = top + row * line;
  return {
    x: box.left,
    y,
    width: box.right - box.left,
    height: box.bottom - y,
    indent: at.left - box.left,
    above: Math.max(0, box.top - y),
  };
}

/** 選んだ範囲があるか。 */
export function hasSelection(edit: Edit): boolean {
  return (edit.selected ?? []).some(
    (a) => a.from.row !== a.to.row || a.from.col !== a.to.col,
  );
}

/** 塗る四角 1 つ：行 row の桁 [from, to)。 */
export interface Strip {
  row: number;
  from: number;
  to: number;
}

/**
 * 選んだ範囲 areas のうち、行 [first, last) にある分を、行ごとの四角にする。行の終わりを含むところは、改行の分の 1 桁も塗る。
 * widthOf は行の文字の幅（塗らない行は undefined）。
 */
export function selectionStrips(
  areas: readonly Area[],
  first: number,
  last: number,
  widthOf: (row: number) => number | undefined,
): Strip[] {
  const out: Strip[] = [];
  for (const a of areas) {
    const end = Math.min(last - 1, a.to.row);
    for (let row = Math.max(first, a.from.row); row <= end; row++) {
      const w = widthOf(row);
      if (w === undefined) continue;
      const from = row === a.from.row ? a.from.col : 0;
      const to = row === a.to.row ? a.to.col : w + 1;
      if (to > from) out.push({ row, from, to });
    }
  }
  return out;
}

/** 重ねて出すものを置ける場所（px）。 */
export interface Box {
  left: number;
  top: number;
  right: number;
  bottom: number;
}

/** 区画の中身の場所 region のうち、文章 text の幅の分。上は、文章の上に空けている所から。 */
export function columnOf(region: Box, text: Box | undefined): Box {
  return text ? { ...region, left: text.left, right: text.right } : region;
}

/**
 * 文章の場所 at（避ける行の上端・下端と、文字の左端）に付ける、大きさ size のものの場所。above なら上に、そうでなければ下に置き、
 * 入らなければ反対側に置く。どちらにも入らなければ、広い側に、入る高さ（height）だけ出す。at の行には重ねない。
 */
export function placeAt(
  at: { x: number; top: number; bottom: number },
  size: { width: number; height: number },
  room: Box,
  above: boolean,
): { x: number; y: number; height: number; above: boolean } {
  const x = Math.max(
    room.left,
    Math.min(at.x, Math.max(room.left, room.right - size.width)),
  );
  const over = Math.max(0, Math.min(at.top, room.bottom) - room.top);
  const under = Math.max(0, room.bottom - Math.max(at.bottom, room.top));
  const fits = (up: boolean) => size.height <= (up ? over : under);
  const up = fits(above) ? above : fits(!above) ? !above : over > under;
  const height = Math.min(size.height, up ? over : under);
  return { x, y: up ? at.top - height : at.bottom, height, above: up };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const cell = { w: 7, h: 14 };

  describe("行・桁と px", () => {
    const port = { top: 140, left: 21, height: 700, width: 700, gutter: 6 };

    it("行番号の幅は、一番大きい番号の桁数 + 5", () => {
      expect(gutterCols({ numbers: 1200 } as Edit)).toBe(9);
      expect(gutterCols(undefined)).toBe(0);
    });

    it("行番号の上は負の桁、文字の上は横のスクロールを足した桁。外も指せる", () => {
      expect(hit(0, 0, port, cell)).toStrictEqual({ row: 10, col: -6 });
      expect(hit(41, 14, port, cell)).toStrictEqual({ row: 11, col: -1 });
      expect(hit(42, 14, port, cell)).toStrictEqual({ row: 11, col: 3 });
      expect(hit(50, -150, port, cell)).toStrictEqual({ row: -1, col: 4 });
    });

    it("spot は hit の逆", () => {
      const { x, y } = spot(12, 9, port, cell);
      expect(hit(x, y, port, cell)).toStrictEqual({ row: 12, col: 9 });
    });

    it("桁の左半分か右半分か。横にスクロールしていても、その桁の中で分ける", () => {
      const rights = (left: number, ...xs: number[]) =>
        xs.filter((x) => onRightHalf(x, { ...port, left }, cell));
      expect(rights(21, 42, 45, 46, 48, 49)).toStrictEqual([46, 48]);
      expect(rights(24, 42, 43, 46, 47)).toStrictEqual([43]);
      expect(rights(24, 35, 39)).toStrictEqual([39]);
    });

    it("カーソルの場所は、文章の場所からはみ出さない", () => {
      const box = { left: 100, top: 50, right: 200, bottom: 150 };
      const seen = { top: 140, left: 0, height: 100, width: 100, gutter: 3 };
      const at = (row: number, col: number) =>
        caretSpot({ row, col }, box, seen, { w: 10, h: 20 });
      expect(at(8, 2)).toStrictEqual({ x: 150, y: 70 });
      expect(at(0, 0)).toStrictEqual({ x: 130, y: 50 });
      expect(at(99, 99)).toStrictEqual({ x: 190, y: 130 });
    });
  });

  it("選んだ範囲を、行ごとの四角にする。改行の分も塗り、範囲の外の行は出さない", () => {
    const areas = [
      { from: { row: 1, col: 2 }, to: { row: 4, col: 3 } },
      { from: { row: 8, col: 0 }, to: { row: 8, col: 0 } },
    ];
    expect(
      selectionStrips(areas, 2, 20, (r) => (r === 3 ? undefined : 10)),
    ).toStrictEqual([
      { row: 2, from: 0, to: 11 },
      { row: 4, from: 0, to: 3 },
    ]);
  });

  describe("文章に重ねるものの場所", () => {
    const room = { left: 0, top: 0, right: 400, bottom: 300 };
    const at = { x: 50, top: 100, bottom: 114 };
    const put = (where: object, width: number, height: number, above = false) =>
      placeAt({ ...at, ...where }, { width, height }, room, above);

    it("入る側に置き、入らなければ反対側に置く", () => {
      const under = { x: 50, y: 114, height: 90, above: false };
      expect(put({}, 100, 90)).toStrictEqual(under);
      expect(put({}, 100, 90, true).y).toBe(10);
      expect(put({ top: 250, bottom: 264 }, 100, 90).y).toBe(160);
    });

    it("どちらにも入らなければ、広い側に入るだけ出し、行に重ねない", () => {
      const under = { x: 50, y: 114, height: 186, above: false };
      expect(put({}, 100, 500, true)).toStrictEqual(under);
    });

    it("右端からはみ出さず、広すぎるものは左端にそろえる", () => {
      expect(put({ x: 350 }, 100, 10).x).toBe(300);
      expect(put({}, 900, 10).x).toBe(0);
    });

    it("検索の箱は、検索している文章の幅で、文章の上に空けた所も使う", () => {
      const region = { left: 200, top: 40, right: 1000, bottom: 700 };
      const left = { left: 200, top: 106, right: 600, bottom: 700 };
      expect(columnOf(region, left)).toStrictEqual({ ...region, right: 600 });
      expect(columnOf(region, undefined)).toBe(region);
    });
  });

  describe("入力欄に重ねる、打つ所", () => {
    const box = { left: 100, top: 40, right: 300, bottom: 60 };
    /** 字が left から始まり、縦は top から bottom までの要素。 */
    const text = (left: number, top: number, bottom: number) => ({
      left,
      top,
      right: left + 22,
      bottom,
    });

    it("字の高さによらず、欄の行に重ね、字の始まる所まで字下げする", () => {
      const want = { x: 100, y: 40, width: 200, height: 20, above: 0 };
      // 字の要素は、行の高さ（20）より低いことも高いこともある
      for (const at of [text(114, 43, 57), text(114, 38.5, 61.5)])
        expect(fieldSpot(box, at, 0, 20)).toStrictEqual({
          ...want,
          indent: 14,
        });
    });

    it("何行もある欄では、字の始まる行から欄の下までに重ねる。その行がスクロールで上に隠れていれば、はみ出す高さを返す", () => {
      const rows = { ...box, bottom: 100 };
      const spot = (top: number, scrolled: number) => {
        const s = fieldSpot(rows, text(121, top, top + 14), scrolled, 20);
        return [s.y, s.height, s.above];
      };
      expect(spot(63, 0)).toStrictEqual([60, 40, 0]);
      expect(spot(58, 5)).toStrictEqual([55, 45, 0]);
      expect(spot(-17, 80)).toStrictEqual([-20, 120, 60]);
    });
  });
}

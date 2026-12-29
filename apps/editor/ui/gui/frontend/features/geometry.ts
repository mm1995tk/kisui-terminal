// 文章の行・桁と、画面の px の間の計算と、重ねて描くものの場所の計算。DOM を使わない。

import type { Row } from "./store.ts";
import type { Area, Edit, MarkKind, Place, Stripe } from "../../schema/wire.ts";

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

/** 行番号の場所に出す文字。番号の無い行では空。 */
export function numberOf(row: Row, at: number, edit: Edit): string {
  if (row.no < 0 || row.line.note) return "";
  if (!edit.relative || row.line.fixed || (edit.lit && at === edit.row))
    return `${row.no + 1}`;
  return `${Math.abs(row.no - edit.no)}`;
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

/** スクロールバーの印 1 つ（px）。 */
export interface BarMark {
  top: number;
  height: number;
  kind: MarkKind;
}

/**
 * 変更のある範囲 stripes を、高さ height px のスクロールバーの印にする。total は全部の行の数。step px の目盛りごとに種類を決め
 * （2 つの種類が重なる所は modified）、続いた目盛りはまとめる。行が少なければ、行の高さ rowPx のとおりに置く。
 */
export function barMarks(
  stripes: readonly Stripe[],
  total: number,
  height: number,
  rowPx: number,
  step = 2,
): BarMark[] {
  const cells = Math.floor(height / step);
  if (cells <= 0 || total <= 0) return [];
  const perRow = Math.min(rowPx / step, cells / total);
  const kinds = new Map<number, MarkKind>();
  for (const s of stripes) {
    const from = Math.floor(s.from * perRow);
    const to = Math.max(from + 1, Math.ceil(s.to * perRow));
    for (let i = from; i < Math.min(to, cells); i++) {
      const was = kinds.get(i);
      kinds.set(i, was === undefined || was === s.kind ? s.kind : "modified");
    }
  }
  const out: BarMark[] = [];
  for (const [i, kind] of [...kinds].sort((a, b) => a[0] - b[0])) {
    const last = out.at(-1);
    if (last?.kind === kind && last.top + last.height === i * step)
      last.height += step;
    else out.push({ top: i * step, height: step, kind });
  }
  return out;
}

/** スクロールバーのつまみの場所（px）。全部見えていれば undefined。 */
export function thumb(
  pos: number,
  seen: number,
  all: number,
  track: number,
  least = 24,
): { at: number; size: number } | undefined {
  if (all <= seen + 0.5 || track <= 0) return undefined;
  const size = Math.min(track, Math.max(least, (seen / all) * track));
  const at =
    (Math.max(0, Math.min(pos, all - seen)) / (all - seen)) * (track - size);
  return { at, size };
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

const rgb = (hex: string): [number, number, number] => {
  const v = Number.parseInt(hex.slice(1), 16) || 0;
  return [(v >> 16) & 255, (v >> 8) & 255, v & 255];
};

/**
 * エディタの地の上で guide の色の線を、地が bg の行に引くときの色。色の付いた行に線が沈まないよう、エディタの地から文字の色までの
 * どのあたりにあるかを、bg の上で保つ。
 */
export function guideOn(
  guide: string,
  bg: string,
  editor: { bg: string; fg: string },
): string {
  if (!bg || bg === editor.bg) return guide;
  const [e, f, g, b] = [rgb(editor.bg), rgb(editor.fg), rgb(guide), rgb(bg)];
  const sum = (c: number[]) => c[0]! + c[1]! + c[2]!;
  const span = sum(f) - sum(e);
  if (span === 0) return guide;
  const t = (sum(g) - sum(e)) / span;
  const c = b.map((v, i) =>
    Math.min(255, Math.max(0, v + Math.round(t * (f[i]! - v)))),
  );
  return `#${c.map((v) => v.toString(16).padStart(2, "0")).join("")}`;
}

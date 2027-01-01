// 項目の並びの 1 行を、部品に分けて出すための計算。DOM を使わない。

import { widthOf } from "./cells.ts";
import type { ListItem, Slice, Span } from "../../schema/wire.ts";

/** 並びの文。 */
export const textOf = (spans: Slice<Span> | undefined): string =>
  (spans ?? []).map((s) => s.s).join("");

/** 並びを、先頭から n 文字（コードポイント）の所で 2 つに分ける。色はそのまま。 */
export function splitAt(
  spans: Slice<Span> | undefined,
  n: number,
): [head: Span[], rest: Span[]] {
  const [head, rest]: [Span[], Span[]] = [[], []];
  let left = n;
  for (const s of spans ?? []) {
    const cs = [...s.s];
    if (left > 0) head.push({ ...s, s: cs.slice(0, left).join("") });
    if (left < cs.length) rest.push({ ...s, s: cs.slice(left).join("") });
    left = Math.max(0, left - cs.length);
  }
  return [head, rest];
}

/** 並びの、桁 col から後ろ。桁の途中にある全角の字は残す。 */
export function splitAtCol(
  spans: Slice<Span> | undefined,
  col: number,
): Span[] {
  let [n, at] = [0, 0];
  for (const c of textOf(spans)) {
    at += widthOf(c);
    if (at > col) break;
    n++;
  }
  return splitAt(spans, n)[1];
}

/** 並びの終わりの、区切りの字（/ と空白）を除く。 */
export function trimEnd(spans: readonly Span[]): Span[] {
  const last = spans.at(-1);
  if (!last) return [];
  return [...spans.slice(0, -1), { ...last, s: last.s.replace(/[/\s]+$/, "") }];
}

/** パスの、フォルダとファイル名。 */
export function pathParts(path: string): { dir: string; name: string } {
  const at = path.lastIndexOf("/");
  return { dir: path.slice(0, Math.max(0, at)), name: path.slice(at + 1) };
}

/** 記号の種類の印：字と、色の組。 */
export interface KindMark {
  sign: string;
  tone: "func" | "type" | "field" | "const" | "var" | "other";
}

/** 記号の種類 kind（internal/core/internal/feature/lspui の名前）の印。 */
export function kindMark(kind: string): KindMark {
  switch (kind) {
    case "func":
    case "method":
    case "ctor":
      return { sign: "ƒ", tone: "func" };
    case "struct":
    case "class":
    case "iface":
    case "type":
    case "enum":
      return { sign: "T", tone: "type" };
    case "field":
    case "prop":
      return { sign: "f", tone: "field" };
    case "const":
    case "value":
      return { sign: "c", tone: "const" };
    case "var":
      return { sign: "x", tone: "var" };
    default:
      return { sign: kind.slice(0, 1), tone: "other" };
  }
}

/** 補完の候補の型。種類の印で分かる語（"func(…)" の func）は除く。 */
export function typeWords(item: ListItem): string {
  const text = textOf(item.detail);
  return item.kind && text.startsWith(item.kind)
    ? text.slice(item.kind.length).trimStart()
    : text;
}

/** 検索に合った行を、ファイルごとにまとめたもの。at は、並びの中の位置。 */
export interface FileHits {
  file: string;
  hits: { item: ListItem; line: number; at: number }[];
}

/** 続いている同じファイルの行をまとめる。どのファイルか分からない行（古い shj）は、文をそのまま名前にする。 */
export function byFile(items: readonly ListItem[]): FileHits[] {
  const out: FileHits[] = [];
  items.forEach((item, at) => {
    const file = item.about?.path ?? textOf(item.label).trim();
    if (out.at(-1)?.file !== file) out.push({ file, hits: [] });
    out.at(-1)!.hits.push({ item, line: item.about?.line ?? 0, at });
  });
  return out;
}

/** 切り替えの項目の文（"[Aa] Match case"）を、印と名前に分ける。 */
export function toggleParts(text: string): { sign: string; name: string } {
  const m = /^\[(.+?)\]\s*(.*)$/.exec(text.trim());
  return m ? { sign: m[1]!, name: m[2]! } : { sign: text.trim(), name: "" };
}

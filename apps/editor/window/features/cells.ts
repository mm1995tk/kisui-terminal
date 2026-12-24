// 文字の並びを、桁の幅に合わせて描ける区間に分ける。幅の数え方は shj と同じ（全角と絵文字は 2 桁、ほかは 1 桁）。
// タブは shj が空白に直してから渡すので、ここには来ない。

import type { Span } from "./wire.ts";

/**
 * 区間の種類。
 * - plain：等幅の字にある文字。そのまま並べれば、1 文字が 1 桁の幅になる
 * - wide：送り幅が 1em の全角の文字。字の間を足して、1 文字を 2 桁の幅にする
 * - box：等幅の字に無い文字 1 つ（絵文字・アイコン・記号）。送り幅が分からないので、w 桁の箱に入れる
 */
export interface Run {
  kind: "plain" | "wide" | "box";
  s: string;
  /** 幅（桁） */
  w: number;
}

const ASCII = /^[\x20-\x7e]*$/;
/** JetBrains Mono にあり、1 桁の幅で並ぶ文字。 */
const PLAIN =
  /^[\x20-\x7e\u00a0-\u024f\u0370-\u03ff\u0400-\u052f\u1e00-\u1eff\u2010-\u2027\u2030-\u205e\u2190-\u2193\u2500-\u259f]$/;
/** 送り幅が 1em の、全角の文字。 */
const WIDE =
  /^[\u1100-\u115f\u2e80-\u303e\u3041-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe30-\ufe6f\uff00-\uff60\uffe0-\uffe6\u{20000}-\u{3fffd}]/u;
/** 2 桁の幅の絵文字。 */
const EMOJI =
  /^[\u231a\u231b\u2329\u232a\u23e9-\u23ec\u23f0\u23f3\u25fd\u25fe\u2614\u2615\u2648-\u2653\u267f\u2693\u26a1\u26aa\u26ab\u26bd\u26be\u26c4\u26c5\u26ce\u26d4\u26ea\u26f2\u26f3\u26f5\u26fa\u26fd\u2705\u270a\u270b\u2728\u274c\u274e\u2753-\u2755\u2757\u2795-\u2797\u27b0\u27bf\u2b1b\u2b1c\u2b50\u2b55\u{1f004}\u{1f0cf}\u{1f18e}\u{1f191}-\u{1f19a}\u{1f200}-\u{1f320}\u{1f32d}-\u{1f335}\u{1f337}-\u{1f37c}\u{1f37e}-\u{1f393}\u{1f3a0}-\u{1f3ca}\u{1f3cf}-\u{1f3d3}\u{1f3e0}-\u{1f3f0}\u{1f3f4}\u{1f3f8}-\u{1f43e}\u{1f440}\u{1f442}-\u{1f4fc}\u{1f4ff}-\u{1f53d}\u{1f54b}-\u{1f54e}\u{1f550}-\u{1f567}\u{1f57a}\u{1f595}\u{1f596}\u{1f5a4}\u{1f5fb}-\u{1f64f}\u{1f680}-\u{1f6c5}\u{1f6cc}\u{1f6d0}-\u{1f6d2}\u{1f6d5}-\u{1f6d7}\u{1f6dc}-\u{1f6df}\u{1f6eb}\u{1f6ec}\u{1f6f4}-\u{1f6fc}\u{1f7e0}-\u{1f7eb}\u{1f7f0}\u{1f90c}-\u{1f93a}\u{1f93c}-\u{1f945}\u{1f947}-\u{1f9ff}\u{1fa70}-\u{1faff}]/u;
/** 前の文字に重なる、幅の無い文字だけの並び。 */
const MARKS = /^[\p{M}\u200b-\u200d\u2060\ufe00-\ufe0f]+$/u;

const segments = new Intl.Segmenter(undefined, { granularity: "grapheme" });

/** 見た目の 1 文字 g の、種類と幅。 */
function kindOf(g: string): { kind: Run["kind"]; w: number } {
  if (PLAIN.test(g)) return { kind: "plain", w: 1 };
  if (MARKS.test(g)) return { kind: "plain", w: 0 };
  if (WIDE.test(g)) return { kind: "wide", w: 2 };
  if (EMOJI.test(g) || g.includes("\ufe0f")) return { kind: "box", w: 2 };
  // 結合の印の付いた字（é の分解した形など）は、元の字の種類に従う
  const base = String.fromCodePoint(g.codePointAt(0)!);
  return base !== g && PLAIN.test(base)
    ? { kind: "plain", w: 1 }
    : { kind: "box", w: 1 };
}

/** s を区間に分ける。 */
export function runsOf(s: string): Run[] {
  if (ASCII.test(s)) return s ? [{ kind: "plain", s, w: s.length }] : [];
  const out: Run[] = [];
  for (const { segment: g } of segments.segment(s)) {
    const { kind, w } = kindOf(g);
    const last = out.at(-1);
    if (last?.kind === kind && kind !== "box") {
      last.s += g;
      last.w += w;
    } else out.push({ kind, s: g, w });
  }
  return out;
}

/** s の幅（桁）。 */
export function widthOf(s: string): number {
  if (ASCII.test(s)) return s.length;
  let w = 0;
  for (const { segment: g } of segments.segment(s)) w += kindOf(g).w;
  return w;
}

/** 並び spans の幅（桁）。 */
export function spansWidth(spans: readonly Span[] | null | undefined): number {
  let w = 0;
  for (const s of spans ?? []) w += widthOf(s.s);
  return w;
}

/** s の先頭から w 桁に入る分。入りきらないときは tail を付け、合わせて w 桁に収める。 */
export function cut(s: string, w: number, tail = ""): string {
  if (widthOf(s) <= w) return s;
  const room = w - widthOf(tail);
  if (room < 0) return "";
  let out = "";
  let used = 0;
  for (const { segment: g } of segments.segment(s)) {
    used += kindOf(g).w;
    if (used > room) break;
    out += g;
  }
  return out + tail;
}

/** s の終わりから w 桁に入る分。入りきらないときは head を前に付ける。 */
export function cutStart(s: string, w: number, head: string): string {
  if (widthOf(s) <= w) return s;
  const gs = [...segments.segment(s)].map((x) => x.segment);
  let used = widthOf(head);
  let at = gs.length;
  while (at > 0) {
    used += kindOf(gs[at - 1]!).w;
    if (used > w) break;
    at--;
  }
  return head + gs.slice(at).join("");
}

/** 行の文字の並び spans の、桁 col にある文字。無ければ空。 */
export function charAt(
  spans: readonly Span[] | null | undefined,
  col: number,
): string {
  let at = 0;
  for (const span of spans ?? []) {
    const w = widthOf(span.s);
    if (at + w <= col) {
      at += w;
      continue;
    }
    if (ASCII.test(span.s)) return span.s[col - at] ?? "";
    for (const { segment: g } of segments.segment(span.s)) {
      const gw = kindOf(g).w;
      if (col < at + gw) return g;
      at += gw;
    }
  }
  return "";
}

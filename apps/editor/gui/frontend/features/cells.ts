// 文字の並びを、桁の幅に合わせて描ける区間に分ける。幅は、shj の数え方の表（widths.json。shj のテストが書き出す）で数える。
// タブは shj が空白に直してから渡すので、ここには来ない。

import widths from "../../../internal/core/internal/screen/cells/widths.json" with { type: "json" };
import type { Span } from "../../schema/wire.ts";

/**
 * 区間の種類。
 * - plain：等幅の字にある文字。そのまま並べれば、1 文字が 1 桁の幅になる
 * - wide：送り幅のそろった全角の文字。字の間を足して、1 文字を 2 桁の幅にする
 * - box：等幅の字に無い文字 1 つ（絵文字・アイコン・記号・結合した字）。送り幅が分からないので、w 桁の箱に入れる
 */
export interface Run {
  kind: "plain" | "wide" | "box";
  s: string;
  /** 幅（桁） */
  w: number;
}

const ASCII = /^[\x20-\x7e]*$/;
/** JetBrains Mono（同梱の 4 つの太さと斜体の全部）にあり、1 桁の幅で並ぶ文字。無い文字は代わりの字で出て、幅が分からない。 */
const PLAIN =
  /^[\x20-\x7e\xa0-\xac\xae-\u0131\u0134-\u017f\u0384-\u038a\u038c\u038e-\u03a1\u03a3-\u03cf\u0401-\u040c\u040e-\u044f\u0451-\u045c\u045e\u045f\u0490-\u0493\u1ea0-\u1ef9\u2010\u2013\u2014\u2016\u2018-\u2022\u2024\u2026\u2030\u2032-\u2034\u2039\u203a\u203c-\u203f\u2190-\u2193\u2500-\u259f]$/;
/** 代わりの字で出て、送り幅がそろう全角の文字。JetBrains Mono にある全角の括弧（﹢｛｝）は、幅が違うので入れない。 */
const FULL =
  /^[\u2e80-\u303e\u3041-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe30-\ufe61\ufe63-\ufe6f\uff00-\uff5a\uff5c\uff5e-\uff60\uffe0-\uffe6\u{20000}-\u{3fffd}]$/u;

/** "300-36f" の形（16 進）の範囲の並びを、始めと終わりの並びにする。 */
const ranges = (list: readonly string[]) =>
  list.map((r) => {
    const [from, to = from] = r.split("-").map((x) => parseInt(x, 16));
    return [from!, to!] as const;
  });
const ZERO = ranges(widths.zero);
const WIDE = ranges(widths.wide);

/** 範囲の並び list（小さい順）に、c があるか。 */
function within(
  list: readonly (readonly [number, number])[],
  c: number,
): boolean {
  let lo = 0;
  let hi = list.length - 1;
  while (lo <= hi) {
    const mid = (lo + hi) >> 1;
    const [from, to] = list[mid]!;
    if (c < from) hi = mid - 1;
    else if (c > to) lo = mid + 1;
    else return true;
  }
  return false;
}

const segments = new Intl.Segmenter(undefined, { granularity: "grapheme" });

/** 見た目の 1 文字 g の、種類と幅。幅は先頭の字で決まり、すぐ後ろの U+FE0F（絵文字で見せる印）があれば 2 桁。 */
function kindOf(g: string): { kind: Run["kind"]; w: number } {
  if (PLAIN.test(g)) return { kind: "plain", w: 1 };
  const c = g.codePointAt(0)!;
  const rest = g.slice(c > 0xffff ? 2 : 1);
  if (rest.startsWith("\ufe0f")) return { kind: "box", w: 2 };
  if (within(WIDE, c)) return { kind: FULL.test(g) ? "wide" : "box", w: 2 };
  return within(ZERO, c) ? { kind: "plain", w: 0 } : { kind: "box", w: 1 };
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

/** 区間 runs の全角の並びから、送り幅が違う（odd）文字を、1 つずつの箱に分ける。 */
export function apart(
  runs: readonly Run[],
  odd: (c: string) => boolean,
): Run[] {
  return runs.flatMap((r) => {
    if (r.kind !== "wide") return [r];
    const out: Run[] = [];
    for (const c of r.s) {
      const kind = odd(c) ? "box" : "wide";
      const last = out.at(-1);
      if (kind === "wide" && last?.kind === "wide") {
        last.s += c;
        last.w += 2;
      } else out.push({ kind, s: c, w: 2 });
    }
    return out;
  });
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
  for (const s of spans ?? []) w += s.w ?? widthOf(s.s);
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

/** 行の文字の並び spans の、桁 col から始まる文字。無いか、文字の途中なら空（文字は先頭の桁に描いてある）。 */
export function charAt(
  spans: readonly Span[] | null | undefined,
  col: number,
): string {
  let at = 0;
  for (const span of spans ?? []) {
    const w = span.w ?? widthOf(span.s);
    if (at + w <= col) {
      at += w;
      continue;
    }
    if (span.w !== undefined) return at === col ? span.s : "";
    if (ASCII.test(span.s)) return span.s[col - at] ?? "";
    for (const { segment: g } of segments.segment(span.s)) {
      const gw = kindOf(g).w;
      if (col < at + gw) return at === col ? g : "";
      at += gw;
    }
  }
  return "";
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { advances } = await import("../tests/support/font_widths.ts");

  describe("幅の数え方は、shj の表（widths.json）と同じ", () => {
    it("どの 1 文字も同じ幅になる", () => {
      const want = new Uint8Array(0x110000).fill(1);
      for (const [w, list] of [
        [0, ZERO],
        [2, WIDE],
      ] as const)
        for (const [from, to] of list) want.fill(w, from, to + 1);
      const wrong: string[] = [];
      for (const [from, to] of [
        [0xa0, 0xd7ff],
        [0xe000, 0x3ffff],
        // この間は、字の割り当ての無い面
        [0xe0000, 0xe0fff],
      ] as const)
        for (let c = from; c <= to; c++) {
          const got = widthOf(String.fromCodePoint(c));
          if (got !== want[c]) wrong.push(`${c.toString(16)}: ${got}`);
        }
      expect(wrong).toStrictEqual([]);
    });

    it("記号・絵文字・結合した字の並びも同じ幅になり、区間に分けても変わらない", () => {
      const texts = Object.keys(widths.texts);
      const counted = (w: (s: string) => number) =>
        Object.fromEntries(texts.map((s) => [s, w(s)]));
      expect(counted(widthOf)).toStrictEqual(widths.texts);
      expect(
        counted((s) => runsOf(s).reduce((n, r) => n + r.w, 0)),
      ).toStrictEqual(widths.texts);
    });
  });

  // 違う幅の文字が入ると、その後ろの文字の桁がずれる
  it("箱に入れずに並べる文字は、同梱の字で幅がそろう：PLAIN は 1 桁で並び、FULL は無い（代わりの字の 1em で出る）", () => {
    const chars = (re: RegExp) =>
      Array.from({ length: 0x40000 }, (_, c) => c).filter(
        (c) => (c < 0xd800 || c > 0xdfff) && re.test(String.fromCodePoint(c)),
      );
    const [plain, full] = [chars(PLAIN), chars(FULL)];
    for (const style of ["Regular", "Bold", "Italic", "BoldItalic"]) {
      const has = advances(`JetBrainsMono-${style}`);
      const wrong = [
        ...plain.filter((c) => has.get(c) !== has.get(0x30)),
        ...full.filter((c) => has.has(c)),
      ];
      expect(has.get(0x30)).toBeGreaterThan(0);
      expect(
        wrong.map((c) => `${c.toString(16)} ${String.fromCodePoint(c)}`),
        style,
      ).toStrictEqual([]);
    }
  });

  it("全角の並びは wide、等幅の字に無い記号は 1 文字ずつ箱にする", () => {
    expect(runsOf("ab 日本語…●✅é")).toStrictEqual([
      { kind: "plain", s: "ab ", w: 3 },
      { kind: "wide", s: "日本語", w: 6 },
      { kind: "plain", s: "…", w: 1 },
      { kind: "box", s: "●", w: 1 },
      { kind: "box", s: "✅", w: 2 },
      { kind: "plain", s: "é", w: 1 },
    ]);
    expect(runsOf("")).toStrictEqual([]);
  });

  it("apart は、送り幅の違う全角の文字だけを、箱に分ける", () => {
    expect(apart(runsOf("a漢〇字"), (c) => c === "〇")).toStrictEqual(
      runsOf("a漢").concat([
        { kind: "box", s: "〇", w: 2 },
        { kind: "wide", s: "字", w: 2 },
      ]),
    );
  });

  it("全角の途中では切らず、省いた印も幅に入れる", () => {
    expect(cut("日本語", 5)).toBe("日本");
    expect(cut("日本語", 5, "…")).toBe("日本…");
    expect(cut("abc", 3, "…")).toBe("abc");
  });

  it("桁から始まる文字を引く。2 桁以上の文字は先頭の桁に描いてあり、途中の桁には無い", () => {
    const chars = (spans: Span[]) =>
      Array.from({ length: spansWidth(spans) + 1 }, (_, c) => charAt(spans, c));
    expect(
      chars([{ s: "ab" }, { s: "日🇯🇵⚠\ufe0fx", fg: "syntax.name" }]),
    ).toStrictEqual(["a", "b", "日", "", "🇯🇵", "", "⚠\ufe0f", "", "x", ""]);
    // shj が幅を決めた 1 文字は、その幅に数える
    expect(
      chars([{ s: "a" }, { s: "か\u3099", w: 3 }, { s: "b" }]),
    ).toStrictEqual(["a", "か\u3099", "", "", "b", ""]);
  });
}

// 等幅の字と、等幅の字に無い全角の字の幅を、置く画面の中で測る。
//
// 全角の字は OS の代わりの字で出る。その送り幅は 1em と決まっていない（macOS の、システムの等幅の字に付いてくる日本語の字は 1em より狭い）。
// 1em と決めて字の間を足すと、全角の 1 文字ごとに少しずつずれ、桁で置くカーソル・選択・印・マウスの当たりと合わなくなる。
//
// 桁の幅に、CSS の単位 ch は使わない。画面の大きさ（ページの zoom）を等倍から変えると、ch に倍率を 2 回掛ける WebKit があり（macOS の
// WKWebView）、桁で置いたものが字からずれる。測った px は、どの WebKit でも 1 回だけ掛かる。

import { runsOf } from "../features/cells.ts";
import type { Cell } from "../features/geometry.ts";
import { MONO_FONT_FAMILY, TERM_FONT_SIZE } from "#ui-kit/styles/monoFont.ts";

/** 文章の行の高さ（px）。editor.css の --ed-row にも渡す。 */
export const ROW_PX = 17;

/** n 桁の幅（CSS の長さ）。半角 1 文字の幅は、fitCell が測って --ed-ch に入れる。 */
export const inCols = (n: number): string => `calc(${n} * var(--ed-ch))`;

/** 全角の字の幅の基準にする字。 */
const FULL_SAMPLE = "漢";

function probe(host: HTMLElement, text: string): HTMLSpanElement {
  const el = document.createElement("span");
  el.className = "ed-probe";
  // 端数まで出るように、並べて測る
  el.textContent = text.repeat(100);
  host.append(el);
  return el;
}
const widthOfOne = (el: HTMLElement) => el.getBoundingClientRect().width / 100;

/** 等幅の字の、半角 1 文字の幅（px）を測る。 */
export function measureCell(host: HTMLElement): Cell {
  const el = probe(host, "0");
  const w = widthOfOne(el);
  el.remove();
  return { w: w || TERM_FONT_SIZE * 0.6, h: ROW_PX };
}

/** 全角の 1 文字が半角 2 つ分の幅になるように、足す字の間（px）。測れない（隠れている）ときは undefined。 */
function measureGap(host: HTMLElement, weight: string): number | undefined {
  const half = probe(host, "0");
  const full = probe(host, FULL_SAMPLE);
  full.style.fontWeight = weight;
  let gap = 0;
  // 2 回目で、足した字の間が画面の大きさのせいで丸められた分を合わせる
  for (let i = 0; i < 2; i++) {
    full.style.letterSpacing = `${gap}px`;
    gap += 2 * widthOfOne(half) - widthOfOne(full);
  }
  const shown = widthOfOne(half) > 0;
  half.remove();
  full.remove();
  return shown ? gap : undefined;
}

/**
 * 半角の幅 cell.w と、全角の字の間を、editor.css の読む変数として host に付ける。字の幅が変わるたび（画面の大きさを変えたときなど）に
 * 測り直す。返す関数でやめる。
 */
export function fitCell(host: HTMLElement, cell: Cell): () => void {
  const fit = () => {
    cell.w = measureCell(host).w;
    host.style.setProperty("--ed-ch", `${cell.w}px`);
    for (const [name, weight] of [
      ["--ed-wide-gap", "400"],
      ["--ed-wide-gap-bold", "700"],
    ] as const) {
      const gap = measureGap(host, weight);
      if (gap === undefined) return;
      host.style.setProperty(name, `${gap}px`);
    }
  };
  // 桁で置くものを描く前に、測っておく
  fit();
  // 見張る字
  const watched = document.createElement("div");
  watched.className = "ed-probes";
  host.append(watched);
  const seen = new ResizeObserver(fit);
  for (const text of ["0", FULL_SAMPLE]) seen.observe(probe(watched, text));
  return () => {
    seen.disconnect();
    watched.remove();
  };
}

/**
 * 全角の文字の送り幅が、基準の字よりどれだけ狭いか（px）を答える関数を作る。0 でないのは、macOS のかなや、別の代わりの字で出る
 * 文字（ハングル、まれな漢字など）。行を作りながら聞くので、画面のレイアウトを動かさない canvas で測り、文字ごとに覚える。
 *
 * macOS は、漢字の代わりの字を言語で選び、字によって送り幅が違う。画面の字は文書の言語（html の lang）で選ばれるが、文書に入っていない
 * canvas の字は OS の言語で選ばれる。同じ字で測るために、文書に入れてから font を決める（決めた後は、外しても変わらない）。
 */
function shortfalls(): (c: string) => number {
  const canvas = document.createElement("canvas");
  const ctx = canvas.getContext("2d");
  if (!ctx) return () => 0;
  canvas.style.cssText = "position: absolute; visibility: hidden";
  document.body.append(canvas);
  ctx.font = `${TERM_FONT_SIZE}px ${MONO_FONT_FAMILY}`;
  canvas.remove();
  const usual = ctx.measureText(FULL_SAMPLE).width;
  const known = new Map<string, number>();
  return (c) => {
    let short = known.get(c);
    if (short === undefined) {
      short = usual - ctx.measureText(c).width;
      if (Math.abs(short) <= 0.01) short = 0;
      known.set(c, short);
    }
    return short;
  };
}

let shortfall: ((c: string) => number) | undefined;
const shortOf = (c: string) => (shortfall ??= shortfalls())(c);

/** 全角の文字 c の送り幅が、基準の字と違うか。 */
export const isOddWidth = (c: string): boolean => shortOf(c) !== 0;

/**
 * 1 つの字の間しか付けられない所（打つ所）で、text の幅を、桁にそろえて描いたとき（spans.ts）と同じにする字の間（CSS の長さ）。
 * 送り幅の違う文字が混ざっていれば、違いをならす。
 */
export function evenGap(text: string): string {
  let [all, wide, short] = [0, 0, 0];
  for (const r of runsOf(text)) {
    const chars = [...r.s];
    all += chars.length;
    if (r.kind !== "wide") continue;
    wide += chars.length;
    for (const c of chars) short += shortOf(c);
  }
  if (wide === 0) return "normal";
  return `calc(${wide / all} * var(--ed-wide-gap, 0px) + ${short / all}px)`;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { readdirSync, readFileSync } = await import("node:fs");

  const here = "apps/editor/gui/frontend/views";

  /** 字の幅（px）。画面の大きさを変えると、丸めのために、わずかに変わる。 */
  interface Widths {
    half: number;
    full: number;
  }

  /** 測る所だけの、画面の代わり。resize で字の幅を変え、見張っている側に知らせる。 */
  function screen(widths: Widths) {
    const vars = new Map<string, string>();
    let tell = (): void => {};
    const element = () => ({
      textContent: "",
      style: { fontWeight: "", letterSpacing: "" },
      append() {},
      remove() {},
      getBoundingClientRect() {
        const n = this.textContent.length;
        const one = this.textContent.startsWith("0")
          ? widths.half
          : widths.full;
        return {
          width: n * (one + (parseFloat(this.style.letterSpacing) || 0)),
        };
      },
    });
    Object.assign(globalThis, {
      document: { createElement: element },
      ResizeObserver: class {
        constructor(f: () => void) {
          tell = f;
        }
        observe() {}
        disconnect() {
          tell = () => {};
        }
      },
    });
    const host = {
      append() {},
      style: { setProperty: (k: string, v: string) => vars.set(k, v) },
    };
    return {
      host: host as unknown as HTMLElement,
      px: (name: string) => parseFloat(vars.get(name) ?? "NaN"),
      resize(to: Widths) {
        Object.assign(widths, to);
        tell();
      },
    };
  }
  const near = (a: number, b: number) =>
    expect(Math.abs(a - b) < 1e-9, `${a} と ${b}`).toBeTruthy();

  describe("fitCell", () => {
    it("画面の大きさを変えるたびに、全角の 1 文字を、桁の幅のちょうど 2 つ分にする", () => {
      const s = screen({ half: 6.6, full: 11 });
      const cell: Cell = measureCell(s.host);
      const stop = fitCell(s.host, cell);
      // 0.8・0.9・1.1・1.25 倍で、字の幅が丸められたとき。代わりの字は、1em より狭いことがある
      for (const w of [
        { half: 6.6, full: 11 },
        { half: 6.625, full: 10.15 },
        { half: 6.611, full: 10.2 },
        { half: 6.59, full: 11.02 },
        { half: 6.6, full: 13.4 },
      ]) {
        s.resize(w);
        near(s.px("--ed-ch"), w.half);
        near(cell.w, w.half);
        near(w.full + s.px("--ed-wide-gap"), 2 * w.half);
        near(w.full + s.px("--ed-wide-gap-bold"), 2 * w.half);
      }
      stop();
      s.resize({ half: 9, full: 9 });
      near(cell.w, 6.6);
    });

    it("最初の画面を描く前に、桁の幅が決まっている", () => {
      const s = screen({ half: 6.6, full: 11 });
      fitCell(s.host, { w: 0, h: 14 });
      near(s.px("--ed-ch"), 6.6);
    });
  });

  describe("evenGap", () => {
    /** 全角の字の送り幅（px）。macOS の代わりの字のように、かなは漢字より狭い */
    const advance = (c: string) => (/[ぁ-ん]/.test(c) ? 9.5 : 10.15);
    /** text を gap の間で並べた幅。wideGap は、漢字 1 文字を 2 桁にする間 */
    const laid = (text: string, wideGap: number) => {
      const [, share, px] = /^calc\((.+) \* var\(.+\) \+ (.+)px\)$/.exec(
        evenGap(text),
      )!;
      const natural = [...text].reduce(
        (w, c) => w + (/[ -~]/.test(c) ? 6.6 : advance(c)),
        0,
      );
      return (
        natural + [...text].length * (Number(share) * wideGap + Number(px))
      );
    };

    it("かなと漢字の幅が違っても、桁にそろえて描いたときと同じ幅にする", () => {
      let inDocument = false;
      // 文書の外で font を決めると、OS の言語の字になり、漢字の幅が画面の字と違う（macOS の OS が英語、画面が日本語のとき）
      let elsewhere = true;
      const canvas = {
        style: { cssText: "" },
        remove: () => (inDocument = false),
        getContext: () => ({
          set font(_: string) {
            elsewhere = !inDocument;
          },
          measureText: (c: string) => ({
            width: elsewhere && !/[ぁ-ん]/.test(c) ? 10.94 : advance(c),
          }),
        }),
      };
      Object.assign(globalThis, {
        document: {
          createElement: () => canvas,
          body: { append: () => (inDocument = true) },
        },
      });
      const wideGap = 2 * 6.6 - 10.15;
      near(laid("世界", wideGap), 4 * 6.6);
      near(laid("ありがとう", wideGap), 10 * 6.6);
      near(laid("有り難う", wideGap), 8 * 6.6);
      near(laid("ありg", wideGap), 5 * 6.6);
      expect(evenGap("abc")).toBe("normal");
      expect(evenGap("")).toBe("normal");
    });
  });

  describe("桁の幅", () => {
    // 画面の大きさが等倍でないと、ch に倍率を 2 回掛ける WebKit がある（cellSize.ts）
    it("CSS の単位 ch を使わず、測った幅（--ed-ch）で置く", () => {
      expect(inCols(3)).toBe("calc(3 * var(--ed-ch))");
      const found = readdirSync(here)
        .filter((f) => /\.(css|tsx?)$/.test(f) && !f.endsWith(".test.ts"))
        .flatMap((f) =>
          readFileSync(`${here}/${f}`, "utf8")
            .replace(/\/\*[\s\S]*?\*\/|^\s*\/\/.*$/gm, "")
            .split("\n")
            .filter((l) => /[\d}]ch\b/.test(l))
            .map((l) => `${f}: ${l.trim()}`),
        );
      expect(found).toStrictEqual([]);
    });
  });
}

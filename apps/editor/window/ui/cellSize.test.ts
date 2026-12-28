import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { describe, it } from "node:test";

import type { Cell } from "../features/geometry.ts";
import { evenGap, fitCell, inCols, measureCell } from "./cellSize.ts";

const here = new URL("./", import.meta.url);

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
      const one = this.textContent.startsWith("0") ? widths.half : widths.full;
      return { width: n * (one + (parseFloat(this.style.letterSpacing) || 0)) };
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
  assert.ok(Math.abs(a - b) < 1e-9, `${a} と ${b}`);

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
    return natural + [...text].length * (Number(share) * wideGap + Number(px));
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
    assert.equal(evenGap("abc"), "normal");
    assert.equal(evenGap(""), "normal");
  });
});

describe("桁の幅", () => {
  // 画面の大きさが等倍でないと、ch に倍率を 2 回掛ける WebKit がある（cellSize.ts）
  it("CSS の単位 ch を使わず、測った幅（--ed-ch）で置く", () => {
    assert.equal(inCols(3), "calc(3 * var(--ed-ch))");
    const found = readdirSync(here)
      .filter((f) => /\.(css|tsx?)$/.test(f) && !f.endsWith(".test.ts"))
      .flatMap((f) =>
        readFileSync(new URL(f, here), "utf8")
          .replace(/\/\*[\s\S]*?\*\/|^\s*\/\/.*$/gm, "")
          .split("\n")
          .filter((l) => /[\d}]ch\b/.test(l))
          .map((l) => `${f}: ${l.trim()}`),
      );
    assert.deepEqual(found, []);
  });
});

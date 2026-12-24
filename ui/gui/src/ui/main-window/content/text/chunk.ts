// 文字のペイン（試作）の、行のかたまり 1 つの DOM を作る。スクロールの途中で作るので、Solid の部品にせず、
// 色ごとの見本の <span> を写して（cloneNode）組み立てる。

import type { TextLine } from "../../../../features/text-view/port.ts";

/** 全角の幅の文字の並び。1 文字を半角 2 つ分の幅にするため、分けて包む（text.css の .text-wide）。 */
const WIDE =
  /[\u1100-\u115f\u2e80-\u303e\u3041-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe30-\ufe6f\uff00-\uff60\uffe0-\uffe6\u{1f300}-\u{1faff}\u{20000}-\u{3fffd}]+/gu;

/** 色の名前ごとの <span> の見本を持ち、写して返す。 */
export class SpanMaker {
  private readonly colors: Readonly<Record<string, string>>;
  private readonly samples = new Map<string, HTMLSpanElement>();

  constructor(colors: Readonly<Record<string, string>>) {
    this.colors = colors;
  }

  make(style: string): HTMLSpanElement {
    let s = this.samples.get(style);
    if (!s) {
      s = document.createElement("span");
      const c = this.colors[style];
      if (c) s.style.color = c;
      this.samples.set(style, s);
    }
    return s.cloneNode() as HTMLSpanElement;
  }
}

/** text を、全角の並びだけ .text-wide で包んで span に入れる。 */
function fill(span: HTMLElement, text: string): void {
  let at = 0;
  for (const m of text.matchAll(WIDE)) {
    if (m.index > at) span.append(text.slice(at, m.index));
    const w = document.createElement("span");
    w.className = "text-wide";
    w.textContent = m[0];
    span.append(w);
    at = m.index + m[0].length;
  }
  if (at === 0) span.textContent = text;
  else if (at < text.length) span.append(text.slice(at));
}

/** かたまりの中のインデントの線。続いた行の同じ桁の線は、1 本にまとめる。 */
export function guideRuns(
  lines: readonly TextLine[],
): { col: number; from: number; to: number }[] {
  const out: { col: number; from: number; to: number }[] = [];
  const open = new Map<number, { col: number; from: number; to: number }>();
  lines.forEach((l, i) => {
    for (const col of l.g ?? []) {
      const run = open.get(col);
      if (run && run.to === i) run.to = i + 1;
      else {
        const r = { col, from: i, to: i + 1 };
        open.set(col, r);
        out.push(r);
      }
    }
  });
  return out;
}

/**
 * 行 [first, first + count) のかたまり。lines がまだ届いていなければ、行番号だけを出す。
 * 位置は、かたまりごとに top で決める（行の高さは rowPx で固定）。
 */
export function buildChunk(
  first: number,
  count: number,
  lines: readonly TextLine[] | undefined,
  spans: SpanMaker,
  rowPx: number,
): HTMLDivElement {
  const el = document.createElement("div");
  el.className = "text-chunk";
  el.style.top = `${first * rowPx}px`;
  el.style.height = `${count * rowPx}px`;
  const gutter = document.createElement("div");
  gutter.className = "text-gutter";
  gutter.textContent = Array.from(
    { length: count },
    (_, i) => first + i + 1,
  ).join("\n");
  el.append(gutter);
  if (!lines) return el;
  const code = document.createElement("div");
  code.className = "text-code";
  for (const g of guideRuns(lines)) {
    const line = document.createElement("div");
    line.className = "text-guide";
    line.style.left = `${g.col}ch`;
    line.style.top = `${g.from * rowPx}px`;
    line.style.height = `${(g.to - g.from) * rowPx}px`;
    code.append(line);
  }
  for (const l of lines) {
    const row = document.createElement("div");
    row.className = "text-row";
    for (const [style, text] of l.t) {
      const s = spans.make(style);
      fill(s, text);
      row.append(s);
    }
    if (l.cut) row.append("…");
    code.append(row);
  }
  el.append(code);
  return el;
}

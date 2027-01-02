// 文章の行の DOM を作る。1 行は、重なりの下から、地と印（under）、文字（row）、行番号（gutter）の 3 つに分かれる。
// 選択とカーソルは、その間と上に別に置く（overlay.ts）。

import { spansWidth } from "../features/cells.ts";
import type { Cell } from "../features/geometry.ts";
import type { Row } from "../features/store.ts";
import type { DiffSide, Edit, Line, Mark } from "../../schema/wire.ts";
import { inCols } from "./cell_size.ts";
import { colorOf, type SpanMaker } from "./spans.ts";

/** 行を描くのに要る、文章全体のこと。 */
export interface RowLook {
  spans: SpanMaker;
  cell: Cell;
  edit: Edit | undefined;
  side: DiffSide;
}

const div = (cls: string) => {
  const el = document.createElement("div");
  el.className = cls;
  return el;
};

/** 桁 [from, to) を占める、高さ 1 行の四角。 */
export function stripEl(cls: string, from: number, to: number): HTMLDivElement {
  const el = div(cls);
  el.style.left = inCols(from);
  el.style.width = inCols(to - from);
  return el;
}

function marks(cls: string, ms: readonly Mark[], spans: SpanMaker) {
  return ms.map((m) => {
    const el = stripEl(cls, m.from, m.to);
    el.style.background = colorOf(spans.colors, m.c) ?? "";
    return el;
  });
}

/** 行の文字。行番号の右から始まる。 */
export function rowEl(line: Line, look: RowLook): HTMLDivElement {
  const { spans } = look;
  const el = div("ed-row");
  if (line.note) {
    el.classList.add("ed-note");
    el.append(
      ...spans.all([
        { s: "◆ ", fg: "mark" },
        { s: line.note, fg: "mark" },
      ]),
    );
    return el;
  }
  if (line.rule) {
    el.classList.add("ed-rule");
    return el;
  }
  el.append(...spans.all(line.t));
  if (line.cut) el.append("…");
  if (line.ul?.length) el.append(...marks("ed-ul", line.ul, spans));
  if (line.after) {
    // 色の付いた札にするので、文の先頭の印（●）は出さない
    const after = spans.make({
      ...line.after,
      s: line.after.s.trim().replace(/^● /, ""),
    });
    after.classList.add("ed-after");
    // 見えている幅で切る。文章の幅（横のスクロール）には数えない
    after.style.setProperty("--ed-from", inCols(line.w));
    el.append(after);
  }
  if (line.right?.length) {
    const right = document.createElement("span");
    right.className = "ed-right";
    right.append(...spans.all(line.right));
    el.append(right);
  }
  return el;
}

/** 差分の左右をそろえるために空けた行か。 */
const isFiller = (line: Line, side: DiffSide): boolean =>
  line.no < 0 && line.bg === "side.bg" && (side === "old" || side === "new");

/** 行の地と、検索に合った所・差分の変わった所。無ければ undefined。 */
export function underEl(line: Line, look: RowLook): HTMLDivElement | undefined {
  const bg = line.note ? "mark.bg" : line.bg;
  if (!bg && !line.m?.length) return undefined;
  const el = div("ed-under-row");
  if (isFiller(line, look.side)) el.classList.add("ed-filler");
  else el.style.background = colorOf(look.spans.colors, bg) ?? "";
  el.append(...marks("ed-mark", line.m ?? [], look.spans));
  return el;
}

/** 行番号の場所に出す文字。番号の無い行では空。 */
export function numberOf(row: Row, at: number, edit: Edit): string {
  if (row.no < 0 || row.line.note) return "";
  if (!edit.relative || row.line.fixed || (edit.lit && at === edit.row))
    return `${row.no + 1}`;
  return `${Math.abs(row.no - edit.no)}`;
}

/** 行番号の場所まで行の地で塗るか。差分の変わった行は、印の 1 桁だけを塗り、番号は地のまま残す（TUI と同じ）。 */
function tintsNumber(line: Line, side: DiffSide): boolean {
  if (line.note || line.no < 0 || line.bg === "point.bg") return true;
  return side === "unified" && line.bg === "diff.del.bg";
}

/** 行 [first, first + rows.length) の行番号と印。 */
export function gutterEl(
  first: number,
  rows: readonly (Row | undefined)[],
  look: RowLook,
): HTMLDivElement {
  const el = div("ed-gutter-chunk");
  const { edit, spans, cell } = look;
  if (!edit) return el;
  const numbers = div("ed-numbers");
  numbers.textContent = rows
    .map((r, i) => (r ? numberOf(r, first + i, edit) : ""))
    .join("\n");
  rows.forEach((r, i) => {
    if (!r) return;
    const top = `${i * cell.h}px`;
    const bg = r.line.note ? "mark.bg" : r.line.bg;
    if (bg && !isFiller(r.line, look.side)) {
      const tint = div("ed-tint");
      tint.style.top = top;
      tint.style.background = colorOf(spans.colors, bg) ?? "";
      if (!tintsNumber(r.line, look.side)) tint.style.width = inCols(1);
      el.append(tint);
    }
    if (r.line.sign) {
      const sign = div("ed-sign");
      sign.style.top = top;
      sign.append(spans.make(r.line.sign));
      el.append(sign);
    }
  });
  el.append(numbers);
  return el;
}

const rgb = (hex: string): [number, number, number] => {
  const v = Number.parseInt(hex.slice(1), 16) || 0;
  return [(v >> 16) & 255, (v >> 8) & 255, v & 255];
};

/**
 * エディタの地の上で guide の色の線を、地が bg の行に引くときの色。色の付いた行に線が沈まないよう、エディタの地から文字の色までの
 * どのあたりにあるかを、bg の上で保つ。
 */
function guideOn(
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

/** 続いた行の、同じ桁・同じ色のインデントの線を、1 本にまとめる。 */
function guideRuns(
  rows: readonly (Row | undefined)[],
  colorAt: (line: Line, bright: boolean) => string,
): { col: number; color: string; from: number; to: number }[] {
  type Run = ReturnType<typeof guideRuns>[number];
  const out: Run[] = [];
  const open = new Map<number, Run>();
  rows.forEach((r, i) => {
    for (const col of r?.line.g ?? []) {
      const color = colorAt(r!.line, !!r!.line.gb?.includes(col));
      const run = open.get(col);
      if (run && run.to === i && run.color === color) run.to = i + 1;
      else {
        const next = { col, color, from: i, to: i + 1 };
        open.set(col, next);
        out.push(next);
      }
    }
  });
  return out;
}

/** かたまりの中の、インデントの線。 */
export function guideEls(
  rows: readonly (Row | undefined)[],
  look: RowLook,
): HTMLDivElement[] {
  const c = look.spans.colors;
  const editor = {
    bg: c["editor.bg"] ?? "#000000",
    fg: c["editor.fg"] ?? "#ffffff",
  };
  const color = (line: Line, bright: boolean) =>
    guideOn(
      c[bright ? "indent.guide.cur" : "indent.guide"] ?? editor.fg,
      colorOf(c, line.bg) ?? "",
      editor,
    );
  return guideRuns(rows, color).map((g) => {
    const el = div("ed-guide");
    el.style.left = `calc(${inCols(g.col + 0.5)} - 0.5px)`;
    el.style.top = `${g.from * look.cell.h}px`;
    el.style.height = `${(g.to - g.from) * look.cell.h}px`;
    el.style.background = g.color;
    return el;
  });
}

/** 行 line の文字の幅（桁）。shj が数えていれば、それを使う。 */
export const lineWidth = (line: Line): number => line.w || spansWidth(line.t);

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  const row = (more: Partial<Line>): Row => {
    const line = { no: 0, w: 0, ...more };
    return { no: line.no, line };
  };

  it("続いた行の同じ桁・同じ色の線は、1 本にまとめる", () => {
    const rows = [
      row({ g: [0] }),
      row({ g: [0, 4], gb: [4] }),
      row({ g: [0, 4] }),
      undefined,
      row({ g: [0] }),
    ];
    expect(guideRuns(rows, (_, bright) => (bright ? "b" : "n"))).toStrictEqual([
      { col: 0, color: "n", from: 0, to: 3 },
      { col: 4, color: "b", from: 1, to: 2 },
      { col: 4, color: "n", from: 2, to: 3 },
      { col: 0, color: "n", from: 4, to: 5 },
    ]);
  });

  it("色の付いた行のインデントの線は、地からの離れ方を保つ", () => {
    const editor = { bg: "#000000", fg: "#ffffff" };
    expect(guideOn("#333333", "#000000", editor)).toBe("#333333");
    expect(guideOn("#333333", "#005500", editor)).toBe("#337733");
  });

  it("行番号：相対のときは、カーソルの行だけ番号そのもの。番号の無い行と印の一言の行には出さない", () => {
    const edit: Edit = {
      row: 5,
      no: 5,
      lit: true,
      focused: true,
      numbers: 1200,
      color: "mode.normal",
      cursors: [],
    };
    const relative = { ...edit, relative: true };
    expect(numberOf(row({ no: 7 }), 7, edit)).toBe("8");
    expect(numberOf(row({ no: 2 }), 2, relative)).toBe("3");
    expect(numberOf(row({ no: 5 }), 5, relative)).toBe("6");
    expect(numberOf(row({ no: -1 }), 6, relative)).toBe("");
    expect(numberOf(row({ no: 5, note: "後で" }), 6, relative)).toBe("");
  });
}

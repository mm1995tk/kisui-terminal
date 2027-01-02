// 手元に持つ行。届いた部分（新しい行と、もう持っている行の使い回し）から、次に持つ行を作る。

import type { Line, LinePart } from "../../schema/wire.ts";

/** 持っている行の範囲。rows の先頭が、全体の行 from。 */
export interface Held<T> {
  readonly from: number;
  readonly rows: readonly T[];
}

/** 届いた部分 1 つ。fresh があれば新しい行、無ければ、前に行 row だった所から n 行。 */
export interface Part<T> {
  fresh?: readonly T[] | null;
  row?: number;
  n?: number;
}

/**
 * was を元に、from から parts を並べた行を作る。使い回す行は moved を通す（part は、その行を含む部分）。
 * 使い回すはずの行を持っていなければ undefined（送る側とずれている）。
 */
export function applyParts<T, P extends Part<T>>(
  was: Held<T>,
  from: number,
  parts: readonly P[],
  moved: (row: T, part: P) => T = (row) => row,
): Held<T> | undefined {
  const rows: T[] = [];
  for (const p of parts) {
    if (!p.n) {
      for (const row of p.fresh ?? []) rows.push(row);
      continue;
    }
    const start = (p.row ?? 0) - was.from;
    if (start < 0 || start + p.n > was.rows.length) return undefined;
    for (let i = start; i < start + p.n; i++) rows.push(moved(was.rows[i]!, p));
  }
  return { from, rows };
}

/** 行 row。持っていなければ undefined。 */
export function rowAt<T>(held: Held<T>, row: number): T | undefined {
  return held.rows[row - held.from];
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { EditorStore } = await import("./store.ts");

  /** 決まった並びの乱数。 */
  function random(seed: number) {
    let x = seed;
    return (n: number) => {
      x = (x * 1103515245 + 12345) & 0x7fffffff;
      return x % n;
    };
  }

  it("持っていない行を使い回す部分が来たら、undefined", () => {
    const was = { from: 10, rows: ["a", "b"] };
    expect(
      applyParts(was, 0, [{ fresh: ["x"] }, { row: 10, n: 2 }]),
    ).toStrictEqual({
      from: 0,
      rows: ["x", "a", "b"],
    });
    expect(applyParts(was, 0, [{ row: 9, n: 1 }])).toBeUndefined();
    expect(applyParts(was, 0, [{ row: 11, n: 2 }])).toBeUndefined();
  });

  it("行を足す・消す・替える・範囲を動かすのを続けても、文章のとおりの行を持つ", () => {
    const rand = random(7);
    const store = new EditorStore();
    store.apply([{ t: "hello", v: 1 }]);
    let next = 0;
    const line = (): Line => ({ no: 0, w: 4, t: [{ s: `l${next++}` }] });
    let doc = Array.from({ length: 300 }, line);
    let held = { from: 0, rows: [] as Line[] };

    for (let step = 0; step < 400; step++) {
      const before = held.rows;
      const from0 = held.from;
      // 文章を変える
      const at = rand(doc.length + 1);
      const drop = rand(4);
      const add = Array.from({ length: rand(4) }, line);
      doc = [...doc.slice(0, at), ...add, ...doc.slice(at + drop)];
      // 持たせる範囲を変える
      const from = rand(Math.max(1, doc.length - 50));
      const to = Math.min(doc.length, from + 40 + rand(100));
      const rows = doc.slice(from, to);
      // 前に持たせた行は使い回し、番号のずれだけを送る
      const parts: LinePart[] = [];
      rows.forEach((l, i) => {
        const old = before.indexOf(l);
        const no = from + i;
        const last = parts.at(-1);
        if (old < 0) {
          const fresh = { ...l, no };
          if (last?.lines) last.lines = [...last.lines, fresh];
          else parts.push({ lines: [fresh] });
          return;
        }
        const row = from0 + old;
        const shift = no - row;
        if (
          last?.n &&
          last.row! + last.n === row &&
          (last.shift ?? 0) === shift
        )
          last.n++;
        else parts.push({ row, n: 1, ...(shift ? { shift } : {}) });
      });
      const ch = store.apply([
        {
          t: "lines",
          key: "k",
          id: "f",
          total: doc.length,
          wide: 4,
          from,
          parts,
        },
      ]);
      expect(ch.lost).toBe(false);
      held = { from, rows };
      const got = store.text("k")!;
      expect(got.from).toBe(from);
      expect(
        got.rows.map((r) => [r.no, r.line.t![0]!.s]),
        `${step} 回目`,
      ).toStrictEqual(rows.map((l, i) => [from + i, l.t![0]!.s]));
    }
  });
}

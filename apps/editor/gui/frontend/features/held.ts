// 手元に持つ行。届いた部分（新しい行と、もう持っている行の使い回し）から、次に持つ行を作る。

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

  it("新しい行と、持っている行の使い回しを並べる。持っていない行を使い回す部分が来たら、undefined", () => {
    const was = { from: 10, rows: ["a", "b"] };
    const apply = (...parts: Part<string>[]) => applyParts(was, 0, parts)?.rows;
    expect(apply({ fresh: ["x"] }, { row: 10, n: 2 })).toStrictEqual([
      "x",
      "a",
      "b",
    ]);
    expect(apply({ row: 9, n: 1 })).toBeUndefined();
    expect(apply({ row: 11, n: 2 })).toBeUndefined();
  });
}

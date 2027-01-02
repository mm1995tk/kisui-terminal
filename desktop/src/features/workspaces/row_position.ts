// サイドバーの行の並びの中での位置：今いる行・次と前の行・近くの行。画面の仕組み（Solid）には依存しない。

import type { Row } from "./rows.ts";

/**
 * サイドバーに出す行（フォーカスしているワークスペース）と、その並びの中での位置。
 * フォーカスしている行が無ければ null（ワークスペースが 1 つも無いときなど）。
 */
export interface FocusedRow {
  row: Row;
  /** 並びの何番目か（1 から） */
  index: number;
  /** 全部でいくつか */
  total: number;
}

/** 一覧から、フォーカスしている行を取り出す。 */
export function focusedRow(rows: readonly Row[]): FocusedRow | null {
  const i = rows.findIndex((r) => r.band.focused);
  if (i < 0) return null;
  return { row: rows[i], index: i + 1, total: rows.length };
}

/** キーで移る向き。サイドバーで下・次は "next"、上・前は "prev"。 */
export type Step = "next" | "prev";

/**
 * サイドバーの次・前のワークスペース（1 列の並びで）の id。from（今のワークスペース。キーで続けて移っている途中なら向かっている先）から数える。
 * 端では反対の端へ回る。from が無い（または並びに無い）ときは、次なら先頭、前なら末尾。ワークスペースが 1 つも無ければ null。
 */
export function stepRow(
  rows: readonly { gws: string }[],
  from: string | null,
  step: Step,
): string | null {
  const n = rows.length;
  if (n === 0) return null;
  const i = from === null ? -1 : rows.findIndex((r) => r.gws === from);
  if (i < 0) return (step === "next" ? rows[0] : rows[n - 1]).gws;
  return rows[(i + (step === "next" ? 1 : n - 1)) % n].gws;
}

/**
 * 並び list の中のワークスペース gid に一番近い、サイドバーの行（rows。gid そのものは行に無くてよい）。
 * 並びで後ろの行、無ければ前の行。行が 1 つも無ければ undefined。行に出なくなった今いるワークスペースから移る先。
 */
export function rowNear<R extends { gws: string }>(
  list: readonly { id: string }[],
  rows: readonly R[],
  gid: string,
): R | undefined {
  const at = (id: string) => list.findIndex((g) => g.id === id);
  const i = at(gid);
  const others = rows.filter((r) => r.gws !== gid);
  return (
    others.find((r) => at(r.gws) > i) ??
    [...others].reverse().find((r) => at(r.gws) < i) ??
    others[0]
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const rows = (...ids: string[]) => ids.map((gws) => ({ gws }));

  it("focusedRow：フォーカスしている行と、並びの何番目か（1 から）・全部でいくつか。無ければ null", () => {
    const list = (...focused: boolean[]) =>
      focused.map((f) => ({ band: { focused: f } }) as Row);
    const three = list(false, false, true);
    expect(focusedRow(three)).toStrictEqual({
      row: three[2],
      index: 3,
      total: 3,
    });
    expect(focusedRow(list(false))).toBeNull();
    expect(focusedRow([])).toBeNull();
  });

  describe("stepRow（次・前の行）", () => {
    it.each<[string, string | null, string | null, string | null]>([
      // 並び・今の行・次・前
      ["a c b", "c", "b", "a"],
      // 端では、反対の端へ回る
      ["a c b", "b", "a", "c"],
      ["a c b", "a", "c", "b"],
      ["x", "x", "x", "x"],
      // 今の行が無い・並びに無いなら、次は先頭、前は末尾
      ["a c b", null, "a", "b"],
      ["a c b", "gone", "a", "b"],
    ])("%s の %s から", (ids, from, next, prev) => {
      const list = rows(...ids.split(" "));
      expect(stepRow(list, from, "next")).toBe(next);
      expect(stepRow(list, from, "prev")).toBe(prev);
    });

    it("行が 1 つも無ければ null", () => {
      expect(stepRow([], null, "next")).toBeNull();
    });
  });

  describe("rowNear（行に出なくなった・閉じたワークスペースから移る先）", () => {
    it.each<[string[], string, string | undefined]>([
      [["g1", "g3", "g4"], "g2", "g3"], // g2 は行に出ていない
      [["g1", "g3", "g4"], "g4", "g3"],
      [["g1", "g2"], "g4", "g2"],
      [["g2"], "g2", undefined],
      [[], "g2", undefined],
    ])(
      "行が %j のとき、%s からは、並びで後ろの行、無ければ前の行：%s",
      (shown, from, want) => {
        const list = ["g1", "g2", "g3", "g4"].map((id) => ({ id }));
        expect(rowNear(list, rows(...shown), from)?.gws).toBe(want);
      },
    );
  });
}

// Workspace context と Global context の一覧（リーダーの r・g）の、選べる行。
// 上の区画（ワークスペース）から順に、1 つの番号で数える。行を出す画面も、選んだ行を引くキーの処理も、同じ番号を使う。
// DOM には触らない。

import type { ContextItem, ContextScope } from "./items.ts";

/** 一覧の、項目の行（どの区画の、どの項目か）。同じ URL を両方の区画に登録できるので、項目だけでは行が決まらない */
export interface ContextRow {
  scope: ContextScope;
  item: ContextItem;
}

/** 選べる行。空の区画は、項目の無い行を 1 つ持つ（そこを選んで a m で足せるように） */
export type ContextLine =
  | ContextRow
  | { scope: ContextScope; item?: undefined };

/** 一覧の全部の行と、区画ごとの最初の行の番号。 */
export interface ContextLines {
  all: ContextLine[];
  from: Record<ContextScope, number>;
}

/** 2 つの区画の項目から、選べる行を作る。 */
export function contextLines(
  workspace: readonly ContextItem[],
  global: readonly ContextItem[],
): ContextLines {
  const of = (
    scope: ContextScope,
    items: readonly ContextItem[],
  ): ContextLine[] =>
    items.length > 0 ? items.map((item) => ({ scope, item })) : [{ scope }];
  const upper = of("workspace", workspace);
  return {
    all: [...upper, ...of("global", global)],
    from: { workspace: 0, global: upper.length },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const url = (n: number): ContextItem => ({
    kind: "url",
    url: `https://example.com/${n}`,
    title: "",
  });

  describe("contextLines（Workspace context と Global context の選べる行）", () => {
    it("どちらかが空でも、区画の最初の番号の行は、その区画の最初の行", () => {
      for (const workspace of [[], [url(1)], [url(1), url(2)]]) {
        for (const global of [[], [url(3)], [url(3), url(4)]]) {
          const { all, from } = contextLines(workspace, global);
          expect(all[from.workspace]).toStrictEqual({
            scope: "workspace",
            ...(workspace[0] && { item: workspace[0] }),
          });
          expect(all[from.global]).toStrictEqual({
            scope: "global",
            ...(global[0] && { item: global[0] }),
          });
          expect(from.global).toBe(Math.max(1, workspace.length));
          expect(all.length).toBe(from.global + Math.max(1, global.length));
        }
      }
    });
  });
}

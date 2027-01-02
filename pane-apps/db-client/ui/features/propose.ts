// `kisui db propose`（#382）の、画面に依存しない決まり：書く先のタブの選び方・聞かずに書いてよいか。
// DOM には触らない。頼みを受けて書く流れは propose-controller.ts。
import type { DbRef, TabRef } from "#desktop/features/workspaces/model.ts";

/**
 * tabs（ワークスペース 1 つのタブ）の中の、マシン target・接続・変種が同じ DB のタブ。2 つ以上あれば、今出しているタブ
 * （shown がその id）、それも無ければ並びの最初のもの。無ければ undefined。
 */
export function proposeTab(
  tabs: readonly TabRef[],
  shown: string | undefined,
  target: string,
  connection: string,
  variant?: string,
): DbRef | undefined {
  const same = tabs.filter(
    (r): r is DbRef =>
      r.kind === "db" &&
      r.target === target &&
      r.connection === connection &&
      (r.variant ?? "") === (variant ?? ""),
  );
  return same.find((r) => r.id === shown) ?? same[0];
}

/** 入力欄の SQL を、聞かずに sql に替えてよいか：空（空白だけ）か、もう同じ SQL のとき。 */
export function replaceable(current: string, sql: string): boolean {
  return current.trim() === "" || current === sql;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("proposeTab（書く先のタブ）", () => {
    const db = (
      id: string,
      target: string,
      connection: string,
      variant?: string,
    ): DbRef => ({
      kind: "db",
      id,
      target,
      connection,
      ...(variant ? { variant } : {}),
    });
    const tabs: TabRef[] = [
      { kind: "browser", id: "b1" },
      db("d1", "a", "shop", "dev"),
      db("d2", "a", "shop", "prod"),
      db("d3", "a", "shop", "prod"),
      db("d4", "b", "shop", "prod"),
      db("d5", "a", "local"),
    ];

    it.each<[string, string | undefined, string[], string | undefined]>([
      ["変種が同じ", undefined, ["a", "shop", "dev"], "d1"],
      ["マシンが同じ", undefined, ["b", "shop", "prod"], "d4"],
      ["変種の無い接続は、変種の無いタブ", undefined, ["a", "local"], "d5"],
      ["2 つ以上あれば、今出しているタブ", "d3", ["a", "shop", "prod"], "d3"],
      ["出していなければ、並びの最初", "d1", ["a", "shop", "prod"], "d2"],
      ["マシンが違う", undefined, ["c", "shop", "prod"], undefined],
      ["変種が違う", undefined, ["a", "shop", "stg"], undefined],
      ["変種の無い接続を頼んだ", undefined, ["a", "shop"], undefined],
      ["変種のある接続を頼んだ", undefined, ["a", "local", "dev"], undefined],
    ])("%s", (_, shown, [target, connection, variant], want) => {
      expect(proposeTab(tabs, shown, target!, connection!, variant)?.id).toBe(
        want,
      );
    });
  });

  describe("replaceable（入力欄の SQL を聞かずに替えてよいか）", () => {
    it("空・空白だけ・もう同じ SQL なら聞かない。違う SQL があれば聞く", () => {
      expect(replaceable("", "SELECT 1")).toBe(true);
      expect(replaceable(" \n\t", "SELECT 1")).toBe(true);
      expect(replaceable("SELECT 1", "SELECT 1")).toBe(true);
      expect(replaceable("SELECT 2", "SELECT 1")).toBe(false);
    });
  });
}

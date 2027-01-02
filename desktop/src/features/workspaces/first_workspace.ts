// 今いるワークスペースが無いとき（起動した直後・今のワークスペースを閉じて移り先も無いとき）に、どこに入るか。
// 前の起動で出していたタブに入るのは last_tab.ts。画面の仕組み（Solid）には依存しない。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { Health } from "./machine_bands.ts";
import { gwsOfTerm, type Gws, type GwsState } from "./model.ts";
import { isTermless, type Row } from "./rows.ts";

/**
 * 今いるワークスペースが無いとき（起動した直後・今のワークスペースを閉じて移り先も無いとき）に入る GUI のワークスペースと、そこで出すターミナルのタブ。
 * マシンの kisui serve のフォーカス（serveFocus の順）のターミナルのタブを持つワークスペースのうち、最初のもの。無ければ undefined。
 * 今いるワークスペースがあるときは、kisui serve のフォーカスが変わっても移らない（GUI のワークスペースを決めるのは GUI。#307）。
 */
export function gwsOfServeFocus(
  state: GwsState,
  serveFocus: Record<string, WorkspaceId | null | undefined>,
): { gws: Gws; term: { target: string; ws: WorkspaceId } } | undefined {
  for (const [target, ws] of Object.entries(serveFocus)) {
    if (ws == null) continue;
    const g = gwsOfTerm(state, target, ws);
    if (g) return { gws: g, term: { target, ws } };
  }
  return undefined;
}

/**
 * どのマシンの kisui serve もフォーカスを持っていないとき（kisui serve が workspaces.json から戻して起動した）に、入る GUI のワークスペースと、そこで出すターミナルのタブ。
 * つながる途中のマシンと、つながったがフォーカスを尋ね終えていないマシンがあるうちは "wait"（そのマシンが覚えているフォーカスに入れるように、待つ）。
 * 失敗・切断したマシンは待たない。待たなくてよくなったら、並びで最初の、つながっている行。無ければ undefined。
 * 行が選んだターミナルのタブ（つながっているマシンのもの）を添える。ターミナルのタブが無い行は term を付けない。
 */
export function gwsWithoutServeFocus(
  rows: Row[],
  machines: { health: Health; focusKnown: boolean }[],
  /** マシン以外に待つものが済んだか（マシンへのつなぎを始め終えた・内蔵ブラウザのタブを読み終えた）。false なら "wait" */
  ready: boolean,
):
  | { gws: string; term?: { target: string; ws: WorkspaceId } }
  | "wait"
  | undefined {
  if (
    !ready ||
    machines.some(
      (m) => m.health === "pending" || (m.health === "up" && !m.focusKnown),
    )
  )
    return "wait";
  const r = rows.find((x) => x.health === "up");
  if (!r) return undefined;
  return isTermless(r)
    ? { gws: r.gws }
    : { gws: r.gws, term: { target: r.target, ws: r.band.id } };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { workspaces } = await import("../../../tests/support/workspaces.ts");

  describe("kisui serve がフォーカスを持っているとき", () => {
    it("そのターミナルのタブがあるワークスペースに入る。いくつもあれば、マシンの順で最初のもの。どこにも入っていないタブは見ない", () => {
      const s = workspaces({ g1: ["a:x"], g2: ["b:y"], g3: [] });
      const at = (f: Record<string, string | null>) => {
        const r = gwsOfServeFocus(s, f);
        return r && [r.gws.id, r.term.target, r.term.ws];
      };
      expect(at({ a: null, b: "y" })).toStrictEqual(["g2", "b", "y"]);
      expect(at({ a: "x", b: "y" })).toStrictEqual(["g1", "a", "x"]);
      expect(at({ a: "gone", b: null })).toBeUndefined();
      expect(at({})).toBeUndefined();
    });
  });

  describe("どの kisui serve もフォーカスを持っていないとき", () => {
    const row = (gws: string, target: string, health: Health) =>
      ({ gws, target, health, band: { id: `${gws}-term` } }) as Row;
    const known = { health: "up", focusKnown: true } as const;
    const down = { health: "down", focusKnown: false } as const;

    it("つながっている最初の行と、そこで出すターミナルのタブに入る。ターミナルの無い行なら、行だけ。つながっている行が無ければ、入らない", () => {
      const rows = [row("g1", "a", "down"), row("g2", "b", "up")];
      expect(gwsWithoutServeFocus(rows, [down, known], true)).toStrictEqual({
        gws: "g2",
        term: { target: "b", ws: "g2-term" },
      });
      expect(
        gwsWithoutServeFocus([row("g3", "", "up")], [known], true),
      ).toStrictEqual({ gws: "g3" });
      expect(
        gwsWithoutServeFocus(rows.slice(0, 1), [down], true),
      ).toBeUndefined();
    });

    it("つながる途中のマシン・フォーカスを尋ね終えていないマシン・ほかに待つもの（ready）があるうちは待つ", () => {
      const rows = [row("g1", "a", "up")];
      for (const m of [
        { health: "pending", focusKnown: false },
        { health: "up", focusKnown: false },
      ] as const)
        expect(gwsWithoutServeFocus(rows, [known, m], true)).toBe("wait");
      expect(gwsWithoutServeFocus(rows, [known], false)).toBe("wait");
    });
  });
}

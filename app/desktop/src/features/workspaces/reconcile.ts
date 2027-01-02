// マシンの一覧と内蔵ブラウザのタブに、ワークスペースの記録を合わせる（起動した・つながった・マシンの側でタブが増えた・閉じられた）。
// 人の操作で中身を足す・外す・移すのは membership.ts。DOM も Tauri も Solid も使わない。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import { addPage, sameList, settle } from "./membership.ts";
import {
  addBrowserWorkspace,
  addWorkspace,
  gwsOfTerm,
  type Gws,
  type GwsState,
} from "./model.ts";
import { refKey, termKey, type TabRef } from "./refs.ts";

/** reconcile に渡す、マシンのワークスペースの一覧（つながって一覧が分かっているマシンだけ）。 */
export type Lists = Record<
  string,
  readonly { id: WorkspaceId; title: string }[] | undefined
>;

export interface ReconcileInput {
  lists: Lists;
  /**
   * 内蔵ブラウザのタブ全部。まだ読んでいない・内蔵ブラウザを使わないときは undefined
   * （そのときは、ブラウザのタブの記録を捨てず、足しもしない）。
   */
  browser?: readonly { id: string; target: string; workspace: WorkspaceId }[];
  /**
   * GUI のワークスペースの記録より前の、並び順だけの記録（features/workspaces/order.ts）。新しく作るワークスペースを、この順に並べる。
   * GUI のワークスペースの記録を持たない GUI が初めて一覧を見たときの、並びの移し方
   */
  legacyOrder?: readonly { target: string; id: WorkspaceId }[];
  /**
   * 一覧に無くても外さないターミナルのタブ（termKey）。作ったばかりで、マシンの一覧の知らせがまだ届いていないもの
   */
  keep?: ReadonlySet<string>;
}

export interface Reconciled {
  state: GwsState;
  /** 内蔵ブラウザで閉じるタブ（持ち主のワークスペースが無くなったもの） */
  close: string[];
}

/**
 * マシンの一覧と内蔵ブラウザのタブに、ワークスペースの記録を合わせる。
 * - つながって一覧が分かっているマシンで、一覧に無いタブ（閉じられたもの）は外す。つながっていないマシンのタブは残す。
 * - どこにも入っていないターミナルのタブは、1 つにつき新しいワークスペースを作る。
 * - どこにも入っていないブラウザのタブは、開いたときのターミナルのタブがあるワークスペースに入れる。その元も無ければ（元のマシンの一覧が分かっていて）閉じる。
 *   ターミナルのタブから開いたのではないタブ（workspace が空。ブラウザのタブだけのワークスペースのもの。#257）は、新しいワークスペースを作って入れる。
 * - タブが 1 つも無くなったワークスペースも残す（#307）。最後に使っていたターミナルのタブが閉じられたら、その隣のターミナルのタブにする（settle）。
 * 変わらなければ同じ state を返す。
 */
export function reconcile(s: GwsState, input: ReconcileInput): Reconciled {
  const pruned = pruneTabs(s, input);
  let state = adoptOrphanTerms(pruned.state, pruned.seen, input);
  const adopted = adoptOrphanBrowsers(state, input);
  return { state: settle(s, adopted.state), close: adopted.close };
}

/**
 * 一覧に無いタブ（閉じられたもの）と、ブラウザのタブが無くなった記録を外し、ターミナルのタブの名前を最新にする。
 * 重なったタブは先のものだけ残す。seen は、残ったタブのキー。
 */
function pruneTabs(
  s: GwsState,
  input: ReconcileInput,
): { state: GwsState; seen: Set<string> } {
  const { lists, browser } = input;
  const browserIds = browser ? new Set(browser.map((b) => b.id)) : undefined;
  const seen = new Set<string>();
  const list = s.list.map((g): Gws => {
    const tabs: TabRef[] = [];
    for (const r of g.tabs) {
      const k = refKey(r);
      if (seen.has(k)) continue;
      if (r.kind === "term") {
        const l = lists[r.target];
        if (l) {
          const w = l.find((x) => x.id === r.ws);
          if (!w) {
            if (!input.keep?.has(k)) continue;
            seen.add(k);
            tabs.push(r);
            continue;
          }
          seen.add(k);
          tabs.push(w.title === r.title ? r : { ...r, title: w.title });
          continue;
        }
      } else if (r.kind === "browser" && browserIds && !browserIds.has(r.id))
        continue;
      seen.add(k);
      tabs.push(r);
    }
    return sameTabs(tabs, g.tabs) ? g : { ...g, tabs };
  });
  return { state: sameList(list, s.list) ? s : { list }, seen };
}

/** どこにも入っていない（seen に無い）ターミナルのタブで、新しいワークスペースを作る。前の並び順の記録があれば、その順に並べる。 */
function adoptOrphanTerms(
  s: GwsState,
  seen: ReadonlySet<string>,
  input: ReconcileInput,
): GwsState {
  const orphans: { target: string; ws: WorkspaceId; title: string }[] = [];
  for (const [target, l] of Object.entries(input.lists)) {
    if (!l) continue;
    for (const w of l)
      if (!seen.has(termKey(target, w.id)))
        orphans.push({ target, ws: w.id, title: w.title });
  }
  const legacy = input.legacyOrder ?? [];
  const at = (o: { target: string; ws: WorkspaceId }) => {
    const i = legacy.findIndex((l) => l.target === o.target && l.id === o.ws);
    return i < 0 ? Infinity : i;
  };
  orphans.sort((a, b) => {
    const x = at(a);
    const y = at(b);
    return x === y ? 0 : x < y ? -1 : 1; // 安定な並べ替え。記録に無いものは一覧の順のまま
  });
  let state = s;
  for (const o of orphans) state = addWorkspace(state, o.target, o.ws, o.title);
  return state;
}

/**
 * どこにも入っていないブラウザのタブを、開いたときのターミナルのタブがあるワークスペースに入れる。
 * その元も無ければ（元のマシンの一覧が分かっていれば）close に返す。元のマシンの一覧がまだ分からなければ、分かるまで待つ。
 */
function adoptOrphanBrowsers(s: GwsState, input: ReconcileInput): Reconciled {
  const close: string[] = [];
  if (!input.browser) return { state: s, close };
  const claimed = new Set(
    s.list.flatMap((g) =>
      g.tabs.flatMap((r) => (r.kind === "browser" ? [r.id] : [])),
    ),
  );
  let state = s;
  for (const b of input.browser) {
    if (claimed.has(b.id)) continue;
    if (b.workspace === "") {
      state = addBrowserWorkspace(state, b.id);
      continue;
    }
    const g = gwsOfTerm(state, b.target, b.workspace);
    if (g) state = addPage(state, g.id, { kind: "browser", id: b.id });
    else if (input.lists[b.target]) close.push(b.id);
  }
  return { state, close };
}

function sameTabs(a: readonly TabRef[], b: readonly TabRef[]): boolean {
  return a.length === b.length && a.every((r, i) => r === b[i]);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { paneKey } = await import("./mixed.ts");
  const { EMPTY_GWS } = await import("./model.ts");
  const { gwsOf, key, order, right, tab, workspaces } =
    await import("../../../tests/support/workspaces.ts");

  const list = (...ids: string[]) => ids.map((id) => ({ id, title: id }));
  /** g1 は a の w1 と b の w2、g2 は a の w3。LISTS は、その全部がある一覧 */
  const two = (more: string[] = []) =>
    workspaces({ g1: ["a:w1", "b:w2"], g2: ["a:w3", ...more] });
  const LISTS = { a: list("w1", "w3"), b: list("w2") };
  const page = (id: string, target: string, workspace: string) => ({
    id,
    target,
    workspace,
  });

  describe("マシンの一覧に合わせる", () => {
    it("合っていれば、同じ記録。タブの名前は、一覧のものにする", () => {
      const s = two(["db:d1", "empty:e1"]);
      expect(reconcile(s, { lists: LISTS, browser: [] })).toStrictEqual({
        state: s,
        close: [],
      });
      expect(reconcile(s, { lists: LISTS, browser: [] }).state).toBe(s);
      const { state } = reconcile(s, {
        lists: { b: [{ id: "w2", title: "新しい名前" }] },
      });
      expect(gwsOf(state, "g1").tabs).toStrictEqual([
        tab("a:w1"),
        { ...tab("b:w2"), title: "新しい名前" },
      ]);
    });

    it("一覧に無いタブは外す（空になったワークスペースは残す。#307）。一覧が分からないマシンのタブと、作ったばかりのタブ（keep）は残す", () => {
      const lists = { a: list("w1") };
      expect(order(reconcile(two(), { lists }).state)).toStrictEqual([
        "g1 a:w1 b:w2",
        "g2",
      ]);
      const s = two();
      const keep = new Set([key("a:w3")]);
      expect(reconcile(s, { lists, keep }).state).toBe(s);
    });

    it("消えたタブの組と、最後に使ったターミナルのタブも合わせる", () => {
      const s = workspaces(
        { g1: ["a:w1", "page:t1", "a:w2"] },
        {
          g1: {
            mixed: [
              {
                id: "m1",
                tree: right(paneKey("a", "w1", "p"), key("page:t1")),
              },
            ],
          },
        },
      );
      expect(reconcile(s, { lists: { a: list("w2") } }).state).toStrictEqual(
        workspaces(
          { g1: ["page:t1", "a:w2"] },
          { g1: { term: { target: "a", ws: "w2" } } },
        ),
      );
    });

    it("どこにも入っていないターミナルのタブは、1 つにつき新しいワークスペースを 1 つ作る。前の版の並び順の記録（#88）にあるものは、その順で先", () => {
      const lists = { a: list("w1", "w2"), b: list("w3") };
      const made = (legacyOrder?: { target: string; id: string }[]) =>
        reconcile(EMPTY_GWS, { lists, legacyOrder }).state.list.map((g) => [
          g.num,
          ...g.tabs.map((r) => (r.kind === "term" ? r.ws : r.id)),
        ]);
      expect(made()).toStrictEqual([
        [1, "w1"],
        [2, "w2"],
        [3, "w3"],
      ]);
      expect(
        made([
          { target: "b", id: "w3" },
          { target: "gone", id: "x" },
          { target: "a", id: "w2" },
        ]),
      ).toStrictEqual([
        [1, "w3"],
        [2, "w2"],
        [3, "w1"],
      ]);
    });

    it("同じタブが 2 つのワークスペースにあれば、先のものだけ残す", () => {
      const s = workspaces({ g1: ["a:w1"], g2: ["a:w1", "a:w3"] });
      expect(order(reconcile(s, { lists: LISTS }).state)).toStrictEqual([
        "g1 a:w1",
        "g2 a:w3",
        expect.stringMatching(/^g\w+ b:w2$/),
      ]);
    });
  });

  describe("内蔵ブラウザのタブに合わせる", () => {
    it("もう無いタブは外す。まだ読んでいない（undefined）うちは、捨てず、足しもしない", () => {
      const s = two(["page:t1"]);
      expect(reconcile(s, { lists: LISTS }).state).toBe(s);
      expect(order(reconcile(s, { lists: LISTS, browser: [] }).state)[1]).toBe(
        "g2 a:w3",
      );
    });

    it("どこにも入っていないタブは、開いたときのターミナルのタブがあるワークスペースに入れる。ターミナルから開いたのでなければ、新しく作る（#257）", () => {
      const r = reconcile(two(), {
        lists: LISTS,
        browser: [page("t1", "b", "w2"), page("t2", "a", "")],
      });
      expect(order(r.state)).toStrictEqual([
        "g1 a:w1 b:w2 page:t1",
        "g2 a:w3",
        expect.stringMatching(/^g\w+ page:t2$/),
      ]);
      expect(r.close).toStrictEqual([]);
    });

    it("元のターミナルのタブがもう無ければ閉じる。元のマシンの一覧がまだ分からなければ待つ", () => {
      const s = two();
      const r = reconcile(s, {
        lists: LISTS,
        browser: [page("gone", "a", "w9"), page("wait", "c", "w1")],
      });
      expect(r.close).toStrictEqual(["gone"]);
      expect(r.state).toBe(s);
    });

    it("別のワークスペースへ移したタブを、開いたときのワークスペースへ戻さない（#308）", () => {
      const s = two(["page:t1"]);
      const browser = [page("t1", "a", "w1")];
      expect(reconcile(s, { lists: LISTS, browser }).state).toBe(s);
    });
  });
}

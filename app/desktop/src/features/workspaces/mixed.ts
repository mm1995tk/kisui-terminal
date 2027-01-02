// 1 つの Tab に、種類やマシンの違う Pane を並べる記録（#753）。設計は docs/design/panes.md の「1 つの Tab に並べる」。
//
// - ワークスペースの記録（Gws.tabs）は、今までどおり、ターミナルのタブ・ブラウザのタブ・DB のタブを 1 つずつ持つ（ここでは「中身」と
//   呼ぶ）。そのうち 2 つ以上を 1 つの Tab に並べているとき、その組と分割の木を Gws.mixed に持つ。
// - 木の葉は、Window の中で重ならないキー：ターミナルのタブの Pane は paneKey、ブラウザのページは browserKey、DB は dbKey。
//   Pane がまだ分からないターミナルのタブ（作ったばかり）は、termKey の葉 1 つで場所を取っておく（terminal/layouts.ts が Pane に替える）。
// - 組は、木から決まる：木に葉のある中身が、その Tab に並んでいる。中身が 1 つになったら、組は無くなる（ふつうの Tab に戻る）。
// - この記録を知らない版の kisui は、中身を 1 つずつの Tab として出す（読み飛ばすだけで、中身は失わない）。
//
// DOM も Tauri も Solid も使わない。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import {
  keepPanes,
  layoutPanes,
  readLayout,
  renamePanes,
  type PaneLayout,
} from "../../panes/tree.ts";
import type { Gws, GwsState } from "./model.ts";
import { refKey, termKey, termOfKey, type TabRef } from "./refs.ts";

/** 2 つ以上の中身を並べた Tab 1 つ。 */
export interface MixedTab {
  id: string;
  /** 分割の木。葉は leafRef で中身に戻せるキー */
  tree: PaneLayout;
  /** ユーザーが付けた名前（無ければ省く。出すときは、先頭の中身の名前） */
  name?: string;
}

/** ターミナルのタブ（マシン target の、ワークスペース ws）の Pane id を指すキー。 */
export const paneKey = (
  target: string,
  ws: WorkspaceId,
  pane: string,
): string => JSON.stringify(["p", target, ws, pane]);

/** paneKey の中身。paneKey でなければ undefined。 */
export function paneOfKey(
  key: string,
): { target: string; ws: WorkspaceId; pane: string } | undefined {
  if (!key.startsWith('["p",')) return undefined;
  const [, target, ws, pane] = JSON.parse(key) as string[];
  return { target, ws, pane };
}

/** 葉のキーが指す中身のキー（refKey）。 */
export function leafRef(leaf: string): string {
  const p = paneOfKey(leaf);
  return p ? termKey(p.target, p.ws) : leaf;
}

/** 新しい組の id。 */
export function newMixedId(random: () => number = Math.random): string {
  let s = "m";
  for (let i = 0; i < 10; i++) s += Math.floor(random() * 36).toString(36);
  return s;
}

/** 木に並んでいる中身のキー（重なりは除く。左上から順）。 */
export const refsIn = (tree: PaneLayout): string[] => [
  ...new Set(layoutPanes(tree).map(leafRef)),
];

/** 中身 key（refKey）が並んでいる組。1 つだけの Tab なら undefined。 */
export function mixedOf(
  g: Pick<Gws, "mixed">,
  key: string,
): MixedTab | undefined {
  return g.mixed?.find((m) => refsIn(m.tree).includes(key));
}

/** 画面に出る Tab 1 つ。 */
export interface DisplayTab {
  /** Tab を指すキー：並びで最初の中身の refKey */
  key: string;
  /** 中身（並びの順。1 つだけの Tab なら 1 つ） */
  refs: TabRef[];
  mixed?: MixedTab;
}

/** ワークスペースの Tab を並びの順に（組は、最初の中身の場所に 1 つ）。tabs を渡すと、その中身だけで作る（出していないものを除くとき）。 */
export function displayTabs(
  g: Pick<Gws, "tabs" | "mixed">,
  tabs: readonly TabRef[] = g.tabs,
): DisplayTab[] {
  const out: DisplayTab[] = [];
  const byId = new Map<string, DisplayTab>();
  for (const r of tabs) {
    const key = refKey(r);
    const m = mixedOf(g, key);
    const at = m && byId.get(m.id);
    if (at) {
      at.refs.push(r);
      continue;
    }
    const d: DisplayTab = { key, refs: [r], ...(m ? { mixed: m } : {}) };
    out.push(d);
    if (m) byId.set(m.id, d);
  }
  return out;
}

/** 中身 key のある Tab。 */
export const displayTabOf = (
  g: Pick<Gws, "tabs" | "mixed">,
  key: string,
): DisplayTab | undefined =>
  displayTabs(g).find((d) => d.refs.some((r) => refKey(r) === key));

/** Tab を順に回る（次は後ろ・前は前。端では反対の端へ）。中身 key のある Tab から。Tab が 1 つなら undefined。 */
export function stepDisplay(
  list: readonly DisplayTab[],
  key: string,
  step: "next" | "prev",
): DisplayTab | undefined {
  const n = list.length;
  if (n <= 1) return undefined;
  const i = list.findIndex((d) => d.refs.some((r) => refKey(r) === key));
  return list[((i < 0 ? 0 : i) + (step === "next" ? 1 : n - 1)) % n];
}

/** 組の並び list を、今ある中身 tabs に合わせる：無い中身の葉を外し、中身が 2 つに満たない組を外す。変わらなければ同じ配列。 */
export function tidyMixed(
  list: readonly MixedTab[],
  tabs: readonly TabRef[],
): readonly MixedTab[] {
  // 1 つの中身は、1 つの組にだけ入る（先の組が勝つ）
  const free = new Set(tabs.map(refKey));
  const out: MixedTab[] = [];
  for (const m of list) {
    const tree = keepPanes(m.tree, (leaf) => free.has(leafRef(leaf)));
    const refs = tree ? refsIn(tree) : [];
    if (!tree || refs.length < 2) continue;
    for (const k of refs) free.delete(k);
    out.push(tree === m.tree ? m : { ...m, tree });
  }
  return out.length === list.length && out.every((m, i) => m === list[i])
    ? list
    : out;
}

export function withMixed(g: Gws, mixed: readonly MixedTab[]): Gws {
  const { mixed: _, ...rest } = g;
  return mixed.length > 0 ? { ...rest, mixed: [...mixed] } : rest;
}

/** 記録から読む。形の違うもの・無い中身・重なりは捨てる。無ければ undefined。 */
export function parseMixed(
  v: unknown,
  tabs: readonly TabRef[],
): MixedTab[] | undefined {
  if (!Array.isArray(v)) return undefined;
  const ids = new Set<string>();
  const list: MixedTab[] = [];
  for (const e of v as unknown[]) {
    if (typeof e !== "object" || e === null) continue;
    const { id, tree, name } = e as Record<string, unknown>;
    const t = readLayout(tree);
    if (typeof id !== "string" || ids.has(id) || !t) continue;
    ids.add(id);
    list.push({
      id,
      tree: t,
      ...(typeof name === "string" && name ? { name } : {}),
    });
  }
  const out = tidyMixed(list, tabs);
  return out.length > 0 ? [...out] : undefined;
}

function updateGws(s: GwsState, gid: string, f: (g: Gws) => Gws): GwsState {
  const list = s.list.map((g) => (g.id === gid ? f(g) : g));
  return list.every((g, i) => g === s.list[i]) ? s : { list };
}

/** 組 id の木を tree にする。 */
export function setMixedTree(
  s: GwsState,
  id: string,
  tree: PaneLayout,
): GwsState {
  const g = s.list.find((x) => x.mixed?.some((m) => m.id === id));
  if (!g) return s;
  return updateGws(s, g.id, (x) => {
    const old = x.mixed!.find((m) => m.id === id)!;
    if (old.tree === tree) return x;
    return withMixed(
      x,
      x.mixed!.map((m) => (m === old ? { ...m, tree } : m)),
    );
  });
}

/** 組 id に名前を付ける。空にすると、中身の名前をつなげた名前に戻る。 */
export function renameMixed(s: GwsState, id: string, name: string): GwsState {
  const g = s.list.find((x) => x.mixed?.some((m) => m.id === id));
  const n = name.trim();
  if (!g) return s;
  return updateGws(s, g.id, (x) =>
    withMixed(
      x,
      x.mixed!.map((m) => {
        if (m.id !== id || (m.name ?? "") === n) return m;
        const { name: _, ...rest } = m;
        return n ? { ...rest, name: n } : rest;
      }),
    ),
  );
}

/** 作ったばかりのターミナルのタブが、場所だけ取っている葉（sharedTree の中だけの印）。 */
const PENDING = "new";

/** ターミナルのタブの Pane の id でない葉か（sharedTree の木の中で。terminal/layouts.ts の SharedTrees.foreign）。 */
export const isForeignLeaf = (leaf: string): boolean => leaf.startsWith("[");

/** ターミナルのタブ（target の ws）の入った組の木を、そのタブの Pane の葉だけ、マシンの中の id にしたもの。組でなければ undefined。 */
export function sharedTree(
  s: GwsState,
  target: string,
  ws: WorkspaceId,
): PaneLayout | undefined {
  const key = termKey(target, ws);
  for (const g of s.list) {
    const m = mixedOf(g, key);
    if (m)
      return renamePanes(m.tree, (leaf) => {
        if (leaf === key) return PENDING;
        return leafRef(leaf) === key ? paneOfKey(leaf)!.pane : leaf;
      });
  }
  return undefined;
}

/** sharedTree で得た木を書き換えたもの tree を、組の木にする。 */
export function setSharedTree(
  s: GwsState,
  target: string,
  ws: WorkspaceId,
  tree: PaneLayout,
): GwsState {
  const key = termKey(target, ws);
  const m = s.list.flatMap((g) => mixedOf(g, key) ?? [])[0];
  if (!m) return s;
  return setMixedTree(
    s,
    m.id,
    renamePanes(tree, (leaf) =>
      isForeignLeaf(leaf) ? leaf : paneKey(target, ws, leaf),
    ),
  );
}

/** 組の木が now と before で違う Tab に並んでいる、ターミナルのタブのマシン（組でなくなったものも）。 */
export function changedTargets(now: GwsState, before: GwsState): string[] {
  const trees = (s: GwsState) =>
    new Set(s.list.flatMap((g) => (g.mixed ?? []).map((m) => m.tree)));
  const a = trees(now);
  const b = trees(before);
  const out = new Set<string>();
  for (const [x, y] of [
    [a, b],
    [b, a],
  ])
    for (const t of x) {
      if (y.has(t)) continue;
      for (const leaf of layoutPanes(t)) {
        const at = paneOfKey(leaf) ?? termOfKey(leaf);
        if (at) out.add(at.target);
      }
    }
  return [...out];
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { down, key, right, tab, workspaces } =
    await import("../../../tests/support/workspaces.ts");

  const T1 = key("dev:w1");
  const T2 = key("dev:w2");
  const B = key("page:b1");
  const D = key("db:d1");
  const p = (id: string, ws = "w1") => paneKey("dev", ws, id);

  const TREE = right(p("t1"), down(p("t2"), right(B, D)));
  /** g1 の w1（Pane は t1 と t2）・b1・d1 を 1 つの Tab に並べ、w2 は 1 つだけの Tab。 */
  const state = (mixed: MixedTab[] = [{ id: "m1", tree: TREE }]): GwsState =>
    workspaces(
      { g1: ["dev:w1", "page:b1", "dev:w2", "db:d1"], g2: [] },
      { g1: { mixed } },
    );
  const tabs = state().list[0].tabs;

  it("葉のキーは、ターミナルの Pane ならそのタブに、ページと DB なら自分に戻る", () => {
    expect(paneOfKey(p("t1"))).toStrictEqual({
      target: "dev",
      ws: "w1",
      pane: "t1",
    });
    expect(paneOfKey(B)).toBeUndefined();
    expect([p("t1"), B, T1].map(leafRef)).toStrictEqual([T1, B, T1]);
  });

  describe("画面に出る Tab", () => {
    it("組は、最初の中身の場所に 1 つの Tab で出る", () => {
      const g = state().list[0];
      const keys = (list: DisplayTab[]) =>
        list.map((d) => [d.key, ...d.refs.map(refKey)]);
      expect(keys(displayTabs(g))).toStrictEqual([
        [T1, T1, B, D],
        [T2, T2],
      ]);
      // 出していない中身を除く
      expect(keys(displayTabs(g, g.tabs.slice(1)))).toStrictEqual([
        [B, B, D],
        [T2, T2],
      ]);
      expect(displayTabOf(g, D)?.key).toBe(T1);
      expect(displayTabOf(g, key("page:none"))).toBeUndefined();
    });

    it("並びの順に回り、端では反対の端へ。1 つだけなら、移る先が無い", () => {
      const list = displayTabs(state().list[0]);
      expect(stepDisplay(list, B, "next")?.key).toBe(T2);
      expect(stepDisplay(list, T2, "next")?.key).toBe(T1);
      expect(stepDisplay(list, T1, "prev")?.key).toBe(T2);
      expect(stepDisplay(list.slice(0, 1), T1, "next")).toBeUndefined();
    });
  });

  describe("組の記録", () => {
    it("読むときに、形の違う組・同じ id の 2 つ目・中身が 2 つに満たない組を捨て、無い中身の葉と、先の組にもうある中身を外す", () => {
      const good = { id: "m1", tree: right(p("t1"), B), name: "作業" };
      expect(
        parseMixed(
          [
            7,
            { id: "x", tree: { dir: "right" } },
            { tree: right(B, D) },
            good,
            { ...good, tree: right(T2, D) },
            { id: "m2", tree: right(B, right(T2, right(D, key("page:no")))) },
            { id: "m3", tree: right(key("page:no"), B) },
          ],
          tabs,
        ),
      ).toStrictEqual([good, { id: "m2", tree: right(T2, D) }]);
      expect(parseMixed([7], tabs)).toBeUndefined();
      expect(parseMixed("x", tabs)).toBeUndefined();
    });

    it("名前を付ける。空にすると外す。木と名前が変わらなければ、同じ記録", () => {
      const s = renameMixed(state(), "m1", " dev ");
      expect(s.list[0].mixed).toStrictEqual([
        { id: "m1", tree: TREE, name: "dev" },
      ]);
      expect(renameMixed(s, "m1", "")).toStrictEqual(state());
      expect(renameMixed(s, "none", "x")).toBe(s);
      expect(setMixedTree(s, "m1", TREE)).toBe(s);
      expect(setMixedTree(s, "none", right(B, D))).toBe(s);
    });
  });

  describe("ターミナルのタブから見た木", () => {
    it("自分の Pane はマシンの中の id、ほかの葉はキーのまま。書き戻すと、組の木になる", () => {
      const s = state();
      const t = sharedTree(s, "dev", "w1")!;
      expect(t).toStrictEqual(right("t1", down("t2", right(B, D))));
      expect([p("t1"), B, "t1"].map(isForeignLeaf)).toStrictEqual([
        true,
        true,
        false,
      ]);
      const next = setSharedTree(s, "dev", "w1", right("t3", t));
      expect(mixedOf(next.list[0], T1)?.tree).toStrictEqual(
        right(p("t3"), TREE),
      );
      expect(sharedTree(s, "dev", "w2")).toBeUndefined();
      expect(setSharedTree(s, "dev", "w2", t)).toBe(s);
    });

    it("木が変わった組のマシンを挙げる。Pane がまだ分からないターミナルのタブの場所（termKey の葉）も数える", () => {
      const s = state();
      const pending = state([{ id: "m1", tree: right(B, key("pc:w9")) }]);
      expect(changedTargets(s, s)).toStrictEqual([]);
      expect(changedTargets(s, state([]))).toStrictEqual(["dev"]);
      expect(changedTargets(state([]), s)).toStrictEqual(["dev"]);
      expect(changedTargets(pending, s).sort()).toStrictEqual(["dev", "pc"]);
    });
  });
}

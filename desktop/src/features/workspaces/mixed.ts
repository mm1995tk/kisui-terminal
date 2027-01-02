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
  const {
    joinTab,
    leaveTab,
    settle,
    dropTab,
    moveTabBefore,
    moveTabStep,
    moveTabTo,
  } = await import("./membership.ts");
  const { browserKey, dbKey, parseGws, refKey, termKey } =
    await import("./model.ts");

  // 1 つの Tab に種類の違う Pane を並べる記録（mixed.ts。#753）を確かめる。

  const leaf = (pane: string): PaneLayout => ({ pane });
  const right = (a: PaneLayout, b: PaneLayout, ratio = 0.5): PaneLayout => ({
    dir: "right",
    ratio,
    a,
    b,
  });
  const down = (a: PaneLayout, b: PaneLayout, ratio = 0.5): PaneLayout => ({
    dir: "down",
    ratio,
    a,
    b,
  });

  const T1 = termKey("dev", "w1");
  const T2 = termKey("dev", "w2");
  const B = browserKey("b1");
  const D = dbKey("d1");
  const p = (id: string, ws = "w1") => paneKey("dev", ws, id);

  const term = (ws: string): TabRef => ({
    kind: "term",
    target: "dev",
    ws,
    title: ws,
  });
  /** ワークスペース g1（ターミナル w1・ブラウザ b1・DB d1・ターミナル w2）と、空の g2。 */
  const state = (over: Partial<Gws> = {}): GwsState => ({
    list: [
      {
        id: "g1",
        name: "",
        num: 1,
        tabs: [
          term("w1"),
          { kind: "browser", id: "b1" },
          { kind: "db", id: "d1", target: "dev", connection: "main" },
          term("w2"),
        ],
        term: { target: "dev", ws: "w1" },
        ...over,
      },
      { id: "g2", name: "", num: 2, tabs: [] },
    ],
  });
  const keys = (s: GwsState, i = 0) =>
    displayTabs(s.list[i]).map((d) => d.refs.map(refKey));

  /** w1（t1|t2）の t2 の下に、ブラウザを並べ、その右に DB を並べたもの。 */
  function three(): GwsState {
    const a = joinTab(
      state(),
      "g1",
      {
        leaf: p("t2"),
        plain: right(leaf(p("t1")), leaf(p("t2"))),
        dir: "down",
      },
      leaf(B),
      "m1",
    );
    return joinTab(a, "g1", { leaf: B, plain: leaf(B), dir: "right" }, leaf(D));
  }

  describe("葉のキー", () => {
    it("ターミナルの Pane は、そのタブに、ページと DB は自分に戻る", () => {
      expect(paneOfKey(p("t1"))).toStrictEqual({
        target: "dev",
        ws: "w1",
        pane: "t1",
      });
      expect(leafRef(p("t1"))).toBe(T1);
      expect(leafRef(B)).toBe(B);
      expect(leafRef(T1)).toBe(T1);
      expect(paneOfKey(B)).toBeUndefined();
    });
  });

  describe("joinTab", () => {
    it("Pane の隣に、別の Tab の中身を並べる。サイドバーでは 1 つの Tab になる", () => {
      const s = three();
      expect(keys(s)).toStrictEqual([[T1, B, D], [T2]]);
      expect(s.list[0].mixed?.map((m) => [m.id, m.tree])).toStrictEqual([
        [
          "m1",
          right(leaf(p("t1")), down(leaf(p("t2")), right(leaf(B), leaf(D)))),
        ],
      ]);
    });

    it("並びで離れた中身は、相手の Tab のすぐ後ろへ動く", () => {
      const s = joinTab(
        state(),
        "g1",
        { leaf: B, plain: leaf(B), dir: "left" },
        leaf(p("t1", "w2")),
      );
      expect(keys(s)).toStrictEqual([[T1], [B, T2], [D]]);
      expect(s.list[0].mixed?.[0].tree).toStrictEqual(
        right(leaf(p("t1", "w2")), leaf(B)),
      );
    });

    it("ほかの組にあった中身は、そこから外れる。残りが 1 つなら、その組は無くなる", () => {
      const a = joinTab(
        state(),
        "g1",
        { leaf: B, plain: leaf(B), dir: "right" },
        leaf(D),
      );
      const s = joinTab(
        a,
        "g1",
        { leaf: p("t1"), plain: leaf(p("t1")), dir: "right" },
        leaf(D),
      );
      expect(keys(s)).toStrictEqual([[T1, D], [B], [T2]]);
      expect(s.list[0].mixed?.length).toBe(1);
    });

    it("同じ Tab にもうある中身・無い葉・無い中身では、変えない", () => {
      const s = three();
      const at = { leaf: p("t1"), plain: leaf(p("t1")), dir: "right" as const };
      expect(joinTab(s, "g1", at, leaf(D))).toBe(s);
      expect(joinTab(s, "g1", { ...at, leaf: p("t9") }, leaf(T2))).toBe(s);
      expect(joinTab(s, "g1", at, leaf(browserKey("none")))).toBe(s);
      expect(joinTab(s, "g9", at, leaf(T2))).toBe(s);
    });
  });

  describe("leaveTab", () => {
    it("組から出した中身は、元の Tab のすぐ後ろの Tab になる", () => {
      const s = leaveTab(three(), "g1", B);
      expect(keys(s)).toStrictEqual([[T1, D], [B], [T2]]);
      expect(s.list[0].mixed?.[0].tree).toStrictEqual(
        right(leaf(p("t1")), down(leaf(p("t2")), leaf(D))),
      );
      // もう 1 つ出すと、ふつうの Tab に戻る
      const plain = leaveTab(s, "g1", D);
      expect(plain.list[0].mixed).toBeUndefined();
      expect(keys(plain)).toStrictEqual([[T1], [D], [B], [T2]]);
    });
  });

  describe("組を、今ある中身に合わせる", () => {
    it("閉じた中身の Pane を外し、中身が 1 つになった組を外す", () => {
      const a = dropTab(three(), browserKey("b1"));
      expect(a.list[0].mixed?.[0].tree).toStrictEqual(
        right(leaf(p("t1")), down(leaf(p("t2")), leaf(D))),
      );
      const b = dropTab(a, termKey("dev", "w1"));
      expect(b.list[0].mixed).toBeUndefined();
      expect(keys(b)).toStrictEqual([[D], [T2]]);
    });

    it("変わらなければ、同じ記録を返す", () => {
      const s = three();
      expect(settle(s, s)).toBe(s);
    });
  });

  describe("記録の読み書き", () => {
    it("書いて読むと、同じ並びになる", () => {
      const s = renameMixed(three(), "m1", " dev ");
      expect(s.list[0].mixed?.[0].name).toBe("dev");
      expect(parseGws(JSON.parse(JSON.stringify(s)))).toStrictEqual(s);
    });

    it("形の違う組・無い中身だけの組は捨てる（中身のタブは残る）", () => {
      const raw = JSON.parse(JSON.stringify(three()));
      raw.list[0].mixed = [
        { id: "x", tree: { dir: "right" } },
        { id: "y", tree: right(leaf(browserKey("no")), leaf(B)) },
        7,
      ];
      const s = parseGws(raw);
      expect(s.list[0].mixed).toBeUndefined();
      expect(s.list[0].tabs.length).toBe(4);
    });
  });

  describe("Tab を動かす", () => {
    it("組は、中身ごと動く", () => {
      const s = three();
      // 1 つ下へ（隣の Tab を飛び越える）
      const a = moveTabStep(s, "g1", B, "down");
      expect(a && keys(a)).toStrictEqual([[T2], [T1, B, D]]);
      // 端では動かない
      expect(a && moveTabStep(a, "g1", B, "down")).toBeNull();
      const b = a && moveTabBefore(a, "g1", D, T2);
      expect(b && keys(b)).toStrictEqual([[T1, B, D], [T2]]);
      // 自分の中へは動かない
      expect(moveTabBefore(s, "g1", T1, D)).toBeNull();
    });

    it("ふつうの Tab は、組の前へ動く（組の間には入らない）", () => {
      const s = moveTabBefore(three(), "g1", T2, D);
      expect(s && keys(s)).toStrictEqual([[T2], [T1, B, D]]);
    });

    it("別のワークスペースへ移しても、組のまま。最後に使ったターミナルのタブは、残ったものになる", () => {
      const s = moveTabTo(three(), D, "g2", null);
      expect(s && keys(s)).toStrictEqual([[T2]]);
      expect(s && keys(s, 1)).toStrictEqual([[T1, B, D]]);
      expect(s?.list[0].mixed).toBeUndefined();
      expect(s?.list[1].mixed?.[0].id).toBe("m1");
      expect(s?.list[0].term).toStrictEqual({ target: "dev", ws: "w2" });
    });
  });

  describe("閉じたあと・順に回る", () => {
    it("同じ Tab に別のターミナルのタブがあれば、最後に使ったターミナルのタブを、そこへ渡す", () => {
      const joined = joinTab(
        state({ tabs: [term("w1"), term("w3"), term("w2")] }),
        "g1",
        { leaf: p("t1"), plain: leaf(p("t1")), dir: "right" },
        leaf(p("t1", "w2")),
      );
      const s = dropTab(joined, termKey("dev", "w1"));
      expect(s.list[0].term).toStrictEqual({ target: "dev", ws: "w2" });
    });

    it("stepDisplay は、Tab を並びの順に回る", () => {
      const list = displayTabs(three().list[0]);
      expect(stepDisplay(list, B, "next")?.key).toBe(T2);
      expect(stepDisplay(list, T2, "next")?.key).toBe(T1);
      expect(stepDisplay(list, T1, "prev")?.key).toBe(T2);
      expect(stepDisplay(list.slice(0, 1), T1, "next")).toBeUndefined();
    });
  });

  describe("ターミナルのタブから見た木", () => {
    it("自分の Pane はマシンの中の id、ほかの葉はキーのまま。書き戻すと、組の木になる", () => {
      const s = three();
      const t = sharedTree(s, "dev", "w1")!;
      expect(t).toStrictEqual(
        right(leaf("t1"), down(leaf("t2"), right(leaf(B), leaf(D)))),
      );
      expect(sharedTree(s, "dev", "w2")).toBeUndefined();
      const next = setSharedTree(s, "dev", "w1", right(leaf("t3"), t));
      expect(mixedOf(next.list[0], T1)?.tree).toStrictEqual(
        right(leaf(p("t3")), s.list[0].mixed![0].tree),
      );
      expect(changedTargets(next, s)).toStrictEqual(["dev"]);
      expect(changedTargets(s, s)).toStrictEqual([]);
      // Pane がまだ分からないターミナルのタブの場所も数える（増えた Pane に替えるため）
      const pending = joinTab(
        state(),
        "g1",
        { leaf: B, plain: leaf(B), dir: "down" },
        leaf(T2),
      );
      expect(changedTargets(pending, state())).toStrictEqual(["dev"]);
    });
  });
}

// 1 つの Tab に、種類やマシンの違う Pane を並べる記録（#753）。設計は docs/design/panes.md の「1 つの Tab に並べる」。
//
// - ワークスペースの記録（Gws.tabs）は、今までどおり、ターミナルのタブ・ブラウザのタブ・DB のタブを 1 つずつ持つ（ここでは「中身」と
//   呼ぶ）。そのうち 2 つ以上を 1 つの Tab に並べているとき、その組と分割の木を Gws.mixed に持つ。
// - 木の葉は、Window の中で重ならないキー：ターミナルのタブの Pane は paneKey、ブラウザのページは browserKey、DB は dbKey。
//   Pane がまだ分からないターミナルのタブ（作ったばかり）は、termKey の葉 1 つで場所を取っておく（terminal/layouts.ts が Pane に替える）。
// - 組は、木から決まる：木に葉のある中身が、その Tab に並んでいる。中身が 1 つになったら、組は無くなる（ふつうの Tab に戻る）。
// - この記録を知らない版の kisui は、中身を 1 つずつの Tab として出す（読み飛ばすだけで、中身は失わない）。
//
// DOM も Tauri も Solid も使わない（node --test で確かめられる）。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import {
  graftPane,
  keepPanes,
  layoutPanes,
  readLayout,
  renamePanes,
  splitPane,
  type PaneLayout,
  type SplitDir,
} from "#base/panes/tree.ts";
import type { Gws, GwsState } from "./model.ts";
import { refKey, termKey, termOfKey, type TabRef } from "./refs.ts";

/** 2 つ以上の中身を並べた Tab 1 つ。 */
export interface MixedTab {
  id: string;
  /** 分割の木。葉は leafRef で中身に戻せるキー */
  tree: PaneLayout;
  /** ユーザーが付けた名前（無ければ省く。出すときは、中身の名前をつなげる） */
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
function tidyMixed(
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

/** 記録を書き換えるたびに通す：どのワークスペースの組も、今ある中身に合わせる。変わらなければ同じ記録。 */
export function tidy(s: GwsState): GwsState {
  let changed = false;
  const list = s.list.map((g) => {
    if (!g.mixed) return g;
    const mixed = tidyMixed(g.mixed, g.tabs);
    if (mixed === g.mixed) return g;
    changed = true;
    return withMixed(g, mixed);
  });
  return changed ? { list } : s;
}

function withMixed(g: Gws, mixed: readonly MixedTab[]): Gws {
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

/** 並び list の、at 番目に items を入れたもの。 */
const insertAt = <T>(
  list: readonly T[],
  at: number,
  items: readonly T[],
): T[] => [...list.slice(0, at), ...items, ...list.slice(at)];

/** 並び rest の、中身 keys のうち一番後ろのもののすぐ後ろに、ref を入れたもの。 */
function insertAfter(
  rest: readonly TabRef[],
  keys: readonly string[],
  ref: TabRef,
): TabRef[] {
  const last = rest.reduce(
    (at, r, i) => (keys.includes(refKey(r)) ? i : at),
    -1,
  );
  return insertAt(rest, last + 1, [ref]);
}

/**
 * ワークスペース gid で、葉 at のある Tab の、その葉の dir の側に、木 sub（1 つの中身の葉だけの木）を並べる。中身は、もう同じ
 * ワークスペースの tabs にあること。組でない Tab なら、その木 plain（中身の Pane の木）から組を作る。sub の中身がほかの組にあれば、
 * そこから外す。並びでは、並べた相手の Tab のすぐ後ろへ動かす（Sidebar の行が 1 つになる場所は、相手の Tab の場所）。
 * 同じ Tab にもうある・葉や中身が無いなら、同じ記録。
 */
export function joinTab(
  s: GwsState,
  gid: string,
  at: { leaf: string; plain: PaneLayout; dir: SplitDir },
  sub: PaneLayout,
  id: string = newMixedId(),
): GwsState {
  const g = s.list.find((x) => x.id === gid);
  const [key, ...more] = refsIn(sub);
  const home = leafRef(at.leaf);
  if (!g || key === undefined || more.length > 0 || key === home) return s;
  const ref = g.tabs.find((r) => refKey(r) === key);
  if (!ref || !g.tabs.some((r) => refKey(r) === home)) return s;
  const m = mixedOf(g, home);
  const base = m?.tree ?? at.plain;
  if (!layoutPanes(base).includes(at.leaf) || refsIn(base).includes(key))
    return s;
  // sub の代わりの葉を足してから、その場所に sub を入れる
  const tree = graftPane(splitPane(base, at.leaf, key, at.dir), key, sub);
  return tidy(
    updateGws(s, gid, (x) => {
      const others = (x.mixed ?? []).flatMap((o): MixedTab[] => {
        if (o === m) return [{ ...o, tree }];
        const left = keepPanes(o.tree, (leaf) => leafRef(leaf) !== key);
        return left ? [left === o.tree ? o : { ...o, tree: left }] : [];
      });
      const mixed = m ? others : [...others, { id, tree }];
      // 相手の Tab の、最後の中身のすぐ後ろへ
      const rest = x.tabs.filter((r) => r !== ref);
      return withMixed(
        { ...x, tabs: insertAfter(rest, refsIn(base), ref) },
        mixed,
      );
    }),
  );
}

/** 中身 key を、組から出して 1 つの Tab にする（並びでは、元の Tab のすぐ後ろ）。組に入っていなければ同じ記録。 */
export function leaveTab(s: GwsState, gid: string, key: string): GwsState {
  const g = s.list.find((x) => x.id === gid);
  const m = g && mixedOf(g, key);
  const ref = g?.tabs.find((r) => refKey(r) === key);
  if (!g || !m || !ref) return s;
  const rest = g.tabs.filter((r) => r !== ref);
  const tabs = insertAfter(rest, refsIn(m.tree), ref);
  return tidy(
    updateGws(s, gid, (x) =>
      withMixed(
        { ...x, tabs },
        x.mixed!.flatMap((o) => {
          if (o !== m) return [o];
          const tree = keepPanes(o.tree, (leaf) => leafRef(leaf) !== key);
          return tree ? [{ ...o, tree }] : [];
        }),
      ),
    ),
  );
}

/**
 * 中身 key のある Tab（組なら、中身の全部）を、ワークスペース to の、中身 before のある Tab のすぐ前へ動かす（before が null か、to に
 * 無ければ一番後ろ）。別のワークスペースへも動かせる。動かさなかったとき（Tab か to が無い・もうそこにある）は null。
 * 移したあとの、最後に使ったターミナルのタブ（Gws.term）の直しは、呼ぶ側（model.ts の moveTabTo）がする。
 */
export function moveDisplayTab(
  s: GwsState,
  key: string,
  to: string,
  before: string | null,
): GwsState | null {
  const from = s.list.find((g) => g.tabs.some((r) => refKey(r) === key));
  const dest = s.list.find((g) => g.id === to);
  const d = from && displayTabOf(from, key);
  if (!from || !d || !dest) return null;
  const moving = new Set(d.refs);
  if (from === dest && d.refs.some((r) => refKey(r) === before)) return null;
  const rest = dest.tabs.filter((r) => !moving.has(r));
  const next = before === null ? undefined : displayTabOf(dest, before);
  const at = next ? rest.indexOf(next.refs[0]) : -1;
  const tabs = insertAt(rest, at < 0 ? rest.length : at, d.refs);
  if (from === dest && tabs.every((r, i) => r === dest.tabs[i])) return null;
  return {
    list: s.list.map((g) => {
      if (g === dest)
        return from === dest || !d.mixed
          ? { ...g, tabs }
          : withMixed({ ...g, tabs }, [...(g.mixed ?? []), d.mixed]);
      if (g !== from) return g;
      return withMixed(
        { ...g, tabs: g.tabs.filter((r) => !moving.has(r)) },
        (g.mixed ?? []).filter((m) => m !== d.mixed),
      );
    }),
  };
}

/**
 * 中身 key を閉じたあとに、同じ Tab で出す中身（並びで次のもの、無ければ前のもの）。1 つだけの Tab なら undefined
 * （隣の Tab に移る。model.ts の after）。
 */
export function sameTabAfter(
  g: Pick<Gws, "tabs" | "mixed">,
  key: string,
): TabRef | undefined {
  const refs = displayTabOf(g, key)?.refs ?? [];
  const i = refs.findIndex((r) => refKey(r) === key);
  return refs[i + 1] ?? refs[i - 1];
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

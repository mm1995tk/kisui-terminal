// どの中身（ターミナルのタブ・ブラウザ・DB・空のタブ）が、どのワークスペースの、どの Tab の、どの場所に属するかを変える決まり。
// 足す・外す・移す・並べる・組から出す・マシンの一覧に合わせる、の全部がここにある。
//
// ワークスペースの記録（Gws）には、中身の並び（tabs）から決まるものが 2 つ付いている：1 つの Tab に並べた組（mixed）と、最後に使った
// ターミナルのタブ（term）。中身の並びを変えたら、必ず settle がこの 2 つを合わせるので、呼ぶ側（閉じる・移す・並べる操作）は、
// 組や term のことを知らなくてよい。
//
// 組の木の形と、画面に出る Tab の読み方は mixed.ts、ワークスペースそのもの（作る・名前・順・保存）は model.ts。
// DOM も Tauri も Solid も使わない。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import {
  graftPane,
  keepPanes,
  layoutPanes,
  splitPane,
  type PaneLayout,
  type SplitDir,
} from "../../panes/tree.ts";
import { termAfter } from "./afterClose.ts";
import {
  displayTabOf,
  displayTabs,
  leafRef,
  mixedOf,
  newMixedId,
  refsIn,
  tidyMixed,
  withMixed,
  type MixedTab,
} from "./mixed.ts";
import {
  addBrowserWorkspace,
  addWorkspace,
  emptyTabOf,
  gwsOfTab,
  gwsOfTerm,
  renamePage,
  sameTerm,
  setActiveTerm,
  update,
  type Gws,
  type GwsState,
} from "./model.ts";
import {
  emptyKey,
  isTerm,
  refKey,
  termKey,
  termOfKey,
  type PageRef,
  type TabRef,
} from "./refs.ts";

/**
 * 中身の並びを変えた記録 next を、つじつまの合う形にする：無くなった中身を組から外し（中身が 1 つになった組は無くす）、最後に使った
 * ターミナルのタブが無くなっていれば隣へ移す。before は変える前の記録（隣を決めるのに使う）。変えることが無ければ next をそのまま返す。
 * 下の操作はどれもこれを通して返す。記録を持つ側（controller.ts・detachedTabScreen.ts の setGws）も、書き換えるたびに通す。
 */
export const settle = (before: GwsState, next: GwsState): GwsState =>
  passActiveTerm(before, tidy(next));

/** どのワークスペースの組も、今ある中身に合わせる。変わらなければ同じ記録。 */
function tidy(s: GwsState): GwsState {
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

/**
 * 最後に使っていたターミナルのタブ（term）が閉じられたワークスペースの term を、残っているターミナルのタブへ移す（どれにするかは
 * afterClose.ts の termAfter）。ターミナルのタブがもう無ければ term を消す。
 * 今いるワークスペースで出すターミナルのタブは term から決まる（features/workspaces/controller.ts の focus）ので、閉じたタブの隣が出る。
 * タブが無くなったワークスペースは外さない（#307）。before は、タブを外す前の記録。
 */
function passActiveTerm(before: GwsState, s: GwsState): GwsState {
  const list = s.list.map((g): Gws => {
    const t = g.term;
    if (!t || g.tabs.some((r) => sameTerm(r, t.target, t.ws))) return g;
    const old = before.list.find((x) => x.id === g.id);
    const next = termAfter(old ?? g, g.tabs, termKey(t.target, t.ws));
    const { term: _, ...rest } = g;
    return next
      ? { ...rest, term: { target: next.target, ws: next.ws } }
      : rest;
  });
  return sameList(list, s.list) ? s : { list };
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

/** ページのタブ（ブラウザ・DB・空のタブ）ref を、ワークスペース id の一番後ろに足す（すでにどこかにあれば何もしない）。 */
export function addPage(s: GwsState, id: string, ref: PageRef): GwsState {
  if (gwsOfTab(s, refKey(ref))) return s;
  return update(s, id, (g) => ({ ...g, tabs: [...g.tabs, ref] }));
}

/**
 * 中身 key（refKey。種類は問わない）を記録から外す。閉じたとき・マシンにつながっていなくて閉じられないときに使う。
 * 最後の中身を外したワークスペースは、空のまま残る（#307）。どこにも無ければ、同じ記録。
 */
export function dropTab(s: GwsState, key: string): GwsState {
  const g = gwsOfTab(s, key);
  if (!g) return s;
  return settle(
    s,
    update(s, g.id, (x) => ({
      ...x,
      tabs: x.tabs.filter((r) => refKey(r) !== key),
    })),
  );
}

/**
 * ターミナルのタブを、ワークスペース id の一番後ろに足す。足したタブを最後に使っていたタブにする
 * （activate が false なら、最後に使っていたタブは変えない。ほかにターミナルのタブが無ければ、足したタブになる。`kisui pane open`）。
 * そのタブがもう同じワークスペースにあれば何もしない。作った直後にマシンの一覧の知らせが先に届いて、別のワークスペースとして入ってしまっていたら、
 * そこから外してこちらに入れる（そのワークスペースが空になれば、並びから外す）。
 */
export function addTerm(
  s: GwsState,
  id: string,
  target: string,
  ws: WorkspaceId,
  title = "",
  activate = true,
): GwsState {
  const home = s.list.find((g) => g.id === id);
  if (!home || sameGws(gwsOfTerm(s, target, ws), home)) return s;
  // 別のワークスペースに先に入っていたなら、その名前を引き継ぐ（名前が空のまま「(no folder yet)」と出ないように）
  const moved = gwsOfTerm(s, target, ws)?.tabs.find((r) =>
    sameTerm(r, target, ws),
  );
  const name = title || (moved && isTerm(moved) ? moved.title : "");
  const list = s.list.flatMap((g): Gws[] => {
    if (g.id === id)
      return [
        {
          ...g,
          tabs: [...g.tabs, { kind: "term", target, ws, title: name }],
          term: activate ? { target, ws } : (g.term ?? { target, ws }),
        },
      ];
    if (!g.tabs.some((r) => sameTerm(r, target, ws))) return [g];
    const tabs = g.tabs.filter((r) => !sameTerm(r, target, ws));
    // 空になるのは、整理（adoptOrphanTerms）がこのタブのために作ったワークスペースだけ（作ったばかりのタブは、ほかのワークスペースに入りようがない）。
    // ユーザーが作ったものではないので、空のワークスペースとして残さずに外す
    return tabs.length === 0 ? [] : [{ ...g, tabs }];
  });
  return settle(s, { list });
}

const sameGws = (a: Gws | undefined, b: Gws): boolean => a?.id === b.id;

/**
 * 空のタブ id を、足したばかりのタブ key（refKey）に替える：key を空のタブの場所へ動かし、空のタブを外す。空のタブに付けた名前は、
 * ページのタブなら引き継ぐ（ターミナルのタブの名前はマシンが持つので、作るときに渡す）。
 * 作るのを待つ間に、空のタブが閉じられていたら、key は足した場所のまま。別のワークスペースへ動かされていたら、そこへ入れる。
 */
export function fillEmpty(s: GwsState, id: string, key: string): GwsState {
  const home = gwsOfTab(s, emptyKey(id));
  const empty = emptyTabOf(s, id);
  if (!home || !empty || !gwsOfTab(s, key)) return s;
  let next = moveTabTo(s, key, home.id, emptyKey(id)) ?? s;
  next = dropTab(next, emptyKey(id));
  if (empty.name) next = renamePage(next, key, empty.name);
  const t = termOfKey(key);
  return t ? setActiveTerm(next, t.target, t.ws) : next;
}

/**
 * 中身 key のある Tab（組なら、中身の全部）を、ワークスペース to の、中身 before のある Tab のすぐ前へ動かす（before が null か、to に
 * 無ければ一番後ろ）。別のワークスペースへも動かせる。動かさなかったとき（Tab か to が無い・もうそこにある）は null。
 */
function moveDisplayTab(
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
 * タブ key（refKey）を、ワークスペース to の、before のタブのすぐ前へ移す（before が null か、to のタブでなければ一番後ろ）。#308。
 * 今のワークスペースと to が違えば、今のワークスペースから外して to に入れる（1 回の書き換え。どちらにも無い・両方にある状態を作らない）。
 * 同じなら、中での並べ替え（moveTabBefore）。動かすのは記録の所属と並びだけで、タブそのもの（TermRef・BrowserRef）は同じものを使う
 * （ターミナルのタブのマシンとワークスペース、ブラウザのタブの id と名前は変わらない）。
 * 移動元は、最後のタブを移しても空のまま残る（外すのは removeGws だけ）。移動元が最後に使っていたターミナルのタブを移したら、
 * 元の並びで隣のターミナルのタブを最後に使ったものにする（settle。閉じたときと同じ）。
 * 移動先が最後に使っていたターミナルのタブは変えない（移したタブを移動先で出すかは、呼ぶ側が setActiveTerm と表示の記録で決める）。
 * 動かさなかったとき（タブか to が無い・もうそこにある）は null。
 */
export function moveTabTo(
  s: GwsState,
  key: string,
  to: string,
  before: string | null,
): GwsState | null {
  const from = gwsOfTab(s, key);
  if (!from || !s.list.some((g) => g.id === to)) return null;
  const next = moveDisplayTab(s, key, to, before);
  return next && settle(s, next);
}

/**
 * ワークスペースの中のタブ（key は refKey）を、before のタブのすぐ前へ動かす（before が null なら一番後ろ）。
 * 動かせるのは同じワークスペースの中だけ。before がそのワークスペースのタブでなければ、一番後ろへ動かす（別のワークスペースへは移さない）。
 * 動かさなかったときは null。
 */
export function moveTabBefore(
  s: GwsState,
  id: string,
  key: string,
  before: string | null,
): GwsState | null {
  return s.list.some(
    (g) => g.id === id && g.tabs.some((r) => refKey(r) === key),
  )
    ? moveDisplayTab(s, key, id, before)
    : null;
}

/**
 * ワークスペースの中のタブ（key は refKey）を、サイドバーに出ている並び visible の 1 つ下（dir が "down"）・上（"up"）の隣と入れ替える
 * （コマンド tab.move）。出ていないタブは飛び越える。端では回らず、動かさない（動かさなかったときは null）。
 */
export function moveTabStep(
  s: GwsState,
  id: string,
  key: string,
  dir: "up" | "down",
  visible?: readonly TabRef[],
): GwsState | null {
  const g = s.list.find((x) => x.id === id);
  if (!g) return null;
  const list = displayTabs(g, visible);
  const i = list.findIndex((d) => d.refs.some((r) => refKey(r) === key));
  if (i < 0) return null;
  const nb = list[dir === "down" ? i + 1 : i - 1];
  if (!nb) return null;
  if (dir === "up") return moveTabBefore(s, id, key, nb.key);
  // 下へは、隣の Tab のすぐ後ろ（記録の並びで、隣の次の Tab の前）へ
  const all = displayTabs(g);
  const k = all.findIndex((d) => d.refs.some((r) => refKey(r) === nb.key));
  return moveTabBefore(s, id, key, all[k + 1]?.key ?? null);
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
  return settle(
    s,
    update(s, gid, (x) => {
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
  return settle(
    s,
    update(s, gid, (x) =>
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

function sameList(a: readonly Gws[], b: readonly Gws[]): boolean {
  return a.length === b.length && a.every((g, i) => g === b[i]);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { paneKey } = await import("./mixed.ts");
  const { browserKey } = await import("./refs.ts");

  const term = (ws: string): TabRef => ({
    kind: "term",
    target: "local",
    ws,
    title: "",
  });
  const page = (id: string) => ({ kind: "browser", id }) as const;
  const key = (ws: string) => termKey("local", ws);

  /** g1：ターミナルの a・b と、ブラウザの p。a と p を 1 つの Tab に並べ、最後に使ったのは a。g2：ターミナルの c。 */
  function start(): GwsState {
    const g1: Gws = {
      id: "g1",
      name: "",
      num: 1,
      tabs: [term("a"), page("p"), term("b")],
      mixed: [
        {
          id: "m1",
          tree: {
            dir: "right",
            ratio: 0.5,
            a: { pane: paneKey("local", "a", "1") },
            b: { pane: browserKey("p") },
          },
        },
      ],
      term: { target: "local", ws: "a" },
    };
    const g2: Gws = {
      id: "g2",
      name: "",
      num: 2,
      tabs: [term("c")],
      term: { target: "local", ws: "c" },
    };
    return { list: [g1, g2] };
  }

  /** どのワークスペースの組も term も、その中身だけを指しているか */
  function assertConsistent(s: GwsState): void {
    expect(settle(s, s)).toBe(s);
  }

  describe("中身の並びを変えると、組と、最後に使ったターミナルのタブも合う", () => {
    it("ターミナルのタブを外す：組は無くなり、隣のターミナルのタブが最後に使ったものになる", () => {
      const s = dropTab(start(), key("a"));
      expect(s.list[0].mixed).toBeUndefined();
      expect(s.list[0].term).toStrictEqual({ target: "local", ws: "b" });
      assertConsistent(s);
    });

    it("ページのタブを外す：組は無くなり、最後に使ったターミナルのタブは変わらない", () => {
      const s = dropTab(start(), browserKey("p"));
      expect(s.list[0].mixed).toBeUndefined();
      expect(s.list[0].term).toStrictEqual({ target: "local", ws: "a" });
      assertConsistent(s);
    });

    it("別のワークスペースへ移す：組ごと移り、移動元の最後に使ったターミナルのタブは隣になる", () => {
      const s = moveTabTo(start(), key("a"), "g2", null)!;
      expect(s.list[0].mixed).toBeUndefined();
      expect(s.list[1].mixed?.[0].id).toBe("m1");
      expect(s.list[0].term).toStrictEqual({ target: "local", ws: "b" });
      expect(s.list[1].term).toStrictEqual({ target: "local", ws: "c" });
      assertConsistent(s);
    });

    it("ほかのワークスペースに入っていたターミナルのタブを足す：元のワークスペースの組と最後に使ったものも合う", () => {
      const s = addTerm(start(), "g2", "local", "a");
      expect(s.list[0].mixed).toBeUndefined();
      expect(s.list[0].term).toStrictEqual({ target: "local", ws: "b" });
      expect(s.list[1].term).toStrictEqual({ target: "local", ws: "a" });
      assertConsistent(s);
    });

    it("マシンの一覧から消える：組も最後に使ったものも合う", () => {
      const { state } = reconcile(start(), {
        lists: { local: ["b", "c"].map((id) => ({ id, title: "" })) },
      });
      expect(state.list[0].mixed).toBeUndefined();
      expect(state.list[0].term).toStrictEqual({ target: "local", ws: "b" });
      assertConsistent(state);
    });

    it("変えることが無ければ、同じ記録を返す", () => {
      const s = start();
      expect(settle(s, s)).toBe(s);
      expect(dropTab(s, key("none"))).toBe(s);
      expect(addPage(s, "g2", page("p"))).toBe(s); // もうどこかにある
    });
  });
}

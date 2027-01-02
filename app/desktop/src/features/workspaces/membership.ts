// どの中身（ターミナルのタブ・ブラウザ・DB・空のタブ）が、どのワークスペースの、どの Tab の、どの場所に属するかを変える決まり。
// 足す・外す・移す・並べる・組から出す、の全部がここにある。マシンの一覧に合わせるのは reconcile.ts。
//
// ワークスペースの記録（Gws）には、中身の並び（tabs）から決まるものが 2 つ付いている：1 つの Tab に並べた組（mixed）と、最後に使った
// ターミナルのタブ（term）。中身の並びを変えたら、必ず settle がこの 2 つを合わせるので、呼ぶ側（閉じる・移す・並べる操作）は、
// 組や term のことを知らなくてよい。
//
// 組の木の形と、画面に出る Tab の読み方は mixed.ts、ワークスペースそのもの（作る・名前・順）は model.ts。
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
import { termAfter } from "./after_close.ts";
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
 * 下の操作はどれもこれを通して返す。記録を持つ側（controller.ts・detached_tab_screen.ts の setGws）も、書き換えるたびに通す。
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
 * after_close.ts の termAfter）。ターミナルのタブがもう無ければ term を消す。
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
function moveTabBefore(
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

/** 同じワークスペースの並びか（中身まで見ず、同じ記録かだけを見る）。 */
export function sameList(a: readonly Gws[], b: readonly Gws[]): boolean {
  return a.length === b.length && a.every((g, i) => g === b[i]);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { paneKey } = await import("./mixed.ts");
  const { down, gwsOf, key, order, right, tab, workspaces } =
    await import("../../../tests/support/workspaces.ts");

  /** ターミナルのタブ dev の ws の、Pane のキー */
  const p = (id: string, ws = "w1") => paneKey("dev", ws, id);
  const B = key("page:b");
  const D = key("db:d");

  /** g1 は dev の w1（Pane は t1 と t2）・ページ b・DB d・dev の w2、g2 は dev の w3。最後に使ったのは、それぞれ最初のもの。 */
  const plain = () =>
    workspaces({
      g1: ["dev:w1", "page:b", "db:d", "dev:w2"],
      g2: ["dev:w3"],
    });
  const TREE = right(p("t1"), down(p("t2"), right(B, D)));
  /** plain の、w1 と b と d を、1 つの Tab に並べたもの */
  const mixed = () =>
    workspaces(
      { g1: ["dev:w1", "page:b", "db:d", "dev:w2"], g2: ["dev:w3"] },
      { g1: { mixed: [{ id: "m1", tree: TREE }] } },
    );
  const termOf = (s: GwsState, id: string) => gwsOf(s, id).term?.ws;
  const treesOf = (s: GwsState, id: string) =>
    gwsOf(s, id).mixed?.map((m) => m.tree);

  /** ワークスペースごとの、Tab の並び（1 つの Tab の中身は + でつなぐ） */
  const tabsOf = (s: GwsState) =>
    s.list.map((g) =>
      displayTabs(g)
        .map((d) => d.refs.map((r) => (isTerm(r) ? r.ws : r.id)).join("+"))
        .join(" "),
    );

  describe("足す・外す", () => {
    it("ページのタブは、ワークスペースの一番後ろに足す。もうどこかにあれば足さない", () => {
      const s = addPage(plain(), "g2", tab("page:t1"));
      expect(tabsOf(s)).toStrictEqual(["w1 b d w2", "w3 t1"]);
      expect(addPage(s, "g1", tab("page:t1"))).toBe(s);
    });

    it("ターミナルのタブは、足すと最後に使ったものになる。activate が false なら、ほかにターミナルのタブがあるうちは変えない（kisui pane open）", () => {
      const s = addTerm(plain(), "g2", "b", "w9", "新");
      expect(gwsOf(s, "g2").tabs[1]).toStrictEqual({
        ...tab("b:w9"),
        title: "新",
      });
      expect(termOf(s, "g2")).toBe("w9");
      expect(addTerm(s, "g2", "b", "w9")).toBe(s);
      expect(addTerm(s, "nope", "b", "w8")).toBe(s);

      const quiet = (to: string[]) =>
        termOf(addTerm(workspaces({ g: to }), "g", "b", "w9", "", false), "g");
      expect(quiet(["a:w1"])).toBe("w1");
      expect(quiet([])).toBe("w9");
    });

    it("作った直後に、整理がそのタブのために作ったワークスペースに入っていたら、名前ごとそこから移し、空になったものは外す。人の空のワークスペースは残す（#307）", () => {
      const s = addTerm(
        workspaces(
          { g1: ["a:w1"], g2: [], g3: ["b:w9"] },
          { g3: { tabs: [{ ...tab("b:w9"), title: "新" }] } },
        ),
        "g1",
        "b",
        "w9",
      );
      expect(order(s)).toStrictEqual(["g1 a:w1 b:w9", "g2"]);
      expect(gwsOf(s, "g1").tabs[1]).toMatchObject({ title: "新" });
    });

    it("最後のタブを外しても、ワークスペースは空のまま残る（#307）。無いタブなら、同じ記録", () => {
      const s = dropTab(plain(), key("dev:w3"));
      expect(order(s)[1]).toBe("g2");
      expect(gwsOf(s, "g2")).toStrictEqual(
        workspaces({ g1: [], g2: [] }).list[1],
      );
      expect(dropTab(s, key("dev:w3"))).toBe(s);
    });
  });

  describe("中身の並びを変えると、最後に使ったターミナルのタブ（term）も合う", () => {
    const tabs = ["a:w1", "b:w2", "page:t1", "a:w4"];
    const from = (ws: string) =>
      workspaces(
        { g1: tabs, g2: ["a:w3"] },
        { g1: { term: { target: ws === "w2" ? "b" : "a", ws } } },
      );

    it.each([
      // 最後に使ったもの・外すもの・次に最後に使ったものになるもの
      ["w2", "b:w2", "w4"],
      ["w4", "a:w4", "w2"],
      ["w2", "a:w1", "w2"],
      ["w2", "page:t1", "w2"],
    ])("%s を最後に使い、%s を外す・移すと、%s", (last, gone, want) => {
      expect(termOf(dropTab(from(last), key(gone)), "g1")).toBe(want);
      const moved = moveTabTo(from(last), key(gone), "g2", null)!;
      expect(termOf(moved, "g1")).toBe(want);
      expect(termOf(moved, "g2")).toBe("w3");
    });

    it("同じ Tab に別のターミナルのタブがあれば、隣の Tab のものより先", () => {
      const s = workspaces(
        { g: ["dev:w1", "dev:w2", "dev:w3"] },
        { g: { mixed: [{ id: "m", tree: right(p("t1"), p("t1", "w3")) }] } },
      );
      expect(termOf(dropTab(s, key("dev:w1")), "g")).toBe("w3");
    });

    it("ほかのワークスペースにあったターミナルのタブを足すと、元のワークスペースのものも合う", () => {
      const s = addTerm(from("w2"), "g2", "b", "w2");
      expect(termOf(s, "g1")).toBe("w4");
      expect(termOf(s, "g2")).toBe("w2");
    });
  });

  describe("空のタブを、作ったタブに替える（fillEmpty）", () => {
    it("空のタブと同じ場所に入り、ターミナルのタブなら最後に使ったものになる", () => {
      const s = workspaces({ g1: ["a:w1", "empty:e1", "a:w2", "a:new"] });
      const n = fillEmpty(s, "e1", key("a:new"));
      expect(order(n)).toStrictEqual(["g1 a:w1 a:new a:w2"]);
      expect(termOf(n, "g1")).toBe("new");
    });

    it("空のタブに付けた名前は、ページのタブに引き継ぐ", () => {
      const s = renamePage(
        workspaces({ g1: ["empty:e1", "page:t1"] }),
        key("empty:e1"),
        "調べもの",
      );
      expect(
        gwsOf(fillEmpty(s, "e1", key("page:t1")), "g1").tabs,
      ).toStrictEqual([{ ...tab("page:t1"), name: "調べもの" }]);
    });

    it("作るのを待つ間に、別のワークスペースへ動かしていれば、そこへ入れる。閉じていれば、足した場所のまま", () => {
      const moved = workspaces({ g1: ["a:new"], g2: ["empty:e1", "a:w2"] });
      expect(order(fillEmpty(moved, "e1", key("a:new")))).toStrictEqual([
        "g1",
        "g2 a:new a:w2",
      ]);
      const closed = workspaces({ g1: ["a:new"] });
      expect(fillEmpty(closed, "e1", key("a:new"))).toBe(closed);
    });
  });

  describe("タブを移す（#308）", () => {
    it("別のワークスペースの、before の前へ移す。before が無い・移す先のタブでなければ一番後ろ。タブそのものは、同じものを使う", () => {
      const s = plain();
      const to = (before: string | null) =>
        tabsOf(moveTabTo(s, D, "g2", before)!);
      expect(to(key("dev:w3"))).toStrictEqual(["w1 b w2", "d w3"]);
      expect(to(null)).toStrictEqual(["w1 b w2", "w3 d"]);
      expect(to(key("dev:w1"))).toStrictEqual(["w1 b w2", "w3 d"]);
      expect(gwsOf(moveTabTo(s, D, "g2", null)!, "g2").tabs[1]).toBe(
        gwsOf(s, "g1").tabs[2],
      );
    });

    it("同じワークスペースなら、中での並べ替えになる。moveTabBefore は、別のワークスペースへは移さない", () => {
      const s = plain();
      for (const f of [moveTabTo(s, D, "g1", B), moveTabBefore(s, "g1", D, B)])
        expect(f && tabsOf(f)).toStrictEqual(["w1 d b w2", "w3"]);
      // 落とし先が別のワークスペースのタブなら、一番後ろ
      const z = moveTabBefore(s, "g1", B, key("dev:w3"))!;
      expect(tabsOf(z)).toStrictEqual(["w1 d w2 b", "w3"]);
      expect(z.list[1]).toBe(s.list[1]);
      expect(moveTabBefore(s, "g2", B, null)).toBeNull();
    });

    it("動かない（今の場所・タブか移す先が無い）なら null", () => {
      const s = plain();
      expect(moveTabBefore(s, "g1", B, D)).toBeNull();
      expect(moveTabBefore(s, "g1", key("dev:w2"), null)).toBeNull();
      expect(moveTabTo(s, key("dev:zz"), "g2", null)).toBeNull();
      expect(moveTabTo(s, B, "nope", null)).toBeNull();
    });

    it("1 つ上・下の隣と入れ替える。サイドバーに出ていないタブは飛び越え、端では動かない", () => {
      const s = workspaces({ g1: ["a:w1", "page:gone", "a:w2", "page:t1"] });
      const visible = ["a:w1", "a:w2", "page:t1"].map((x) => tab(x));
      const step = (x: string, dir: "up" | "down", v?: TabRef[]) => {
        const n = moveTabStep(s, "g1", key(x), dir, v);
        return n && order(n)[0];
      };
      expect(step("a:w1", "down")).toBe("g1 page:gone a:w1 a:w2 page:t1");
      expect(step("a:w1", "down", visible)).toBe(
        "g1 page:gone a:w2 a:w1 page:t1",
      );
      expect(step("page:t1", "up", visible)).toBe(
        "g1 a:w1 page:gone page:t1 a:w2",
      );
      expect(step("page:t1", "down", visible)).toBeNull();
      expect(step("a:w1", "up")).toBeNull();
      expect(step("a:none", "up")).toBeNull();
      expect(moveTabStep(s, "nope", key("a:w1"), "up")).toBeNull();
    });

    it("並べた Tab は、中身ごと 1 つの Tab として動く。ふつうの Tab は、その間に入らない", () => {
      const s = mixed();
      expect(tabsOf(moveTabStep(s, "g1", B, "down")!)[0]).toBe("w2 w1+b+d");
      expect(tabsOf(moveTabBefore(s, "g1", key("dev:w2"), D)!)[0]).toBe(
        "w2 w1+b+d",
      );
      // 自分の中へは動かない
      expect(moveTabBefore(s, "g1", key("dev:w1"), D)).toBeNull();
      const z = moveTabTo(s, D, "g2", null)!;
      expect(tabsOf(z)).toStrictEqual(["w2", "w3 w1+b+d"]);
      expect(treesOf(z, "g1")).toBeUndefined();
      expect(treesOf(z, "g2")).toStrictEqual([TREE]);
    });
  });

  describe("1 つの Tab に並べる・出す", () => {
    it("Pane の隣に、別の Tab の中身を並べる。並びでは、相手の Tab のすぐ後ろへ動く", () => {
      const beside = joinTab(
        plain(),
        "g1",
        { leaf: p("t2"), plain: right(p("t1"), p("t2")), dir: "down" },
        { pane: B },
        "m1",
      );
      const s = joinTab(
        beside,
        "g1",
        { leaf: B, plain: { pane: B }, dir: "right" },
        { pane: D },
      );
      expect(s).toStrictEqual(mixed());

      const far = joinTab(
        plain(),
        "g1",
        { leaf: B, plain: { pane: B }, dir: "left" },
        { pane: p("t1", "w2") },
      );
      expect(tabsOf(far)[0]).toBe("w1 b+w2 d");
      expect(treesOf(far, "g1")).toStrictEqual([right(p("t1", "w2"), B)]);
    });

    it("ほかの組にあった中身は、そこから外れる。残りが 1 つなら、その組は無くなる", () => {
      const s = joinTab(
        mixed(),
        "g1",
        {
          leaf: p("t1", "w2"),
          plain: { pane: p("t1", "w2") },
          dir: "right",
        },
        { pane: D },
      );
      expect(tabsOf(s)[0]).toBe("w1+b w2+d");
      const t = joinTab(
        s,
        "g1",
        { leaf: D, plain: { pane: D }, dir: "right" },
        { pane: B },
      );
      expect(tabsOf(t)[0]).toBe("w1 w2+d+b");
      expect(treesOf(t, "g1")?.length).toBe(1);
    });

    it("同じ Tab にもうある中身・無い葉・無い中身・無いワークスペースなら、変えない", () => {
      const s = mixed();
      const at = {
        leaf: p("t1"),
        plain: { pane: p("t1") },
        dir: "right" as const,
      };
      const W2 = { pane: key("dev:w2") };
      expect(joinTab(s, "g1", at, { pane: D })).toBe(s);
      expect(joinTab(s, "g1", { ...at, leaf: p("t9") }, W2)).toBe(s);
      expect(joinTab(s, "g1", at, { pane: key("page:none") })).toBe(s);
      expect(joinTab(s, "g9", at, W2)).toBe(s);
    });

    it("組から出した中身は、元の Tab のすぐ後ろの Tab になる。残りが 1 つになれば、ふつうの Tab に戻る", () => {
      const s = leaveTab(mixed(), "g1", B);
      expect(tabsOf(s)[0]).toBe("w1+d b w2");
      expect(treesOf(s, "g1")).toStrictEqual([
        right(p("t1"), down(p("t2"), D)),
      ]);
      const t = leaveTab(s, "g1", D);
      expect(tabsOf(t)[0]).toBe("w1 d b w2");
      expect(treesOf(t, "g1")).toBeUndefined();
      expect(leaveTab(t, "g1", D)).toBe(t);
    });

    it("閉じた中身の Pane は組から外れ、残りが 1 つになった組は無くなる。合っている記録は、そのまま", () => {
      const s = dropTab(mixed(), B);
      expect(treesOf(s, "g1")).toStrictEqual([
        right(p("t1"), down(p("t2"), D)),
      ]);
      const t = dropTab(s, key("dev:w1"));
      expect(treesOf(t, "g1")).toBeUndefined();
      expect(settle(t, t)).toBe(t);
      const same = mixed();
      expect(settle(same, same)).toBe(same);
    });
  });
}

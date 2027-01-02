// 今出している Tab の Pane（#753）。Tab に何が並んでいるか・どの Pane にキーを向けているかを、種類によらない 1 つの形にして、
// 画面（ContentArea）・ペインのコマンド・ペインの Dialog・リサイズモード・`kisui pane` に渡す。
//
// - Pane は、Window の中で重ならないキー（mixed.ts の葉）で指す。
// - 種類やマシンの違う Pane を並べた Tab（mixed.ts の組）の並びは、ワークスペースの記録（Gws.mixed）の木を、ここで書き換える。
//   ターミナルのタブ 1 つだけの Tab の並びは、今までどおり TermGroup（terminal/group.ts）に頼む。
// - キーを向けている Pane は、今までの記録から決まる：ページのタブを出していれば（shownPages.ts）そのページ、そうでなければ
//   最後に使ったターミナルのタブ（Gws.term）の、フォーカスしている Pane。
//
// 画面にも Tauri にも触らない。
import {
  batch,
  createEffect,
  createMemo,
  createSignal,
  untrack,
} from "solid-js";

import type {
  PaneLayout,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { PageTab } from "../apps/pageTabs.ts";
import type { PaneClosed, TermGroup } from "../serve-panes/group.ts";
import {
  paneCells,
  type PaneCell,
  type PaneMapPort,
} from "../serve-panes/paneMap.ts";
import {
  fitFloat,
  FLOAT_RECT,
  fromFloat,
  nudgeFloat,
  wholeBorder,
} from "../../panes/float.ts";
import {
  borderToward,
  layoutBars,
  limitedRatio,
  SPLIT_KEY_STEP,
  withRatio,
  type Bar,
} from "../../panes/border.ts";
import {
  besidePanes,
  keepPanes,
  layoutPanes,
  layoutRects,
  neighbor,
  renamePanes,
  swapPanes,
  type Direction,
  type Rect,
  type SplitDir,
} from "../../panes/tree.ts";
import type { Workspaces } from "./controller.ts";
import type { ShownPages } from "./shownPages.ts";
import {
  displayTabOf,
  leafRef,
  mixedOf,
  paneKey,
  paneOfKey,
  setMixedTree,
  type DisplayTab,
} from "./mixed.ts";
import {
  gwsOfTerm,
  refKey,
  termKey,
  type Gws,
  type PageRef,
  type TabRef,
} from "./model.ts";

/** Pane border を続けて動かす間に、記録に書く間隔（ミリ秒）。動かしている割合は、木に重ねてすぐ画面に出す。 */
const SETTLE_MS = 50;

/** 今出している Tab。 */
export interface ShownTab extends DisplayTab {
  /** 並べて出す Pane の分割の木（葉は Pane のキー。浮かせた Pane は入らない）。出せる Pane が無ければ（マシンにつながっていない）undefined */
  tree: PaneLayout | undefined;
  /** 浮かせた Pane も元の場所に入れた木。浮かせていなければ tree と同じ */
  whole: PaneLayout | undefined;
  /** この Tab の、浮かせた Pane。無い間と、1 つの Pane だけを出している間は undefined */
  float: FloatingPane | undefined;
  /** キーを向けている Pane のキー */
  active: string | undefined;
  /** キーを向けている Pane だけを出しているか */
  zoomed: boolean;
}

/** 浮かせた Pane（Floating Pane）。Window の中で、いつも 1 つまで。 */
export interface FloatingPane {
  leaf: string;
  /** 並びの大きさに対する割合 */
  rect: Rect;
  /** 右端に隠しているか */
  hidden: boolean;
}

/** createTabPanes が返す持ち物。 */
export type TabPanes = ReturnType<typeof createTabPanes>;

/** 今出している Tab の Pane の持ち物を作る。 */
export function createTabPanes(deps: {
  workspaces: Pick<
    Workspaces,
    "gws" | "setGws" | "currentGws" | "enter" | "showChosen"
  >;
  pageTabs: { list(): readonly Pick<PageTab, "id" | "title">[] };
  /** ワークスペースごとに出しているページのタブ */
  shownPages: Pick<ShownPages, "hasBrowser" | "keyOf">;
  /** ターミナルのタブの Pane の並び（つながっていなければ undefined） */
  groupOf: (target: string, ws: WorkspaceId) => TermGroup | undefined;
  /** ターミナルのタブ 1 つだけの Tab で、フォーカスしている Pane だけを出しているか・出す */
  termZoom: {
    zoomed: (target: string, ws: WorkspaceId) => boolean;
    can: (target: string, ws: WorkspaceId) => boolean;
    set: (target: string, ws: WorkspaceId, on: boolean) => void;
  };
  /** ターミナルのタブの Pane を分けて、ターミナルを足す（terminal/controller.ts の splitPane） */
  splitTerminal: (
    at: { target: string; ws: WorkspaceId; pane: string },
    dir: SplitDir,
    opts?: { proxy?: boolean },
  ) => Promise<string | undefined>;
  /** Detached Window に出している中身か。その Tab では、Pane を浮かせない */
  detached: (ref: TabRef) => boolean;
  /** マシンの名前 */
  labelOf: (target: string) => string;
  /** Tab に置いた App（key は refKey）が知らせた名前。無ければ空 */
  appTitleOf: (key: string) => string;
  /** ページのタブ（ブラウザ・DB・空のタブ）を閉じる */
  closePage: (ref: PageRef) => void;
  /** キーを向けている Pane にキーを向ける */
  focusTerminal: () => void;
}) {
  const { gws, setGws, currentGws, enter, showChosen } = deps.workspaces;
  const { shownPages } = deps;
  const { hasBrowser } = shownPages;

  // ---- 動かしている Pane border（組の id と、Pane border の key → 割合）----
  const [moving, setMoving] = createSignal<{
    id: string;
    ratios: ReadonlyMap<string, number>;
  }>();
  let settle: ReturnType<typeof setTimeout> | undefined;
  const applyRatios = (tree: PaneLayout, ratios: ReadonlyMap<string, number>) =>
    [...ratios].reduce((t, [k, r]) => withRatio(t, k, r) ?? t, tree);
  function flushMoving() {
    clearTimeout(settle);
    settle = undefined;
    const m = untrack(moving);
    if (!m) return;
    batch(() => {
      const now = untrack(gws)
        .list.flatMap((g) => g.mixed ?? [])
        .find((x) => x.id === m.id);
      if (now)
        setGws((s) => setMixedTree(s, m.id, applyRatios(now.tree, m.ratios)));
      setMoving(undefined);
    });
  }

  // ---- 組で、キーを向けている Pane だけを出す ----
  const [zoomedTabs, setZoomedTabs] = createSignal<ReadonlySet<string>>(
    new Set(),
  );
  createEffect(() => {
    const alive = new Set(
      gws().list.flatMap((g) => (g.mixed ?? []).map((m) => m.id)),
    );
    setZoomedTabs((was) =>
      [...was].every((id) => alive.has(id))
        ? was
        : new Set([...was].filter((id) => alive.has(id))),
    );
  });
  const zoomMixed = (id: string, on: boolean) =>
    setZoomedTabs((was) => {
      if (was.has(id) === on) return was;
      const next = new Set(was);
      if (on) next.add(id);
      else next.delete(id);
      return next;
    });

  // ---- 浮かせた Pane ----
  // 木は書き換えない（戻すと、元の場所に戻る）。覚えておくのは、この Window が開いている間だけ
  const [floating, setFloating] = createSignal<FloatingPane>();
  /** 最後に浮かせていた場所。次に浮かせるとき、ここに出す */
  let lastRect = FLOAT_RECT;
  /** 中身 refs の Tab を、Detached Window に出しているか（一部だけでも、Tab 全体を出していると扱う） */
  const away = (refs: readonly TabRef[]) => refs.some(deps.detached);
  /** 中身 refs の Tab の木 whole から、浮かせた Pane を外す。Detached Window では並びの元の場所に出るので、外さない */
  function lift(
    refs: readonly TabRef[],
    whole: PaneLayout | undefined,
    zoomed: boolean,
  ): Pick<ShownTab, "tree" | "whole" | "float"> {
    const f = zoomed || away(refs) ? undefined : floating();
    const tree =
      f && layoutPanes(whole).includes(f.leaf)
        ? keepPanes(whole, (l) => l !== f.leaf)
        : undefined;
    return tree
      ? { tree, whole, float: f }
      : { tree: whole, whole, float: undefined };
  }

  // ---- 今出している Tab ----
  /** ターミナルのタブの、Pane のキーの木。 */
  const termTree = (target: string, ws: WorkspaceId) => {
    const l = deps.groupOf(target, ws)?.layout;
    return l && renamePanes(l, (id) => paneKey(target, ws, id));
  };
  /** 中身 ref だけの木（Pane がまだ分からないターミナルのタブは、場所だけの葉 1 つ）。 */
  const treeOf = (ref: TabRef): PaneLayout =>
    (ref.kind === "term" ? termTree(ref.target, ref.ws) : undefined) ?? {
      pane: refKey(ref),
    };
  /** 中身 ref の、キーを向ける Pane のキー。tree はその Tab の木 */
  function activeLeaf(ref: TabRef, tree: PaneLayout | undefined) {
    const key = refKey(ref);
    const leaves = layoutPanes(tree).filter((l) => leafRef(l) === key);
    if (ref.kind !== "term") return leaves[0];
    const id = deps.groupOf(ref.target, ref.ws)?.activeId;
    const leaf = id === undefined ? undefined : paneKey(ref.target, ref.ws, id);
    return leaf !== undefined && leaves.includes(leaf) ? leaf : leaves[0];
  }
  /** ワークスペース g の、中身 key のある Tab。 */
  function tabOf(g: Gws, key: string): ShownTab | undefined {
    const d = displayTabOf(g, key);
    const ref = d?.refs.find((r) => refKey(r) === key);
    if (!d || !ref) return undefined;
    if (!d.mixed) {
      const t = ref.kind === "term" ? ref : undefined;
      const whole = t ? termTree(t.target, t.ws) : treeOf(ref);
      const zoomed = !!t && deps.termZoom.zoomed(t.target, t.ws);
      return {
        ...d,
        ...lift(d.refs, whole, zoomed),
        active: activeLeaf(ref, whole),
        zoomed,
      };
    }
    const now = moving();
    // 出せないページ（内蔵ブラウザを使わないときの、ブラウザのタブ）は、並べない
    const refs = d.refs.filter((r) => r.kind !== "browser" || hasBrowser(r.id));
    const keys = new Set(refs.map(refKey));
    const whole = keepPanes(
      now?.id === d.mixed.id
        ? applyRatios(d.mixed.tree, now.ratios)
        : d.mixed.tree,
      (l) => keys.has(leafRef(l)),
    );
    const zoomed =
      zoomedTabs().has(d.mixed.id) && layoutPanes(whole).length > 1;
    return {
      ...d,
      refs,
      ...lift(d.refs, whole, zoomed),
      active: activeLeaf(ref, whole),
      zoomed,
    };
  }
  /** 今いるワークスペースで出している Tab。Tab が無ければ undefined。 */
  const shown = createMemo((): ShownTab | undefined => {
    const g = currentGws();
    const key = g && shownPages.keyOf(g);
    return g && key !== undefined ? tabOf(g, key) : undefined;
  });

  /** Pane leaf の中身（今出している Tab の）。 */
  const refOf = (leaf: string): TabRef | undefined =>
    shown()?.refs.find((r) => refKey(r) === leafRef(leaf));
  /** Pane leaf がターミナルのタブの Pane なら、その並びと、中での id */
  function inGroup(
    leaf: string,
  ): { group: TermGroup; pane: string } | undefined {
    const p = paneOfKey(leaf);
    const group = p && deps.groupOf(p.target, p.ws);
    return p && group ? { group, pane: p.pane } : undefined;
  }
  const sizeOf = (leaf: string) => {
    const x = inGroup(leaf);
    return x?.group.list.find((l) => l.id === x.pane)?.size;
  };

  /**
   * 今出している Tab の Pane leaf を、キーを向けている Pane にする（画面のキーは動かさない。Pane を押したときは、もうそこにある）。
   * Pane がこの Tab に無ければ false。
   */
  function activate(leaf: string): boolean {
    const g = untrack(currentGws);
    const ref = untrack(() => refOf(leaf));
    if (!g || !ref) return false;
    // 今の Pane にキーが向き直しただけなら、人が選んだことにはしない（返事を待っている移動を続ける）
    const at = untrack(() => inGroup(leaf));
    const other =
      untrack(() => shownPages.keyOf(g)) !== refKey(ref) ||
      (at && at.group.activeId !== at.pane);
    batch(() => {
      // もう出しているものなら、替えない。起動した直後に仮に出しているワークスペースで、前の起動で出していたページの記録を消してしまう
      // （shownPages.ts の restore）
      if (other) showChosen(g.id, ref);
      if (ref.kind === "term") enter(g.id, { target: ref.target, ws: ref.ws });
    });
    at?.group.activatePane(at.pane);
    return true;
  }

  /** ターミナルのタブ（どのワークスペースのものでも）の入った Tab。無ければ undefined（`kisui pane`） */
  const tabWith = (target: string, ws: WorkspaceId): ShownTab | undefined => {
    const g = gwsOfTerm(gws(), target, ws);
    return g && tabOf(g, termKey(target, ws));
  };

  /**
   * Tab t（省くと、今出している Tab）で、Pane leaf から dir の向きの隣の Pane。浮かせた Pane は、並びの右と下の端の先にあるものとする
   * （隠していても返す）。
   */
  const neighborOf = (
    leaf: string,
    dir: Direction,
    t = shown(),
  ): string | undefined => {
    if (!t?.tree) return undefined;
    const rects = layoutRects(t.tree);
    const f = t.float;
    if (f?.leaf === leaf) return fromFloat(rects, f.rect, dir);
    return (
      neighbor(rects, leaf, dir) ??
      (dir === "right" || dir === "down" ? f?.leaf : undefined)
    );
  };

  /** キーを、dir の向きの隣の Pane へ移す。1 つだけを出している間は、隣が見えないので移らない。 */
  function move(dir: Direction): boolean {
    const t = untrack(shown);
    const to =
      t?.active !== undefined && !t.zoomed
        ? untrack(() => neighborOf(t.active!, dir))
        : undefined;
    if (to === undefined) return false;
    if (t?.float?.hidden && to === t.float.leaf) return false;
    if (!activate(to)) return false;
    deps.focusTerminal();
    return true;
  }

  /** Pane leaf にキーを向ける。隠している Pane なら、先に全部の Pane を戻す。Pane が無ければ false。 */
  function focusPane(leaf: string): boolean {
    const t = untrack(shown);
    if (t && t.active !== leaf) setZoom(false);
    if (!activate(leaf)) return false;
    deps.focusTerminal();
    return true;
  }

  /** Tab t（省くと、今出している Tab）の Pane leaf（省くと、キーを向けている Pane）を、dir の向きの隣の Pane と入れ替える。隣が無ければ false。 */
  function swap(
    dir: Direction,
    leaf?: string,
    t: ShownTab | undefined = untrack(shown),
  ): boolean {
    leaf ??= t?.active;
    if (!t || leaf === undefined) return false;
    if (!t.mixed && !t.float) {
      const x = inGroup(leaf);
      return x ? x.group.swap(dir, x.pane) : false;
    }
    const from = leaf;
    const to = untrack(() => neighborOf(from, dir, t));
    // 浮かせた Pane は並びに無いので、入れ替えない
    if (to === undefined || t.float?.leaf === from || t.float?.leaf === to)
      return false;
    if (!t.mixed) {
      const [x, y] = [inGroup(from), inGroup(to)];
      return x && y ? x.group.swapWith(x.pane, y.pane) : false;
    }
    flushMoving();
    const { id } = t.mixed;
    setGws((s) => {
      const m = s.list.flatMap((g) => g.mixed ?? []).find((x) => x.id === id);
      const next = m && swapPanes(m.tree, from, to);
      return next ? setMixedTree(s, id, next) : s;
    });
    return true;
  }

  /** 動かせる Pane border（1 つだけを出している間は無い）。 */
  const bars = (): Bar[] => {
    const t = shown();
    return !t || t.zoomed ? [] : layoutBars(t.tree);
  };

  /** key の Pane border を割合 ratio に動かす（両側が小さくなりすぎない範囲に収める）。動かせなければ false。 */
  function setBorder(
    key: string,
    ratio: number,
    t: ShownTab | undefined = untrack(shown),
  ): boolean {
    if (!t?.tree) return false;
    if (!t.mixed && !t.float) {
      const x = inGroup(key);
      return x ? x.group.setBorder(x.pane, ratio) : false;
    }
    const r = limitedRatio(t.tree, key, ratio, sizeOf);
    if (r === undefined) return false;
    if (t.float) {
      const at = wholeBorder(t.whole, t.float.leaf, key);
      if (at === undefined) return false;
      key = at;
    }
    if (!t.mixed) {
      const x = inGroup(key);
      return x ? x.group.setBorder(x.pane, r) : false;
    }
    const { id } = t.mixed;
    if (untrack(moving)?.id !== id) flushMoving();
    setMoving((was) => ({
      id,
      ratios: new Map([...(was?.id === id ? was.ratios : []), [key, r]]),
    }));
    settle ??= setTimeout(flushMoving, SETTLE_MS);
    return true;
  }

  /** Pane leaf の、dir の向きに面した Pane border を、その向きへ steps 回分動かす（リサイズモード・`kisui pane resize`）。浮かせた Pane は、右下の角を動かす。動かせなければ（右端に隠している間も）false。 */
  function resizeToward(
    leaf: string,
    dir: Direction,
    steps: number,
    t: ShownTab | undefined = untrack(shown),
  ): boolean {
    if (t?.float?.leaf === leaf) {
      const { rect, hidden } = t.float;
      if (hidden) return false;
      const to = nudgeFloat(rect, dir, steps);
      if (to.w === rect.w && to.h === rect.h) return false;
      setFloatRect(to);
      return true;
    }
    if (!t || (!t.mixed && !t.float)) {
      const x = inGroup(leaf);
      return x ? x.group.resizeToward(x.pane, dir, steps) : false;
    }
    const b = borderToward(t.tree, leaf, dir);
    const cur = b && layoutBars(t.tree).find((x) => x.key === b.key)?.ratio;
    if (!b || cur === undefined) return false;
    const next = limitedRatio(
      t.tree,
      b.key,
      cur + b.sign * steps * SPLIT_KEY_STEP,
      sizeOf,
    );
    return next !== undefined && next !== cur && setBorder(b.key, next, t);
  }

  /** 1 つの Pane だけを出せるか（Pane が 2 つ以上あるか）。 */
  const canZoom = (): boolean => {
    const t = shown();
    const [ref] = t?.refs ?? [];
    if (!t || !ref) return false;
    if (t.mixed) return layoutPanes(t.whole).length > 1;
    return ref.kind === "term" && deps.termZoom.can(ref.target, ref.ws);
  };
  /** キーを向けている Pane だけを出す・全部を戻す。 */
  function setZoom(on: boolean | "toggle" = "toggle") {
    const t = untrack(shown);
    if (!t || !untrack(canZoom)) return;
    const want = on === "toggle" ? !t.zoomed : on;
    if (want === t.zoomed) return;
    const [ref] = t.refs;
    if (t.mixed) {
      zoomMixed(t.mixed.id, want);
      deps.focusTerminal();
    } else if (ref.kind === "term") deps.termZoom.set(ref.target, ref.ws, want);
  }

  /** 浮かせた Pane を隠したら、キーを戻す Pane（最後にキーを向けていた、浮いていないもの） */
  let back: string | undefined;
  createEffect(() => {
    const t = shown();
    if (t?.active !== floating()?.leaf) back = t?.active;
  });
  // 隠した Pane にキーが向いたら（ペインの Dialog で選んだ・ほかの Pane が無くなった）、出す
  createEffect(() => {
    const f = shown()?.float;
    if (f?.hidden && shown()?.active === f.leaf)
      setFloating({ ...f, hidden: false });
  });
  // 浮かせた Pane が閉じた・自分だけの Tab に出たら、忘れる。つながっていない間は、まだ分からないので待つ
  createEffect(() => {
    const f = floating();
    if (!f) return;
    const key = leafRef(f.leaf);
    const g = gws().list.find((x) => x.tabs.some((r) => refKey(r) === key));
    const whole = g && tabOf(g, key)?.whole;
    const ref = g?.tabs.find((r) => refKey(r) === key);
    const waiting = ref?.kind === "term" && !deps.groupOf(ref.target, ref.ws);
    const leaves = layoutPanes(whole);
    if (!g || (!waiting && !(leaves.includes(f.leaf) && leaves.length > 1)))
      setFloating(undefined);
  });

  /** 浮かせた Pane の場所と大きさを変える（並びからはみ出さないように収める）。 */
  function setFloatRect(rect: Rect) {
    lastRect = fitFloat(rect);
    setFloating((f) => f && { ...f, rect: lastRect });
  }

  /**
   * Pane leaf を浮かせてキーを向ける。もう浮いていれば、元の場所に戻す。前に浮かせていた Pane は、元の場所に戻る。
   * Tab に Pane が 1 つしか無いか、Detached Window に出していれば false。
   */
  function floatPane(leaf: string): boolean {
    const t = untrack(shown);
    const leaves = layoutPanes(t?.whole);
    if (!t || away(t.refs)) return false;
    if (!leaves.includes(leaf) || leaves.length < 2) return false;
    batch(() => {
      if (t.float?.leaf === leaf) setFloating(undefined);
      else {
        setZoom(false);
        setFloating({ leaf, rect: lastRect, hidden: false });
      }
      activate(leaf);
    });
    return true;
  }

  /**
   * 浮かせた Pane を右端に隠し、その前にキーを向けていた Pane に戻す。隠していれば、出してキーを向ける。
   * 今出している Tab に、浮かせた Pane が無ければ false。
   */
  function toggleFloat(): boolean {
    const f = untrack(floating);
    const t = untrack(shown);
    const leaves = layoutPanes(t?.whole);
    if (!f || !t || away(t.refs) || !leaves.includes(f.leaf)) return false;
    if (t.zoomed || f.hidden) {
      setZoom(false);
      batch(() => {
        setFloating({ ...f, hidden: false });
        activate(f.leaf);
      });
    } else {
      const near = besidePanes(t.whole, f.leaf)?.panes[0];
      const to =
        t.active !== f.leaf
          ? undefined
          : back !== undefined && back !== f.leaf && leaves.includes(back)
            ? back
            : near;
      batch(() => {
        if (to !== undefined) activate(to);
        setFloating({ ...f, hidden: true });
      });
    }
    deps.focusTerminal();
    return true;
  }

  /**
   * Pane leaf（省くと、キーを向けている Pane）を dir に分けてターミナルを足し、キーを向ける。足せたら、足した Pane のキー。
   * 足せなければ（小さすぎる・つながっていない・ターミナルの Pane でない）undefined。proxy なら、通信をプロキシに通すターミナルにする。
   */
  async function split(
    dir: SplitDir,
    leaf = untrack(shown)?.active,
    opts?: { proxy?: boolean },
  ): Promise<string | undefined> {
    const p = leaf === undefined ? undefined : paneOfKey(leaf);
    if (leaf === undefined || !p || !activate(leaf)) return undefined;
    const added = await deps.splitTerminal(p, dir, opts);
    return added === undefined ? undefined : paneKey(p.target, p.ws, added);
  }

  /**
   * Pane leaf（省くと、キーを向けている Pane）を閉じる。ターミナルはシェルを終わらせ、ページはそのタブを閉じる。Pane が無ければ false。
   * App の Pane を閉じてよいか確かめているなら、そこにキーを向けて "asked"（PaneClosed）。
   */
  function close(leaf = untrack(shown)?.active): PaneClosed {
    const ref = leaf === undefined ? undefined : untrack(() => refOf(leaf));
    if (leaf === undefined || !ref) return false;
    if (ref.kind !== "term") {
      deps.closePage(ref);
      return true;
    }
    const x = inGroup(leaf);
    const closed = x ? x.group.closePane(x.pane) : false;
    if (closed === "asked") focusPane(leaf);
    return closed;
  }

  /** ペインの Dialog に出す、今出している Tab の Pane の地図。 */
  const cells = (): PaneCell[] => {
    const t = shown();
    // 空のタブには、まだ Pane が無い
    if (!t?.tree || t.refs[0]?.kind === "empty") return [];
    const rects = layoutRects(t.tree);
    const f = t.float;
    if (f) rects.set(f.leaf, f.rect);
    const known = new Map(
      t.refs.flatMap(
        (
          r,
        ): [
          string,
          Pick<PaneCell, "kind" | "app" | "title" | "file" | "machine">,
        ][] => {
          if (r.kind === "empty") return [];
          if (r.kind === "term")
            return paneCells(deps.groupOf(r.target, r.ws), false).map((c) => [
              paneKey(r.target, r.ws, c.id),
              {
                kind: c.kind,
                app: c.app,
                title: c.title,
                file: c.file,
                machine: deps.labelOf(r.target),
              },
            ]);
          const title =
            r.name ??
            (r.kind === "db"
              ? deps.appTitleOf(refKey(r))
              : deps.pageTabs.list().find((b) => b.id === r.id)?.title);
          return [
            [
              refKey(r),
              {
                kind: r.kind,
                title: title || undefined,
                ...(r.kind === "db" ? { machine: deps.labelOf(r.target) } : {}),
              },
            ],
          ];
        },
      ),
    );
    return [...rects].map(([id, rect]) => ({
      id,
      ...(known.get(id) ?? { kind: "terminal" as const }),
      rect,
      active: id === t.active,
      hidden: (t.zoomed && id !== t.active) || (id === f?.leaf && f.hidden),
      ...(id === f?.leaf ? { floating: true } : {}),
    }));
  };

  return {
    shown,
    tabWith,
    /** 中身 ref だけの木（組を作るとき、並べる木に使う） */
    treeOf,
    activate,
    neighborOf,
    move,
    focusPane,
    swap,
    bars,
    setBorder,
    resizeToward,
    canZoom,
    setZoom,
    split,
    close,
    floatPane,
    toggleFloat,
    setFloatRect,
    cells,
    /** ターミナルのタブが組に入っていれば、その組で 1 つの Pane だけを出しているか・出す（`kisui pane zoom` など）。組でなければ undefined */
    mixedZoom: (
      target: string,
      ws: WorkspaceId,
    ): { on: boolean; set(on: boolean): void } | undefined => {
      const key = termKey(target, ws);
      const m = gws().list.flatMap((g) => mixedOf(g, key) ?? [])[0];
      return m
        ? { on: zoomedTabs().has(m.id), set: (on) => void zoomMixed(m.id, on) }
        : undefined;
    },
  };
}

/** 今出している Tab の Pane の操作を、ペインの Dialog（desktop/src/views/modules/panes-dialog/PanesDialog.tsx）に渡す形にしたもの。 */
export function paneMapOf(t: TabPanes): Omit<PaneMapPort, "beside"> {
  return {
    panes: t.cells,
    paneNeighbor: t.neighborOf,
    splitPane: (dir, id) => t.split(dir, id),
    swapPane: (id, dir) => t.swap(dir, id),
    closePane: t.close,
    setZoom: () => t.setZoom(),
    canZoom: t.canZoom,
  };
}

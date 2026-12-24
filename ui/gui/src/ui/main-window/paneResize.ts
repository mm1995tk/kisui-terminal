// メインウィンドウの境目の大きさと、サイドバーの開閉（表示用の状態）。値の決まりは panes.ts にあり、ここは画面の要素を読んで動かす。
// - サイドバーの幅・タブの段とファイルツリーの境目・ファイルツリーと CHANGES の境目・ペインどうしの境目を、ドラッグとリサイズモードで動かす。
//   リサイズモードは動かす境目の組で 3 つに分ける（ResizeScope。#706）。
// - サイドバーを開ける・閉じる（リーダーの b）。
// - ファイルツリーのスクロールの位置を、ワークスペースごとに覚えて戻す（覚えるのは features/file-tree/）。
// 変えた値は覚えておき、GUI を起動し直しても残す。
import {
  createEffect,
  createSignal,
  on,
  untrack,
  type Accessor,
} from "solid-js";

import type { KeyValueStore } from "../../features/keyValueStore.ts";
import { borderToward, type Direction } from "#base/panes/tree.ts";
import type { TabPanes } from "../../features/workspaces/tabPanes.ts";
import {
  focusedRow,
  shownIsPage,
  type Row,
  type WorkspaceFocus,
} from "../../features/workspaces/rows.ts";
import type {
  PaneLayout,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { cssHeight, effectiveZoom } from "./cssZoom.ts";
import type { WindowEls } from "./els.ts";
import type { ResizeBarState } from "./resizeBar.ts";
import { paneGap } from "#base/panes/gap.ts";
import { termCellWidth } from "./termCell.ts";
import {
  applyMove,
  changesMax,
  directionOf,
  nextBorder,
  KEY_STEP,
  LIMITS,
  loadSidebarOpen,
  loadSizes,
  resizeAction,
  saveSidebarOpen,
  saveSizes,
  sidebarMax,
  SPLIT_KEY_STEP,
  sizeOf,
  withoutSize,
  withSize,
  type Border,
  type PaneSizes,
} from "./panes.ts";

/** リサイズモードで動かす境目の組（#706）。panes は今のタブのペインどうし、sidebar はサイドバーの幅とタブの段の境目、tree はファイルツリーと CHANGES の境目。 */
export type ResizeScope = "panes" | "sidebar" | "tree";

/** createPaneResize が返す持ち物。 */
export type PaneResize = ReturnType<typeof createPaneResize>;

/** 境目の大きさとサイドバーの開閉の持ち物を作る。覚えておいた値で始め、ドラッグとリサイズモードのキーで動かし、変えるたびに覚える。 */
export function createPaneResize(deps: {
  store: KeyValueStore | undefined;
  /** タブの段の高さの元の上限（設定の [gui.sidebar] tabs-height。サイドバーの高さに対する %）。無ければ 40 */
  tabsHeight: number | undefined;
  els: WindowEls;
  focus: Accessor<WorkspaceFocus | null>;
  /** サイドバーの行（ワークスペースの並び） */
  rows: Accessor<Row[]>;
  /** DB のタブを出しているか（出している間は、サイドバーのファイルツリーの場所に DB の木が出る。#374） */
  dbShown: () => boolean;
  /** 今出している Tab の Pane（どの Pane にキーを向けているか・Pane border を動かす） */
  tabPanes: Pick<TabPanes, "shown" | "bars" | "setBorder" | "resizeToward">;
  /** 右の欄の配置（分けていなければ、隠している間も undefined）。サイドバーの幅の上限で、どのペインにも 20 列残すのに使う */
  termLayout: () => PaneLayout | undefined;
  /** ワークスペースの CHANGES の一覧（出していなければ undefined） */
  changesOf: (target: string, id: WorkspaceId) => unknown;
  /** workspace.step で続けて移っている間か（この間はツリーを出さない） */
  walking: Accessor<boolean>;
  /** フォーカスしているワークスペースのツリーで覚えているスクロールの位置 */
  treeScrollTop: () => number | undefined;
  /** フォーカスしているワークスペースのツリーのスクロールの位置を覚える */
  rememberTreeScroll: (top: number) => void;
  /** 今使っているペインにキーを向ける */
  focusTerminal: () => void;
}) {
  const {
    store,
    els,
    focus,
    rows,
    tabPanes,
    changesOf,
    walking,
    dbShown,
    focusTerminal,
  } = deps;
  /** ペインどうしの Pane border（隠している間は無い） */
  const termBars = tabPanes.bars;
  // ブロックの Pane border の大きさ（panes.ts）。変えたら覚えておき、GUI を起動し直しても残す
  const [sizes, setSizes] = createSignal<PaneSizes>(loadSizes(store));
  function changeSizes(next: PaneSizes) {
    setSizes(next);
    saveSizes(store, next);
  }
  // サイドバーを開けているか（リーダーの b）。閉じるのは b を押したときだけ。覚えておき、GUI を起動し直しても残す
  const [sidebarOpen, setSidebarOpen] = createSignal(loadSidebarOpen(store));
  function changeSidebarOpen(open: boolean) {
    setSidebarOpen(open);
    saveSidebarOpen(store, open);
  }
  /** b：閉じているなら開く。開けているなら閉じる（キーがサイドバーの中にあれば、見えなくなる前にターミナルへ戻す）。 */
  function toggleSidebar() {
    if (sidebarOpen()) {
      if (els.nav?.contains(document.activeElement)) focusTerminal();
      changeSidebarOpen(false);
      return;
    }
    changeSidebarOpen(true);
    // display: none の間にスクロールの位置は 0 に戻るので、今のワークスペースで覚えている位置に戻す
    restoreTreeScroll();
  }
  /** 今のワークスペースのツリーで覚えている位置に、サイドバーのスクロールを戻す（描き直しのあと）。 */
  function restoreTreeScroll() {
    const top = deps.treeScrollTop();
    if (top !== undefined) restoreScrollTo(top);
  }
  /** ファイルツリーのスクロールの位置を top に戻す（描き直しのあと）。 */
  function restoreScrollTo(top: number) {
    requestAnimationFrame(() => {
      const el = treeScroller();
      if (el) el.scrollTop = top;
    });
  }
  // リサイズモード（#706）。どの境目を動かすかで 3 つに分ける。null は入っていない。
  // - panes：今のタブのペインどうしの境目（Terminal tab の Dialog の r・Cmd+R / Ctrl+Shift+R）。サイドバーには触らない
  // - sidebar：サイドバーの幅（h l）と、タブの段とその下の欄の境目（j k）（リーダーの B）
  // - tree：ファイルツリーと CHANGES の境目（j k）（ファイルツリー・CHANGES のエリアキー S）
  // 入っている間、キーは GUI が受け、下に Resize bar を出す
  const [resizeScope, setResizeScope] = createSignal<ResizeScope | null>(null);
  const resizeMode = () => resizeScope() !== null;
  // リサイズモードで動かす Pane border（光らせる）。ドラッグ中の Pane border も光る
  const [dragging, setDragging] = createSignal<Border | null>(null);
  // panes で、Tab で選んだペインどうしの境目（base/panes/tree.ts の key）
  const [resizeSel, setResizeSel] = createSignal<string | null>(null);
  // panes で、Tab で境目を選ぶまでの間（入るたびにここから始める）は、h・j・k・l がフォーカスしているペインの、その向きの境目を動かす（`kisui pane resize` と同じ）
  const [byFocus, setByFocus] = createSignal(true);
  // byFocus の間、最後に動かした境目（base/panes/tree.ts の key）。光らせる
  const [focusBar, setFocusBar] = createSignal<string | undefined>();
  createEffect(
    on(resizeMode, (m) => {
      if (m) return;
      setResizeSel(null);
      setByFocus(true);
      setFocusBar(undefined);
    }),
  );
  /**
   * リサイズモードに入る。動かせる境目が無ければ入らずに false（panes はペインどうしの境目が無いとき、
   * sidebar はサイドバーを閉じているとき、tree は CHANGES が出ていないとき）。
   */
  function enterResize(scope: ResizeScope): boolean {
    const can =
      scope === "panes"
        ? termBars().length > 0
        : scope === "sidebar"
          ? sidebarOpen()
          : changesShown();
    if (!can) return false;
    setResizeScope(null);
    setResizeScope(scope);
    return true;
  }
  /** リサイズモードを出る。 */
  const exitResize = () => setResizeScope(null);
  /** Resize bar に出す、リサイズモードの今の状態（入っていなければ undefined）。 */
  const resizeBarState = (): ResizeBarState | undefined => {
    const scope = resizeScope();
    if (scope === null) return undefined;
    return {
      scope,
      canPick: termBars().length > 1,
      picked: !byFocus() && litSplit() !== undefined,
      tabsShown: tabsShown(),
    };
  };
  // panes で光らせる、ペインどうしの境目（選んでいる境目が無くなったら、何も光らせない）
  const litSplit = () => {
    if (resizeScope() !== "panes") return undefined;
    const k = byFocus() ? focusBar() : resizeSel();
    return k !== null && k !== undefined && termBars().some((b) => b.key === k)
      ? k
      : undefined;
  };
  const lit = (b: Border) =>
    dragging() === b ||
    (b === "sidebar"
      ? resizeScope() === "sidebar"
      : b === "tabs"
        ? resizeScope() === "sidebar" && tabsShown()
        : resizeScope() === "tree" && changesShown());
  // ツリーを出し直したら、そのワークスペースで覚えている位置に戻す（出していない間は、スクロールの位置が合わない）
  createEffect(
    on(walking, (w, prev) => {
      if (w || !prev) return;
      restoreTreeScroll();
    }),
  );

  /** 今の Dialog で効く Pane border の上限（layout.css の clamp・changes.css の max-height と同じ決まり。panes.ts の sidebarMax・changesMax）。 */
  function maxOf(b: Border = "sidebar"): number {
    if (b === "tabs") return LIMITS.tabs[1];
    return b === "changes"
      ? changesMax(window.innerHeight)
      : sidebarMax(
          window.innerWidth,
          termCellWidth(),
          paneGap(),
          // プロキシのパネルを開いている間は、パネルの分も右の欄に残す（layout.css の --right-min-w）
          !!els.app?.querySelector(".main[data-proxy-panel]"),
          deps.termLayout(),
        );
  }

  /** タブの段の高さの今の値（%）。境目で決めていればその高さ、決めていなければ上限（設定の [gui.sidebar] tabs-height、それも無ければ 40）。 */
  const tabsPct = () => sizeOf(sizes(), "tabs", deps.tabsHeight);

  /** 画面に出ているタブの段の高さ（サイドバーの高さに対する %）と、ポインタ 1px あたりの %。段が出ていなければ undefined。 */
  function shownTabs(): { pct: number; perPx: number } | undefined {
    const ul = els.app?.querySelector<HTMLElement>(".tab-rows");
    const box = ul?.closest<HTMLElement>(".band-item");
    if (!ul || !box || !tabsShown()) return undefined;
    const total = box.getBoundingClientRect().height;
    if (total <= 0) return undefined;
    return {
      pct: (ul.getBoundingClientRect().height / total) * 100,
      perPx: 100 / total,
    };
  }

  /** sizes の tabs を、画面に出ているタブの段の高さにしたもの（出ていなければ、今の値のまま）。 */
  function withShownTabs(s: PaneSizes): PaneSizes {
    const t = shownTabs();
    return withSize(s, "tabs", t ? t.pct : tabsPct(), maxOf("tabs"));
  }

  /** 画面に出ている CHANGES の一覧の高さ（行が 0 のときは、代わりに出す文の高さ。サイドバーの zoom を外した CSS ピクセル）。CHANGES が無ければ undefined。 */
  function shownChangesHeight(): number | undefined {
    const el = els.app?.querySelector<HTMLElement>(
      ".changes-list, .changes-empty",
    );
    return el ? cssHeight(el) : undefined;
  }

  /** sizes の changes を、画面に出ている一覧の高さにしたもの（出ていなければそのまま）。 */
  function withShownHeight(s: PaneSizes): PaneSizes {
    const h = shownChangesHeight();
    return h === undefined ? s : withSize(s, "changes", h, maxOf("changes"));
  }

  /** リサイズモードで、タブの段とファイルツリーの境目を動かす。上下だけ効く（下へ動かすとタブの段が高くなる）。 */
  function nudgeTabs(axis: "x" | "y", sign: 1 | -1) {
    if (axis !== "y") return;
    changeSizes(
      applyMove(
        // 動かし始めは、画面に出ているタブの段の高さ（タブが少なく、上限より低いとき、見えない値だけが動かないように）
        withShownTabs(sizes()),
        "tabs",
        sign * KEY_STEP.tabs,
        maxOf("tabs"),
      ),
    );
  }

  /** リサイズモードで、ファイルツリーと CHANGES の境目を動かす。上下だけ効く（上へ動かすと CHANGES が高くなる）。 */
  function nudgeChanges(axis: "x" | "y", sign: 1 | -1) {
    if (axis !== "y") return;
    changeSizes(
      applyMove(
        // 動かし始めは、画面に出ている一覧の高さ（行が少なく、覚えた値より低いとき、見えない値だけが動かないように）
        withShownHeight(sizes()),
        "changes",
        -sign * KEY_STEP.changes,
        maxOf("changes"),
      ),
    );
  }

  /** リサイズモードで、フォーカスしているペインの、その向きにある境目を動かす（`kisui pane resize` と同じ。向きの端なら反対側の境目）。境目が無ければ何もしない。 */
  function nudgeFocused(axis: "x" | "y", sign: 1 | -1) {
    const t = tabPanes.shown();
    const id = t?.active;
    if (!t || id === undefined) return;
    const dir: Direction = directionOf(axis, sign);
    const b = borderToward(t.tree, id, dir);
    if (!b) return;
    tabPanes.resizeToward(id, dir, 1);
    setFocusBar(b.key);
  }

  /** リサイズモードで key（TUI と同じ名前。panes.ts）を押した。 */
  function resizeKey(key: string) {
    const a = resizeAction(key);
    const scope = resizeScope();
    if (a.kind === "exit" || scope === null) {
      exitResize();
      return;
    }
    if (scope === "sidebar") {
      if (a.kind === "nudge" && a.axis === "x")
        changeSizes(
          applyMove(sizes(), "sidebar", a.sign * KEY_STEP.sidebar, maxOf()),
        );
      else if (a.kind === "nudge") nudgeTabs(a.axis, a.sign);
      else if (a.kind === "reset")
        changeSizes(withoutSize(withoutSize(sizes(), "sidebar"), "tabs"));
      return;
    }
    if (scope === "tree") {
      if (a.kind === "nudge") nudgeChanges(a.axis, a.sign);
      else if (a.kind === "reset") changeSizes(withoutSize(sizes(), "changes"));
      return;
    }
    switch (a.kind) {
      case "nudge": {
        if (byFocus()) {
          nudgeFocused(a.axis, a.sign);
          break;
        }
        const k = litSplit();
        // 縦の Pane border（右に分けた欄の間）は左右、横の Pane border は上下だけ動かす
        const bar = termBars().find((b) => b.key === k);
        if (
          k !== undefined &&
          bar &&
          (bar.dir === "right") === (a.axis === "x")
        )
          tabPanes.setBorder(k, bar.ratio + a.sign * SPLIT_KEY_STEP);
        break;
      }
      case "select": {
        // ペインどうしの境目を、木の順に回す
        const order = termBars().map((b) => b.key);
        if (order.length === 0) break;
        setResizeSel(nextBorder(order, litSplit() ?? null, a.step, byFocus()));
        setByFocus(false);
        break;
      }
      case "reset": {
        // Tab で選ぶまでは、どの境目も選んでいないので何もしない
        const k = litSplit();
        if (!byFocus() && k !== undefined) tabPanes.setBorder(k, 0.5);
        break;
      }
    }
  }

  /**
   * Pane border をつかんで動かす間の、ポインタの受け持ち。つかんだら border を光らせ、動くたびに move を呼び、離したら片付ける。
   * Pane border の値の計算（move の中身）は、動かす Pane border ごとに渡す。
   */
  function trackPointer(
    border: Border,
    e: PointerEvent,
    move: (ev: PointerEvent) => void,
  ) {
    const el = e.currentTarget as HTMLElement;
    e.preventDefault();
    el.setPointerCapture(e.pointerId);
    setDragging(border);
    const end = () => {
      setDragging(null);
      el.removeEventListener("pointermove", move);
      el.removeEventListener("pointerup", end);
      el.removeEventListener("pointercancel", end);
    };
    el.addEventListener("pointermove", move);
    el.addEventListener("pointerup", end);
    el.addEventListener("pointercancel", end);
  }

  /** サイドバーの境目のドラッグ。ポインタの位置が境目。 */
  function dragBorder(border: "sidebar", e: PointerEvent) {
    const box = els.app;
    if (e.button !== 0 || !box) return;
    // つまみは Pane border の右の隙間にあるので、つかんだ位置と Pane border の差を覚えて、動かし始めに Pane border が跳ねないようにする
    // （Pane border の位置は、覚えた値ではなく画面に出ているつまみの左端から取る。Window が狭いと CSS が幅を縮めているため）
    const grab =
      e.clientX - (e.currentTarget as HTMLElement).getBoundingClientRect().left;
    trackPointer(border, e, (ev) => {
      const r = box.getBoundingClientRect();
      changeSizes(
        withSize(sizes(), border, ev.clientX - r.left - grab, maxOf()),
      );
    });
  }

  /**
   * ファイルツリーと CHANGES の境目のドラッグ。上へ動かすと CHANGES の一覧が高くなる。
   * 動かし始めの高さは、画面に出ている一覧の高さ（行が少ないと、決めた高さより低い）。
   */
  function dragChanges(e: PointerEvent, height: number) {
    if (e.button !== 0) return;
    const startY = e.clientY;
    // ポインタの動きは画面の値なので、サイドバーの zoom を外して CSS の高さに足す
    const zoom = effectiveZoom(e.currentTarget as HTMLElement);
    trackPointer("changes", e, (ev) => {
      changeSizes(
        withSize(
          sizes(),
          "changes",
          height + (startY - ev.clientY) / zoom,
          maxOf("changes"),
        ),
      );
    });
  }

  /**
   * タブの段とファイルツリーの境目のドラッグ。下へ動かすとタブの段が高くなる。
   * 動かし始めの高さは、画面に出ているタブの段の高さ（決めていなければ、タブが少ないと上限より低い）。動かした値は、タブの数に依らずタブの段の高さになる（#634）。
   */
  function dragTabs(e: PointerEvent) {
    if (e.button !== 0) return;
    const t = shownTabs();
    if (!t) return;
    const startY = e.clientY;
    trackPointer("tabs", e, (ev) => {
      changeSizes(
        withSize(
          sizes(),
          "tabs",
          t.pct + (ev.clientY - startY) * t.perPx,
          maxOf("tabs"),
        ),
      );
    });
  }

  /** ファイルツリーをスクロールする要素（3 段のサイドバーのファイルツリーの段。#284）。出ていなければ undefined。 */
  function treeScroller(): HTMLElement | undefined {
    return (
      els.nav?.querySelector<HTMLElement>(
        ".tree-section:not(.db-tree-section)",
      ) ?? undefined
    );
  }

  function rememberScroll(e: Event) {
    // 一覧（nav）の中のスクロールを、キャプチャで全部受ける。覚えるのはファイルツリーの段のものだけ
    if (e.target !== treeScroller()) return;
    if (untrack(walking)) return; // ツリーを出していない間の位置は、ツリーのものではない
    deps.rememberTreeScroll((e.target as HTMLElement).scrollTop);
  }

  /** サイドバーに CHANGES が出ているか（ファイルツリーとの境目を動かせるか）。サイドバーを閉じている間は出ていない。 */
  function changesShown(): boolean {
    const f = focus();
    return (
      sidebarOpen() &&
      !dbShown() &&
      f !== null &&
      changesOf(f.target, f.id) !== undefined
    );
  }

  /** サイドバーを 3 段（タブ・ファイルツリー（DB のタブを出している間は DB の木）・CHANGES）に分けて出しているか（タブの段との境目を動かせるか）。ブラウザのタブを出している間は出さない。 */
  function tabsShown(): boolean {
    const r = focusedRow(rows());
    return (
      sidebarOpen() &&
      r !== null &&
      (dbShown() || (r.row.band.showTree && !shownIsPage(r.row.tabs)))
    );
  }

  return {
    /** Pane border の大きさ（覚えている値） */
    sizes,
    /** Pane border b を元の大きさに戻す（つまみのダブルクリック） */
    resetSize: (b: Border) => changeSizes(withoutSize(sizes(), b)),
    tabsPct,
    /** サイドバーを開けているか（リーダーの b） */
    sidebarOpen,
    changeSidebarOpen,
    toggleSidebar,
    restoreScrollTo,
    /** リサイズモードか（どの境目を動かしているかは resizeScope） */
    resizeMode,
    /** リサイズモードで動かしている境目の組（入っていなければ null） */
    resizeScope,
    enterResize,
    exitResize,
    resizeBarState,
    /** Pane border b を光らせるか（リサイズモードで選んでいる・ドラッグしている） */
    lit,
    /** リサイズモードで選んでいる、ペインどうしの Pane border（無ければ undefined） */
    litSplit,
    resizeKey,
    dragBorder,
    dragChanges,
    dragTabs,
    rememberScroll,
  };
}

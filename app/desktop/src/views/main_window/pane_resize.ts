// メインウィンドウの境目の大きさと、サイドバーの開閉（表示用の状態）。値の決まりは panes.ts にあり、ここは画面の要素を読んで動かす。
// - サイドバーの幅・タブの段とその下の境目・ペインどうしの境目を、ドラッグとリサイズモードで動かす。
//   リサイズモードは動かす境目の組で 2 つに分ける（ResizeScope。#706）。
// - サイドバーを開ける・閉じる（リーダーの b）。
// 変えた値は覚えておき、GUI を起動し直しても残す。
import { createEffect, createSignal, on, type Accessor } from "solid-js";

import type { KeyValueStore } from "../../features/key_value_store.ts";
import { borderToward, SPLIT_KEY_STEP } from "../../panes/border.ts";
import {
  directionOf,
  nextBorder,
  resizeAction,
} from "../../features/serve_panes/resize_keys.ts";
import type { Direction } from "../../panes/tree.ts";
import type { TabPanes } from "../../features/workspaces/tab_panes.ts";
import { type Row } from "../../features/workspaces/rows.ts";
import { focusedRow } from "../../features/workspaces/row_position.ts";
import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";
import type { WindowEls } from "./els.ts";
import type { ResizeBarState } from "./resize_bar-hints.ts";
import { paneGap } from "../../panes/gap.ts";
import { termCellWidth } from "./term_cell.ts";
import { sidebarMax, windowEdge } from "./sidebar_max.ts";
import {
  applyMove,
  KEY_STEP,
  LIMITS,
  loadSidebarOpen,
  loadSizes,
  saveSidebarOpen,
  saveSizes,
  sizeOf,
  withoutSize,
  withSize,
  type Border,
  type PaneSizes,
} from "./panes.ts";

/** リサイズモードで動かす境目の組（#706）。panes は今のタブのペインどうし、sidebar はサイドバーの幅とタブの段の境目。 */
export type ResizeScope = "panes" | "sidebar";

/** createPaneResize が返す持ち物。 */
export type PaneResize = ReturnType<typeof createPaneResize>;

/** 境目の大きさとサイドバーの開閉の持ち物を作る。覚えておいた値で始め、ドラッグとリサイズモードのキーで動かし、変えるたびに覚える。 */
export function createPaneResize(deps: {
  store: KeyValueStore | undefined;
  /** タブの段の高さの元の上限（設定の [gui.sidebar] tabs-height。サイドバーの高さに対する %）。無ければ 40 */
  tabsHeight: Accessor<number | undefined>;
  els: WindowEls;
  /** サイドバーの行（ワークスペースの並び） */
  rows: Accessor<Row[]>;
  /** キーを向けている Pane の App が、サイドバーに出すものがあるか */
  appShown: () => boolean;
  /** 今出している Tab の Pane（どの Pane にキーを向けているか・Pane border を動かす） */
  tabPanes: Pick<TabPanes, "shown" | "bars" | "setBorder" | "resizeToward">;
  /** 右の欄の配置（分けていなければ、隠している間も undefined）。サイドバーの幅の上限で、どのペインにも 20 列残すのに使う */
  termLayout: () => PaneLayout | undefined;
  /** 今使っているペインにキーを向ける */
  focusTerminal: () => void;
}) {
  const { store, els, rows, tabPanes, appShown, focusTerminal } = deps;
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
  /** b で開くと決めて、ページが退くのを待っているか */
  let opening = false;
  /** b：閉じているなら開く。開けているなら閉じる（キーがサイドバーの中にあれば、見えなくなる前にターミナルへ戻す）。 */
  function toggleSidebar() {
    if (sidebarOpen()) {
      if (els.nav?.contains(document.activeElement)) focusTerminal();
      changeSidebarOpen(false);
      return;
    }
    // サイドバーは、ページが退いてから出す。待つ間にもう 1 度押したら、開くのをやめる
    opening = !opening;
    if (!opening) return;
    const show = () => {
      if (opening) changeSidebarOpen(true);
      opening = false;
    };
    const { app, movePagesAhead } = els;
    if (!app || !movePagesAhead) return show();
    movePagesAhead(() => {
      app.dataset.sidebar = "open";
      return () => {
        app.dataset.sidebar = "closed";
      };
    }, show);
  }
  // リサイズモード（#706）。どの境目を動かすかで 2 つに分ける。null は入っていない。
  // - panes：今のタブのペインどうしの境目（Terminal tab の Dialog の r・Cmd+R / Ctrl+Shift+R）。サイドバーには触らない
  // - sidebar：サイドバーの幅（h l）と、タブの段とその下の欄の境目（j k）（リーダーの B）
  // 入っている間、キーは GUI が受け、下に Resize bar を出す
  const [resizeScope, setResizeScope] = createSignal<ResizeScope | null>(null);
  const resizeMode = () => resizeScope() !== null;
  // リサイズモードで動かす Pane border（光らせる）。ドラッグ中の Pane border も光る
  const [dragging, setDragging] = createSignal<Border | null>(null);
  // panes で、Tab で選んだペインどうしの境目（app/desktop/src/panes/border.ts の key）
  const [resizeSel, setResizeSel] = createSignal<string | null>(null);
  // panes で、Tab で境目を選ぶまでの間（入るたびにここから始める）は、h・j・k・l がフォーカスしているペインの、その向きの境目を動かす（`kisui pane resize` と同じ）
  const [byFocus, setByFocus] = createSignal(true);
  // byFocus の間、最後に動かした境目（app/desktop/src/panes/border.ts の key）。光らせる
  const [focusBar, setFocusBar] = createSignal<string | undefined>();
  createEffect(
    on(resizeMode, (m) => {
      if (m) return;
      setResizeSel(null);
      setByFocus(true);
      setFocusBar(undefined);
    }),
  );
  /** panes で、キーが大きさを変える、浮かせた Pane（キーを向けているか、ほかに動かせる境目が無いとき）。無ければ undefined */
  const sizedFloat = () => {
    const t = tabPanes.shown();
    const f = t?.float;
    return f && !f.hidden && (t.active === f.leaf || termBars().length === 0)
      ? f.leaf
      : undefined;
  };
  const canPanes = () => termBars().length > 0 || sizedFloat() !== undefined;
  // 動かせる境目が無くなったら（空のタブやほかのタブへ移った）出る。境目の無い所で、キーを受けたままにしない
  createEffect(() => {
    if (resizeScope() === "panes" && !canPanes()) setResizeScope(null);
  });
  /**
   * リサイズモードに入る。動かせる境目が無ければ入らずに false（panes は、ペインどうしの境目も、大きさを変えられる浮かせたペインも無いとき、
   * sidebar はサイドバーを閉じているとき）。
   */
  function enterResize(scope: ResizeScope): boolean {
    const can = scope === "panes" ? canPanes() : sidebarOpen();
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
      canPick: termBars().length > (sizedFloat() === undefined ? 1 : 0),
      float: byFocus() && sizedFloat() !== undefined,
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
    (resizeScope() === "sidebar" && (b === "sidebar" || tabsShown()));
  /** 今の Dialog で効く Pane border の上限（layout.css の clamp と同じ決まり。panes.ts の sidebarMax）。 */
  function maxOf(b: Border = "sidebar"): number {
    if (b === "tabs") return LIMITS.tabs[1];
    return sidebarMax(
      window.innerWidth,
      termCellWidth(),
      paneGap(),
      // プロキシのパネルを開いている間は、パネルの分も右の欄に残す（layout.css の --right-min-w）
      !!els.app?.querySelector(".main[data-proxy-panel]"),
      deps.termLayout(),
    );
  }

  /** タブの段の高さの今の値（%）。境目で決めていればその高さ、決めていなければ上限（設定の [gui.sidebar] tabs-height、それも無ければ 40）。 */
  const tabsPct = () => sizeOf(sizes(), "tabs", deps.tabsHeight());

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

  /** リサイズモードで、タブの段とその下の境目を動かす。上下だけ効く（下へ動かすとタブの段が高くなる）。 */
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

  /** リサイズモードで、フォーカスしているペインの、その向きにある境目を動かす（`kisui pane resize` と同じ。向きの端なら反対側の境目）。境目が無ければ何もしない。 */
  function nudgeFocused(axis: "x" | "y", sign: 1 | -1) {
    const t = tabPanes.shown();
    const id = t?.active;
    if (!t || id === undefined) return;
    const dir: Direction = directionOf(axis, sign);
    const float = sizedFloat();
    if (float !== undefined) {
      tabPanes.resizeToward(float, dir, 1);
      return;
    }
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
    // つまみはサイドバーの面の右の隙間にあるので、つかんだ位置と面の右の端の差を覚えて、動かし始めに面が跳ねないようにする
    // （面の端の位置は、覚えた値ではなく画面に出ているつまみの左端から取る。Window が狭いと CSS が幅を縮めているため）
    const grab =
      e.clientX - (e.currentTarget as HTMLElement).getBoundingClientRect().left;
    const edge = windowEdge(paneGap());
    trackPointer(border, e, (ev) => {
      const r = box.getBoundingClientRect();
      changeSizes(
        withSize(sizes(), border, ev.clientX - r.left - edge - grab, maxOf()),
      );
    });
  }

  /**
   * タブの段とその下の境目のドラッグ。下へ動かすとタブの段が高くなる。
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

  /** サイドバーを、タブと App が出すものの 2 段に分けて出しているか（タブの段との境目を動かせるか）。 */
  function tabsShown(): boolean {
    return sidebarOpen() && focusedRow(rows()) !== null && appShown();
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
    dragTabs,
  };
}

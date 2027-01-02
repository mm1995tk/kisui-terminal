// Tab の中に Pane を並べる土台。分割の木（tree.ts）のとおりに、同じ枠（pane.css）・同じすき間（gap.ts）で置く。
// Pane の中身は app.ts の PaneContent で受け取り、何が動いているかは知らない。
import { createMemo, For, Index, onCleanup, Show, type JSX } from "solid-js";

import type { PaneContent, PaneView } from "./app.ts";
import { createPaneSides, type SidebarHost } from "./create_pane_sides.ts";
import { createBorderDrag } from "./create_border_drag.ts";
import { createFloatDrag } from "./create_float_drag.ts";
import { createHold } from "./create_hold.ts";
import { createPaneFocus } from "./create_pane_focus.ts";
import { floatOps } from "./float.ts";
import { paneGap } from "./gap.ts";
import {
  barPlace,
  behindOf,
  floatPlace,
  keepOrder,
  OTHERS_HEIGHT,
  panePlace,
} from "./place.ts";
import { layoutBars } from "./border.ts";
import {
  layoutPanes,
  layoutRects,
  reconcileLayout,
  type PaneLayout,
  type Rect,
} from "./tree.ts";
import "./pane.css";
import "./pane_grid.css";

/** Tab 1 つ分の Pane の並び。 */
export interface PaneTab {
  /** 並べる Pane。木に無いものは、この順に自動の場所に置く */
  panes: readonly PaneContent[];
  /** 分割の木。無ければ Pane の数から自動で決める */
  layout: PaneLayout | undefined;
  /** キーを向けている Pane の id */
  active: string | undefined;
  /** キーを向けている Pane だけを出しているか */
  zoomed: boolean;
  /** 並びの上に浮かせる Pane（panes の 1 つ。layout には入れない）。hidden なら見せない */
  float?: { id: string; rect: Rect; hidden: boolean };
}

/**
 * Pane の並び。右の欄を全部使い、Pane を分割の木（layout）の通りに並べる。
 * tab.zoomed の間は、キーを向けている Pane だけを見せる（ほかも作り直さずに動かし続ける）。
 */
export function PaneGrid(props: {
  /** 画面を読み上げるときの名前 */
  label: string;
  /** 出している Tab */
  tab: PaneTab;
  /**
   * 描いたまま見せずにおく、別の Tab（戻ったときに作り直さないため）。出しているときと同じ場所に置く
   * （大きさが変わると、中のプログラムが描き直すため）。panes に無い Pane が layout にあれば、その場所は空けておく
   */
  behind?: readonly PaneTab[];
  /** zoomed の間、隠している Pane の数を伝える文 */
  othersText: (hidden: number) => string;
  /** Pane を押した・Pane がフォーカスを受けた */
  onActivate: (id: string) => void;
  /** Pane border（key は border.ts の Bar）を割合 ratio に動かす。割合の範囲は呼ぶ側が収める。渡さなければ動かせない */
  onBorder?: (key: string, ratio: number) => void;
  /** 浮かせた Pane の場所を変える。渡さなければ動かせない */
  onFloat?: (rect: Rect) => void;
  /** 浮かせた Pane を右端に隠す */
  onFloatHide?: () => void;
  /** 浮かせた Pane を隠している間、右の端に出すもの（つまみ）。並びの中に絶対位置で置く */
  tuck?: JSX.Element;
  /** リサイズモードで選んでいる Pane border（key）。光らせる */
  litBorder?: string;
  /** キーを向けている Pane に、キーを向ける関数を受け取る（向ける先がまだ無ければ、偽を返す） */
  focusRef?: (focusActive: () => boolean) => void;
  /** Pane の中身がサイドバーに出すものの置き場。サイドバーの無い画面では渡さない */
  sidebar?: SidebarHost;
}): JSX.Element {
  let el!: HTMLElement;
  const grid = () => el;
  const total = () => props.tab.panes.length;
  const focus = createPaneFocus({
    grid,
    panes: () => props.tab.panes,
    active: () => props.tab.active,
  });
  props.focusRef?.(focus.focusActive);
  const drag = createBorderDrag({ grid, onBorder: () => props.onBorder });

  const floatDrag = createFloatDrag({
    grid,
    rect: () => props.tab.float?.rect,
    onRect: (r) => props.onFloat?.(r),
  });
  /** 並びに置く Pane の id（浮かせた Pane は除く） */
  const laid = (t: PaneTab) =>
    t.panes.map((p) => p.id).filter((id) => id !== t.float?.id);

  const behinds = createMemo(() =>
    (props.behind ?? []).map((t) => ({
      ...t,
      rects: layoutRects(
        reconcileLayout(t.layout, [...layoutPanes(t.layout), ...laid(t)]),
      ),
    })),
  );
  const all = createMemo<readonly PaneContent[]>(
    (was) =>
      keepOrder(was, [
        ...props.tab.panes,
        ...behinds().flatMap((t) => t.panes),
      ]),
    [],
  );
  const behind = (p: PaneContent) => behindOf(props.tab, behinds(), p);
  /** Pane p を持つ Tab（出している Tab が先） */
  const tabOf = (p: PaneContent): PaneTab => behind(p) ?? props.tab;
  const visible = (p: PaneContent) => {
    const t = tabOf(p);
    if (t.float?.id === p.id) return !t.float.hidden;
    return !t.zoomed || p.id === t.active;
  };
  /** Pane p が、それを持つ Tab で浮いているか */
  const floating = (p: PaneContent) => tabOf(p).float?.id === p.id;
  const treeOf = (t: PaneTab) => reconcileLayout(t.layout, laid(t));
  const bars = () => (props.tab.zoomed ? [] : layoutBars(treeOf(props.tab)));
  const rects = createMemo(() => layoutRects(treeOf(props.tab)));
  /** 浮かせた Pane も入れた、Pane の場所（サイドバーの小さい地図） */
  const allRects = createMemo(() => {
    const f = props.tab.float;
    return f ? new Map([...rects(), [f.id, f.rect]]) : rects();
  });
  const host = props.sidebar;
  const sides =
    host &&
    createPaneSides(
      host,
      () => props.tab.active,
      () => props.tab.panes.map((p) => p.id),
      allRects,
    );
  // 絶対位置で置く（木が変わっても、Pane の要素は作り直さない）
  const place = (p: PaneContent): Record<string, string> => {
    const b = behind(p);
    const f = (b ?? props.tab).float;
    if (f?.id === p.id)
      return {
        ...floatPlace(f.rect),
        ...(b ? { visibility: "hidden" } : {}),
      };
    return b
      ? {
          ...panePlace(b.rects, p.id, b.zoomed, paneGap()),
          visibility: "hidden",
        }
      : panePlace(rects(), p.id, props.tab.zoomed, paneGap());
  };

  // Tab を切り替えた直後、新しい Pane が描けるまで、前の Tab の Pane を前の位置・見た目のまま残す（create_hold.ts）
  const { cells, heldOf, holding, settled, frame, markDrawn } = createHold({
    links: () => all().filter((p) => p.drawsLater),
    view: (p: PaneContent) => ({
      place: place(p),
      hidden: !visible(p),
      active: p.id === props.tab.active,
      behind: behind(p) !== undefined,
      floating: floating(p),
    }),
    seen: (v) => !v.behind,
    frame: () => ({
      bars: bars(),
      split: !props.tab.zoomed && total() > 1,
      hidden: props.tab.zoomed && total() > 1 ? total() - 1 : 0,
    }),
  });
  const plain = () => all().filter((p) => !p.drawsLater);

  const viewOf = (p: PaneContent): PaneView => ({
    active: () => heldOf(p)?.active ?? p.id === props.tab.active,
    hidden: () => heldOf(p)?.hidden ?? !visible(p),
    behind: () => heldOf(p) === undefined && behind(p) !== undefined,
    leaving: () => heldOf(p) !== undefined,
    settled,
    place: () => heldOf(p)?.place ?? place(p),
    onFocus: () => {
      if (!heldOf(p)) props.onActivate(p.id);
    },
    focusRef: (f) => focus.register(p, f),
    onDrawn: () => markDrawn(p, true),
    float: () =>
      floatOps({
        floating: heldOf(p)?.floating ?? floating(p),
        usable: () => !heldOf(p) && !behind(p),
        grab: floatDrag.move,
        hide: () => props.onFloatHide?.(),
      }),
    sidebar: sides?.of(p.id),
  });
  /** 見せている、浮かせた Pane の場所 */
  const floated = () => {
    const f = props.tab.float;
    return f && !f.hidden && !holding() ? f.rect : undefined;
  };

  return (
    <section
      class="pane-grid"
      aria-label={props.label}
      data-holding={holding() ? "" : undefined}
      data-split={frame().split ? "" : undefined}
      data-empty={total() === 0 ? "" : undefined}
      ref={el}
      onMouseDown={focus.on.mouseDown}
      onFocusIn={focus.on.focusIn}
      onFocusOut={focus.on.focusOut}
    >
      <For each={cells()}>
        {(p) => {
          onCleanup(() => markDrawn(p, false));
          return p.render(viewOf(p));
        }}
      </For>
      <For each={plain()}>{(p) => p.render(viewOf(p))}</For>
      <Index each={frame().bars}>
        {(bar) => (
          <div
            class="pane-bar"
            data-dir={bar().dir}
            data-leaving={holding() ? "" : undefined}
            data-lit={
              drag.dragging() === bar().key || props.litBorder === bar().key
                ? ""
                : undefined
            }
            style={barPlace(bar(), paneGap())}
            onPointerDown={(e) => drag.grab(bar(), e)}
            onDblClick={() => props.onBorder?.(bar().key, 0.5)}
          />
        )}
      </Index>
      <Show when={floated()}>
        {(r) => (
          // 場所の印（ブラウザのページが、これを見て避ける）と、大きさを変える角のつまみ
          <div
            class="pane-float"
            style={floatPlace(r())}
            data-overlay=""
            data-overlay-pane=""
          >
            <div class="pane-float-corner" onPointerDown={floatDrag.size} />
          </div>
        )}
      </Show>
      <Show when={props.tab.float?.hidden}>{props.tuck}</Show>
      <Show when={frame().hidden}>
        <p
          class="pane-others"
          role="status"
          style={{ "line-height": `${OTHERS_HEIGHT}px` }}
        >
          {props.othersText(frame().hidden)}
        </p>
      </Show>
    </section>
  );
}

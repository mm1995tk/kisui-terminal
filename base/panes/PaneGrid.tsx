// Tab の中に Pane を並べる土台。分割の木（tree.ts）のとおりに、同じ枠（pane.css）・同じすき間（gap.ts）で置く。
// Pane の中身は app.ts の PaneContent で受け取り、何が動いているかは知らない。
import {
  createEffect,
  createMemo,
  createSignal,
  For,
  Index,
  on,
  onCleanup,
  Show,
  type JSX,
} from "solid-js";

import type { PaneContent, PaneView } from "./app.ts";
import { createHold } from "./createHold.ts";
import { paneGap } from "./gap.ts";
import {
  layoutBars,
  layoutRects,
  reconcileLayout,
  type Bar,
  type PaneLayout,
  type Rect,
} from "./tree.ts";
import "./pane.css";
import "./pane-grid.css";

/**
 * Pane border のつまみの、いちばん狭い幅（px）。すき間がこれより狭いときは、両側の Pane の縁に少し重ねる
 * （Pane の内側の余白の上だけで、中身にはかからない）。
 */
const MIN_GRIP = 6;

const pct = (v: number) => `${v * 100}%`;

/** Pane id の場所（親の中の割合 rects と、すき間から）。zoomed の間は、どの Pane も全体に広げる。 */
function placeIn(
  rects: ReadonlyMap<string, Rect>,
  id: string,
  zoomed: boolean,
): Record<string, string> {
  if (zoomed || rects.size <= 1) return { inset: "0" };
  const r = rects.get(id);
  if (!r) return { display: "none" };
  // Pane どうしの間はすき間（Pane border のつまみの場所）。外側の縁のすき間は、この並びを置く側が空ける
  const gap = (v: number, edge: number) =>
    Math.abs(v - edge) < 1e-9 ? 0 : paneGap() / 2;
  const l = gap(r.x, 0);
  const t = gap(r.y, 0);
  const rt = gap(r.x + r.w, 1);
  const b = gap(r.y + r.h, 1);
  return {
    left: `calc(${pct(r.x)} + ${l}px)`,
    top: `calc(${pct(r.y)} + ${t}px)`,
    width: `calc(${pct(r.w)} - ${l + rt}px)`,
    height: `calc(${pct(r.h)} - ${t + b}px)`,
  };
}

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
   * （大きさが変わると、中のプログラムが描き直すため）
   */
  behind?: PaneTab;
  /** zoomed の間、隠している Pane の数を伝える文 */
  othersText: (hidden: number) => string;
  /** Pane を押した・Pane がフォーカスを受けた */
  onActivate: (id: string) => void;
  /** Pane border（key は tree.ts の Bar）を割合 ratio に動かす。割合の範囲は呼ぶ側が収める。渡さなければ動かせない */
  onBorder?: (key: string, ratio: number) => void;
  /** リサイズモードで選んでいる Pane border（key）。光らせる */
  litBorder?: string;
  /** キーを向けている Pane に、キーを向ける関数を受け取る */
  focusRef?: (focusActive: () => void) => void;
}): JSX.Element {
  let el!: HTMLElement;
  // この中にキーが向いていたか。Pane が消えるとフォーカスが外れるので、今の Pane に移すため
  let hadFocus = false;
  const focusers = new Map<PaneContent, () => void>();
  const total = () => props.tab.panes.length;
  const focusActive = () => {
    const p = props.tab.panes.find((x) => x.id === props.tab.active);
    if (p) focusers.get(p)?.();
  };
  props.focusRef?.(focusActive);

  const all = () => [...props.tab.panes, ...(props.behind?.panes ?? [])];
  /** Pane p を持つ Tab（出している Tab が先） */
  const tabOf = (p: PaneContent): PaneTab =>
    !props.behind || props.tab.panes.includes(p) ? props.tab : props.behind;
  const visible = (p: PaneContent) => {
    const t = tabOf(p);
    return !t.zoomed || p.id === t.active;
  };
  const treeOf = (t: PaneTab) =>
    reconcileLayout(
      t.layout,
      t.panes.map((p) => p.id),
    );
  const bars = () => (props.tab.zoomed ? [] : layoutBars(treeOf(props.tab)));
  // ドラッグしている Pane border（光らせる）
  const [dragKey, setDragKey] = createSignal<string>();
  const rects = createMemo(() => layoutRects(treeOf(props.tab)));
  const behindRects = createMemo(() =>
    layoutRects(props.behind && treeOf(props.behind)),
  );
  // 絶対位置で置く（木が変わっても、Pane の要素は作り直さない）
  const place = (p: PaneContent): Record<string, string> => {
    const t = tabOf(p);
    return t === props.tab
      ? placeIn(rects(), p.id, t.zoomed)
      : { ...placeIn(behindRects(), p.id, t.zoomed), visibility: "hidden" };
  };

  // つまみをつかんだ。つかんだ位置からの動きを割合にして、Pane border を動かす
  function dragBar(bar: Bar, e: PointerEvent) {
    if (e.button !== 0 || !props.onBorder) return;
    const h = e.currentTarget as HTMLElement;
    e.preventDefault();
    h.setPointerCapture(e.pointerId);
    const horiz = bar.dir === "right";
    const from = horiz ? e.clientX : e.clientY;
    // 節の幅か高さ（px）。並びの内側に対する割合で置いている
    const span =
      (horiz ? el.clientWidth * bar.node.w : el.clientHeight * bar.node.h) || 1;
    setDragKey(bar.key);
    const move = (ev: PointerEvent) =>
      props.onBorder?.(
        bar.key,
        bar.ratio + ((horiz ? ev.clientX : ev.clientY) - from) / span,
      );
    const end = () => {
      setDragKey(undefined);
      h.removeEventListener("pointermove", move);
      h.removeEventListener("pointerup", end);
      h.removeEventListener("pointercancel", end);
    };
    h.addEventListener("pointermove", move);
    h.addEventListener("pointerup", end);
    h.addEventListener("pointercancel", end);
  }

  // Tab を切り替えた直後、新しい Pane が描けるまで、前の Tab の Pane を前の位置・見た目のまま残す（createHold.ts）
  const { cells, heldOf, holding, frame, markDrawn } = createHold({
    links: () => all().filter((p) => p.drawsLater),
    view: (p: PaneContent) => ({
      place: place(p),
      hidden: !visible(p),
      active: p.id === props.tab.active,
      behind: tabOf(p) !== props.tab,
    }),
    seen: (v) => !v.behind,
    frame: () => ({
      bars: bars(),
      split: !props.tab.zoomed && total() > 1,
    }),
  });
  const plain = () => all().filter((p) => !p.drawsLater);

  const viewOf = (p: PaneContent): PaneView => ({
    active: () => heldOf(p)?.active ?? p.id === props.tab.active,
    hidden: () => heldOf(p)?.hidden ?? !visible(p),
    leaving: () => heldOf(p) !== undefined,
    place: () => heldOf(p)?.place ?? place(p),
    onFocus: () => {
      if (!heldOf(p)) props.onActivate(p.id);
    },
    focusRef: (f) => (f ? focusers.set(p, f) : focusers.delete(p)),
    onDrawn: () => markDrawn(p, true),
  });

  createEffect(
    on(total, (n, prev) => {
      if (prev === undefined || n >= prev || !hadFocus) return;
      if (el.contains(document.activeElement)) return;
      queueMicrotask(focusActive);
    }),
  );

  const barStyle = ({ node: n, ratio, dir }: Bar) => {
    const grip = Math.max(paneGap(), MIN_GRIP);
    return dir === "right"
      ? {
          left: `calc(${pct(n.x + n.w * ratio)} - ${grip / 2}px)`,
          top: pct(n.y),
          width: `${grip}px`,
          height: pct(n.h),
        }
      : {
          left: pct(n.x),
          top: `calc(${pct(n.y + n.h * ratio)} - ${grip / 2}px)`,
          width: pct(n.w),
          height: `${grip}px`,
        };
  };

  return (
    <section
      class="pane-grid"
      aria-label={props.label}
      data-holding={holding() ? "" : undefined}
      data-split={frame().split ? "" : undefined}
      data-empty={total() === 0 ? "" : undefined}
      ref={el}
      onMouseDown={(e) => {
        // Pane の外（描けるまで隠している Pane と、前の Tab から残している Pane は押せないので、そこも含む）を
        // 押しても、キーの行き先を外さず、今の Pane に向ける
        if (e.target !== el) return;
        e.preventDefault();
        focusActive();
      }}
      onFocusIn={() => (hadFocus = true)}
      onFocusOut={(e) => {
        const to = e.relatedTarget as Node | null;
        if (to && !el.contains(to)) hadFocus = false;
      }}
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
              dragKey() === bar().key || props.litBorder === bar().key
                ? ""
                : undefined
            }
            style={barStyle(bar())}
            onPointerDown={(e) => dragBar(bar(), e)}
            onDblClick={() => props.onBorder?.(bar().key, 0.5)}
          />
        )}
      </Index>
      <Show when={props.tab.zoomed && total() > 1}>
        <p class="pane-others" role="status">
          {props.othersText(total() - 1)}
        </p>
      </Show>
    </section>
  );
}

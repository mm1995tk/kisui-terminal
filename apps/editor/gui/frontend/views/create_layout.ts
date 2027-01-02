import {
  createEffect,
  createMemo,
  createSignal,
  onCleanup,
  type Accessor,
} from "solid-js";

import type { Box } from "../features/geometry.ts";
import type { EditorUi } from "./context.ts";

/** 部品の場所と、その測り直し。 */
export interface Layout extends Pick<
  EditorUi,
  "layout" | "moved" | "region" | "corner" | "room" | "setRegion"
> {
  /** 要素の、画面の左上からの場所。要素が無ければ、広さの無い場所 */
  boxOf(el: HTMLElement | undefined): Box;
  /** el の大きさが変わったら、場所を測り直す。呼んだ部品が外れるまで続ける */
  watch(el: HTMLElement): void;
}

/**
 * root は画面の全体の要素、foot は下の帯の要素（描く前は undefined）。within は、重ねて出すものが root からはみ出してよい要素（欄。
 * 無ければ、root の中に収める）。
 */
export function createLayout(
  root: Accessor<HTMLElement | undefined>,
  foot: Accessor<HTMLElement | undefined>,
  within?: Accessor<HTMLElement>,
): Layout {
  const [layout, setLayout] = createSignal(0);
  const moved = () => setLayout((n) => n + 1);
  const ro = new ResizeObserver(moved);
  onCleanup(() => ro.disconnect());
  const watch = (el: HTMLElement) => {
    ro.observe(el);
    onCleanup(() => ro.unobserve(el));
  };
  const boxOf = (el: HTMLElement | undefined): Box => {
    const o = root()?.getBoundingClientRect();
    if (!el || !o) return { left: 0, top: 0, right: 0, bottom: 0 };
    const r = el.getBoundingClientRect();
    return {
      left: r.left - o.left,
      top: r.top - o.top,
      right: r.right - o.left,
      bottom: r.bottom - o.top,
    };
  };
  const [regionEl, setRegion] = createSignal<HTMLElement>();
  createEffect(() => {
    const el = regionEl();
    if (el) watch(el);
  });
  const region = createMemo(() => (layout(), boxOf(regionEl())));
  const room = createMemo((): Box => {
    layout();
    if (within) return boxOf(within());
    const { right, bottom } = boxOf(root());
    return {
      left: 0,
      top: 0,
      right,
      bottom: bottom - (foot()?.offsetHeight ?? 0),
    };
  });
  return {
    layout,
    moved,
    region,
    corner: within ? room : region,
    room,
    setRegion: (el) => setRegion(el),
    boxOf,
    watch,
  };
}

import { createEffect, on, onCleanup, type Accessor } from "solid-js";

import { throttle } from "#support/ui/behaviors/throttle.ts";
import type { Shares } from "../features/borders.ts";
import type { Box } from "../features/geometry.ts";
import {
  SizeReport,
  sizeMsg,
  type Measured,
  type SizeMsg,
} from "../features/screen_size.ts";
import type { EditorUi } from "./context.ts";
import { SIDE_ROW_PX } from "./side_row.ts";
import { NODE_PX } from "./pane.tsx";

/** 大きさが変わり続けるとき、shj に知らせる間隔（ms）。 */
const SIZE_MS = 80;

/** 大きさを測る要素。 */
export interface SizedEls {
  /** 画面の全体 */
  root: HTMLElement;
  /** 上下の帯を除いた場所 */
  mid: HTMLElement;
  /** kisui のサイドバーに出しているもの */
  outer: HTMLElement | undefined;
}

/**
 * region は今いる区画の中身の場所で、head はその上に空けている高さ。outerWas は、前に測った outer の大きさ：kisui のサイドバーに、別の
 * Pane のものが出ている間は測れないので、それを使う（知らせ直すと、また出したときに、行をもらい直すのを待つ）。
 */
function measure(
  { root, mid, outer }: SizedEls,
  region: Box,
  head: number,
  outerWas: Measured["side"] | undefined,
): Measured {
  const middle = mid.getBoundingClientRect();
  const beside = mid.querySelector(".ed-side")?.getBoundingClientRect();
  const sideWidth = beside?.width ?? 0;
  return {
    all: root.getBoundingClientRect(),
    middle,
    region: region.bottom - region.top - head,
    sideWidth,
    // offset… は、サイドバーを縮めて描く前の値
    side: outer?.isConnected
      ? {
          width: outer.offsetWidth,
          height: outer.offsetHeight,
          row: SIDE_ROW_PX,
        }
      : ((outer && outerWas) ?? {
          width: sideWidth,
          height: middle.height,
          row: NODE_PX,
        }),
  };
}

/** 画面の大きさと境目の位置を、変わるたびに shj に知らせる。つながって最初に知らせた後に、attach を呼ぶ。 */
export function createSizeReport(o: {
  els: () => SizedEls;
  ui: Pick<
    EditorUi,
    "cell" | "layout" | "region" | "headRoom" | "shares" | "send"
  >;
  up: Accessor<boolean>;
  attach: () => void;
}): {
  /** 今の境目の位置（shj に知らせる割合） */
  borders(): Shares;
  /** つながった。大きさを知らせ直す */
  restart(): void;
} {
  const { layout, region, headRoom, shares, send } = o.ui;
  let outerWas: Measured["side"] | undefined;
  const now = (): SizeMsg | undefined => {
    const els = o.els();
    const m = measure(els, region(), headRoom(), outerWas);
    if (els.outer) outerWas = m.side;
    return sizeMsg(m, shares(), o.ui.cell);
  };
  const size = new SizeReport(send, o.attach);
  const report = throttle(() => {
    if (o.up()) size.tell(now());
  }, SIZE_MS);
  onCleanup(() => report.cancel());
  createEffect(on([layout, headRoom, shares], () => report(), { defer: true }));
  return {
    borders: () => now()?.borders ?? {},
    restart: () => {
      size.reset();
      report();
    },
  };
}

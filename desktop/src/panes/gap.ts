// Pane どうしのすき間（px）。設定ファイルの `[gui.panes] gap` で変えられる。
// 起動のときと、設定の画面で変えたときに、index.tsx が読んで決める。CSS は変数 --pane-gap（tokens.css）で同じ値を使い、
// 角の丸みもそこから決まる。大きさの計算（サイドバーの幅の上限・Pane の位置）は paneGap() を読む。

import { createSignal } from "solid-js";

/** 設定に書いていないときのすき間。tokens.css の --pane-gap と同じ値（tools/checks/window/pane_gap.ts が確かめる）。 */
export const DEFAULT_PANE_GAP = 6;

const [gap, setGap] = createSignal(DEFAULT_PANE_GAP);

/** 今のすき間（px）。変わると、Pane の並びを計算し直す。 */
export const paneGap = gap;

/** Pane の角の丸みの、元の大きさ（px）。tokens.css の --radius-18 と同じ。 */
export const PANE_RADIUS = 18;

/** 今の Pane の角の丸み（px）。すき間が狭ければ小さくし、無ければ丸めない。tokens.css の --pane-radius と同じ決まり。 */
export const paneRadius = (): number => Math.min(PANE_RADIUS, gap() * 9);

/** すき間を決める。root は、CSS の変数を置く要素（document.documentElement）。 */
export function setPaneGap(px: number, root: HTMLElement): void {
  setGap(px);
  root.style.setProperty("--pane-gap", `${px}px`);
}

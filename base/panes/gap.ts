// Pane どうしのすき間（px）。設定ファイルの `[gui.panes] gap` で変えられる。
// 起動のときに index.tsx が 1 回だけ読んで決める（画面の言葉と同じ）。CSS は変数 --pane-gap（tokens.css）で同じ値を使い、
// 角の丸みもそこから決まる。大きさの計算（サイドバーの幅の上限・Pane の位置）は paneGap() を読む。

/** 設定に書いていないときのすき間。tokens.css の --pane-gap と同じ値（paneGap.test.ts が確かめる）。 */
export const DEFAULT_PANE_GAP = 6;

let gap = DEFAULT_PANE_GAP;

/** 今のすき間（px）。 */
export const paneGap = (): number => gap;

/** Pane の角の丸みの、元の大きさ（px）。tokens.css の --radius-18 と同じ。 */
export const PANE_RADIUS = 18;

/** 今の Pane の角の丸み（px）。すき間が狭ければ小さくし、無ければ丸めない。tokens.css の --pane-radius と同じ決まり。 */
export const paneRadius = (): number => Math.min(PANE_RADIUS, gap * 9);

/** すき間を決める。root は、CSS の変数を置く要素（document.documentElement）。 */
export function setPaneGap(px: number, root: HTMLElement): void {
  gap = px;
  root.style.setProperty("--pane-gap", `${px}px`);
  // すき間が無ければ、Pane は角が四角くなる。グリッドの面の丸い角からはみ出す分を切る（layout.css など）
  root.toggleAttribute("data-pane-flush", px === 0);
}

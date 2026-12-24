// Pane どうしと、Pane と Window の端の間のすき間（px）。設定ファイルの `[gui.panes] gap` で変えられる。
// 起動のときに index.tsx が 1 回だけ読んで決める（画面の言葉と同じ）。CSS は変数 --pane-gap（tokens.css）で同じ値を使い、
// 角の丸みもそこから決まる。大きさの計算（サイドバーの幅の上限・Pane の位置）は paneGap() を読む。

/** 設定に書いていないときのすき間。tokens.css の --pane-gap と、config.rs の PANE_GAP_DEFAULT と同じ値。 */
export const DEFAULT_PANE_GAP = 8;

let gap = DEFAULT_PANE_GAP;

/** 今のすき間（px）。 */
export const paneGap = (): number => gap;

/** すき間を決める。root は、CSS の変数を置く要素（document.documentElement）。 */
export function setPaneGap(px: number, root: HTMLElement): void {
  gap = px;
  root.style.setProperty("--pane-gap", `${px}px`);
}

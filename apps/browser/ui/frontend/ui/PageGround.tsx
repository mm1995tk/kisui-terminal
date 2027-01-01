// 内蔵ブラウザのページのすぐ後ろの地。Pane の地はいつも暗いが、ここだけは、ページの地の色（native 側が知らせる）で塗る。
// Window の大きさを変える間、ページの枠（子の webview）が画面より 1 コマ遅れることがあり、その間だけ、ページの端の外にここが見える。
// ページと同じ形にして、止まっている間は、ページの後ろにちょうど隠れるようにする。
import { Show, type JSX } from "solid-js";

import "./page-ground.css";

/** ページの後ろの地。 */
export function PageGround(props: {
  /** ページの地の色（CSS の色）。ページを見せていない間と、まだ分からない間は undefined（塗らない） */
  color: string | undefined;
  /** ページの上に URL バーがあるか（Main Window）。無ければ、ページは Pane いっぱい */
  bar?: boolean;
  /** Window にこのページだけか（Window いっぱいに出す。角も丸めない） */
  alone?: boolean;
}): JSX.Element {
  return (
    <Show when={props.color}>
      {(ground) => (
        <div
          class="page-ground"
          data-bar={props.bar ? "" : undefined}
          data-alone={props.alone ? "" : undefined}
          style={{ background: ground() }}
        />
      )}
    </Show>
  );
}

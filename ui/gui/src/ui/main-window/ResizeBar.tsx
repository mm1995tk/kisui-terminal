// Resize bar（#706）。リサイズモードに入っている間、右の欄の下の真ん中に出し、何を動かしているかと今効くキーを見せる。
// 効かないキーは出さない（Key footer と同じ決まり）。中身の決まりは resizeBar.ts、見た目の決まりは layout.css の .resize-bar。
import type { JSX } from "solid-js";

import { KeyHints } from "../components/KeyHints.tsx";
import { resizeBarContent, type ResizeBarState } from "./resizeBar.ts";

/** Resize bar。 */
export function ResizeBar(props: { state: ResizeBarState }): JSX.Element {
  const c = () => resizeBarContent(props.state);
  return (
    <div class="resize-bar" role="status">
      <div class="resize-bar-head">
        <strong>{c().title}</strong>
        <span class="resize-bar-what">{c().what}</span>
      </div>
      <KeyHints items={c().hints} />
    </div>
  );
}

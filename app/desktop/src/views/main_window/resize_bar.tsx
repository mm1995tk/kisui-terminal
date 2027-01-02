// Resize bar（#706）。リサイズモードに入っている間、右の欄の下の真ん中に出し、何を動かしているかと今効くキーを見せる。
// 効かないキーは出さない（Key footer と同じ決まり）。中身の決まりは resize_bar-hints.ts、見た目の決まりは layout.css の .resize-bar。
import type { JSX } from "solid-js";

import { KeyHints } from "#support/ui/components/key_guide/key_guide.tsx";
import { resizeBarContent, type ResizeBarState } from "./resize_bar-hints.ts";
import { glass } from "#support/ui/components/glass/glass.tsx";

/**
 * Resize bar。overPage のときは、内蔵ブラウザのページ（子の webview）の上に重なる印（data-overlay）を付ける
 * （付けないとページの下に隠れる。CopiedToast と同じ）。
 */
export function ResizeBar(props: {
  state: ResizeBarState;
  overPage?: boolean;
}): JSX.Element {
  const c = () => resizeBarContent(props.state);
  return (
    <div
      class="resize-bar"
      {...glass("float", "small")}
      role="status"
      data-overlay={props.overPage ? "" : undefined}
    >
      <div class="resize-bar-head">
        <strong>{c().title}</strong>
        <span class="resize-bar-what">{c().what}</span>
      </div>
      <KeyHints items={c().hints} />
    </div>
  );
}

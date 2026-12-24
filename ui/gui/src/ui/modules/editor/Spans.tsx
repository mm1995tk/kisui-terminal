import { createEffect, type JSX } from "solid-js";

import type { Slice, Span } from "../../../features/editor/wire.ts";
import { useEditorUi } from "./context.ts";

/** 色の付いた文字の並び。 */
export function Spans(props: {
  spans: Slice<Span> | undefined;
  class?: string;
}): JSX.Element {
  const ui = useEditorUi();
  let el!: HTMLSpanElement;
  createEffect(() => el.replaceChildren(...ui.spans().all(props.spans)));
  return <span class={props.class} ref={el} />;
}

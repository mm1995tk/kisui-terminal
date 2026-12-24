import {
  createMemo,
  createSignal,
  onCleanup,
  onMount,
  type JSX,
} from "solid-js";

import { fitBar } from "../../../features/editor/bar.ts";
import type { Bar } from "../../../features/editor/wire.ts";
import { useEditorUi } from "./context.ts";
import { Spans } from "./Spans.tsx";
import { colorOf } from "./spans.ts";

/** 1 行の帯：見出し、状態行、差分モードの上の行。lit なら、つかんでいる境目の色にする。 */
export function BarView(props: {
  bar: Bar;
  class?: string;
  lit?: boolean;
}): JSX.Element {
  const ui = useEditorUi();
  let el!: HTMLDivElement;
  const [cols, setCols] = createSignal(0);
  onMount(() => {
    const ro = new ResizeObserver(([e]) =>
      setCols(Math.floor(e!.contentRect.width / ui.cell.w + 0.01)),
    );
    ro.observe(el);
    onCleanup(() => ro.disconnect());
  });
  const fitted = createMemo(() =>
    cols() > 0 ? fitBar(props.bar, cols()) : { left: [], right: [] },
  );
  const onPress = (e: PointerEvent) => {
    const act = (e.target as HTMLElement).closest<HTMLElement>("[data-do]");
    if (e.button === 0 && act) ui.send({ t: "do", do: act.dataset.do! });
  };
  return (
    <div
      ref={el}
      class={`ed-bar ${props.class ?? ""}`}
      onPointerDown={onPress}
      data-lit={props.lit ? "" : undefined}
      style={{ background: colorOf(ui.spans().colors, props.bar.bg) }}
    >
      <Spans spans={fitted().left} />
      <Spans spans={fitted().right} />
    </div>
  );
}

import { createSignal, type JSX } from "solid-js";

import type { Border } from "../../../features/editor/wire.ts";
import { useEditorUi } from "./context.ts";

/** 境目を動かしていないときの、前の部分の割合。サイドバーは、CSS で幅の上限と下限を決める。 */
export const DEFAULT_SHARE: Readonly<Record<Border, number>> = {
  side: 0.2,
  tree: 0.7,
  panes: 0.5,
  preview: 0.5,
  diff: 0.5,
  search: 0.5,
};

/** 2 つに分けた場所。境目はドラッグで動き、ダブルクリックで元に戻る。位置は境目の名前ごとに覚える。 */
export function SplitPane(props: {
  border: Border;
  down?: boolean;
  /** 前の部分が無い。後の部分だけを出す（部品は作り直さない） */
  alone?: boolean;
  first: JSX.Element;
  second: JSX.Element;
  /** 境目をつかんでいる間、知らせる */
  onGrab?: (on: boolean) => void;
}): JSX.Element {
  const ui = useEditorUi();
  let host!: HTMLDivElement;
  const [held, setHeld] = createSignal(false);
  const share = () => ui.shares()[props.border];

  const grab = (e: PointerEvent) => {
    if (e.button !== 0) return;
    const bar = e.currentTarget as HTMLElement;
    e.preventDefault();
    e.stopPropagation();
    bar.setPointerCapture(e.pointerId);
    const box = host.getBoundingClientRect();
    const size = props.down ? box.height : box.width;
    const at = (ev: PointerEvent) =>
      props.down ? ev.clientY - box.top : ev.clientX - box.left;
    // 境目のどこをつかんでも、つかんだ所がポインタに付いてくるようにする
    const first = host.firstElementChild!.getBoundingClientRect();
    const off = at(e) - (props.down ? first.height : first.width);
    const hold = (on: boolean) => {
      setHeld(on);
      props.onGrab?.(on);
    };
    hold(true);
    const move = (ev: PointerEvent) => {
      if (size > 0)
        ui.setShare(
          props.border,
          Math.max(0.01, Math.min(0.99, (at(ev) - off) / size)),
        );
    };
    const end = () => {
      hold(false);
      bar.removeEventListener("pointermove", move);
      bar.removeEventListener("pointerup", end);
      bar.removeEventListener("pointercancel", end);
    };
    bar.addEventListener("pointermove", move);
    bar.addEventListener("pointerup", end);
    bar.addEventListener("pointercancel", end);
  };

  const percent = () => (share() ?? DEFAULT_SHARE[props.border]) * 100;
  return (
    <div
      class="ed-split"
      ref={host}
      data-border={props.border}
      data-alone={props.alone ? "" : undefined}
      data-down={props.down ? "" : undefined}
      data-moved={share() === undefined ? undefined : ""}
      style={{ "--ed-share": `${percent()}%` }}
    >
      <div class="ed-part">{props.first}</div>
      <div
        class="ed-border"
        role="separator"
        aria-orientation={props.down ? "horizontal" : "vertical"}
        aria-valuenow={Math.round(percent())}
        data-held={held() ? "" : undefined}
        onPointerDown={grab}
        onDblClick={() => ui.setShare(props.border, undefined)}
      />
      <div class="ed-part">{props.second}</div>
    </div>
  );
}

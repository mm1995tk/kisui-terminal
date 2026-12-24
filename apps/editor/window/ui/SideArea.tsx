import { onMount, Show, type JSX } from "solid-js";
import { Portal } from "solid-js/web";

import type { View } from "../features/wire.ts";
import { InSidebar } from "./context.ts";
import { Shape } from "./Panes.tsx";
import { noWebMenu } from "./press.ts";

/** shj のサイドバーの中身（ファイルツリーと変更の一覧）を、編集の場所の隣に出す。 */
export function SideArea(props: { view: View }): JSX.Element {
  return (
    <div class="ed-side">
      <Shape view={props.view} />
    </div>
  );
}

/** 同じものを、kisui のサイドバーの place に出す。 */
export function OuterSide(props: {
  place: HTMLElement;
  view: View | null;
  /** 色（--ed-…）。Pane の要素の外に描くので、もう一度付ける */
  vars: Record<string, string>;
  ref: (el: HTMLElement) => void;
  /** 中を押した（部品が受けるより前） */
  onPress: (e: PointerEvent) => void;
}): JSX.Element {
  let el!: HTMLDivElement;
  onMount(() => {
    el.addEventListener("pointerdown", props.onPress, true);
    props.ref(el);
  });
  return (
    <Portal mount={props.place}>
      <div
        class="ed-side ed-outer"
        ref={el}
        style={props.vars}
        onContextMenu={noWebMenu}
      >
        <InSidebar.Provider value={true}>
          <Show when={props.view}>{(v) => <Shape view={v()} />}</Show>
        </InSidebar.Provider>
      </div>
    </Portal>
  );
}

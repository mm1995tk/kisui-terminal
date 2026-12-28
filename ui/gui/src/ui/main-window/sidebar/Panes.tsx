// サイドバーの、タブの段の下の部分。キーを向けている Pane の App に、描く場所を渡す（中身は App が描く）。
import { onCleanup, onMount, Show, type JSX } from "solid-js";

import type { Handlers } from "./handlers.ts";
import { SideHead } from "./SideHead.tsx";

/** タブの段の下の部分。タブの段との境目をつかむ所・どの Pane のものかの見出し・App が自分のものを描く場所（ui/gui/src/panes/app.ts の PaneSidebar）を置く。 */
export function Panes(
  props: Pick<Handlers, "appSide" | "onTabsResize" | "onTabsResizeReset">,
): JSX.Element {
  let place!: HTMLDivElement;
  onMount(() => props.appSide?.setPlace(place));
  onCleanup(() => props.appSide?.setPlace(undefined));
  return (
    <div class="panes">
      <div class="tabs-border">
        <div
          class="tabs-resizer"
          data-border="tabs"
          aria-hidden="true"
          onPointerDown={(e) => props.onTabsResize?.(e)}
          onDblClick={() => props.onTabsResizeReset?.()}
        />
      </div>
      <Show when={props.appSide?.heading()}>
        {(h) => <SideHead heading={h()} />}
      </Show>
      <div class="app-side" ref={place} />
    </div>
  );
}

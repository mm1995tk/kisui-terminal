// サイドバーの下の面。キーを向けている Pane の App に、描く場所を渡す（中身も地の色も App が決める）。右の Pane と同じ縁・角で、上の面（タブの一覧）とは、
// Pane どうしと同じすき間で分ける。面のガラスは、Window の地（views/modules/window_ground/）が描くので、下の面の高さをそこへ伝える。
import { onCleanup, onMount, Show, type JSX } from "solid-js";

import {
  forgetLowerHeight,
  tellLowerHeight,
} from "../../modules/window_ground/lower_height.ts";
import type { Handlers } from "./handlers.ts";
import { SideHead } from "./side_head.tsx";

/** サイドバーの下の面。上の面との境目をつかむ所・どの Pane のものかの見出し・App が自分のものを描く場所（app/desktop/src/panes/app.ts の PaneSidebar）を置く。 */
export function Panes(
  props: Pick<Handlers, "appSide" | "onTabsResize" | "onTabsResizeReset">,
): JSX.Element {
  let place!: HTMLDivElement;
  let panel!: HTMLDivElement;
  onMount(() => {
    props.appSide?.setPlace(place);
    const app = panel.closest<HTMLElement>(".app");
    if (!app) return;
    const tell = () => tellLowerHeight(app);
    tell();
    const size = new ResizeObserver(tell);
    size.observe(panel);
    onCleanup(() => {
      size.disconnect();
      forgetLowerHeight(app);
    });
  });
  onCleanup(() => props.appSide?.setPlace(undefined));
  return (
    <div class="panes">
      <div
        class="pane-bar tabs-resizer"
        data-dir="down"
        data-border="tabs"
        aria-hidden="true"
        onPointerDown={(e) => props.onTabsResize?.(e)}
        onDblClick={() => props.onTabsResizeReset?.()}
      />
      <div class="side-panel" ref={panel}>
        <Show when={props.appSide?.heading()}>
          {(h) => <SideHead heading={h()} />}
        </Show>
        <div class="app-side" ref={place} />
      </div>
    </div>
  );
}

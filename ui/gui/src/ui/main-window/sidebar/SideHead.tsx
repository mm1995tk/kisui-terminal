// サイドバーの、App が出すもの（ファイルの木など）の上の見出し。どの Pane のものかを、並びの中の場所の図・マシン・App の付けた名前で出す。
// 形は、Pane の上の端の帯（PaneHead.tsx）と同じ。
// 出すのは、同じ Tab に、サイドバーに出すものを持つ Pane が 2 つ以上あるときだけ（appSide.ts の heading）。
import { For, Show, type JSX } from "solid-js";

import { T } from "../../../i18n/index.ts";
import { glass } from "#ui-kit/components/Glass.tsx";
import { glassBarRef } from "#ui-kit/components/glassBars.ts";
import { MachineMark } from "../../modules/pane-head/PaneHead.tsx";
import type { SideHeading } from "./appSide.ts";
import { paneSpots, SPOTS } from "./paneSpots.ts";

/** App が出すものの上の見出し。 */
export function SideHead(props: { heading: SideHeading }): JSX.Element {
  const where = () => {
    const ids = [...props.heading.rects.keys()];
    return T("sidebar.sidePane", {
      n: ids.indexOf(props.heading.pane) + 1,
      total: ids.length,
    });
  };
  return (
    <div
      class="pane-head side-head"
      ref={glassBarRef}
      {...glass("bar")}
      style={
        props.heading.machine
          ? { "--machine-color": props.heading.machine.color }
          : undefined
      }
    >
      <svg
        class="side-head-spots"
        width={SPOTS.width}
        height={SPOTS.height}
        role="img"
        aria-label={where()}
      >
        <title>{where()}</title>
        <For each={paneSpots(props.heading.rects)}>
          {(s) => (
            <rect
              x={s.x}
              y={s.y}
              width={s.w}
              height={s.h}
              rx="1.5"
              data-shown={s.id === props.heading.pane ? "" : undefined}
            />
          )}
        </For>
      </svg>
      <Show when={props.heading.machine}>
        {(m) => <MachineMark machine={m()} />}
      </Show>
      <span class="side-head-name" title={props.heading.name}>
        {props.heading.name}
      </span>
    </div>
  );
}

import { For, Show, type JSX } from "solid-js";

import { textOf } from "../../features/list-parts.ts";
import { guideGrid, GUIDE_PX, listsOf } from "../../features/popups.ts";
import type { Popup } from "../../../schema/wire.ts";
import { Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import { useEditorUi } from "../context.ts";
import { Keys } from "../keys.tsx";

/** 枠と見出しが、一覧の周りに取る広さ（px）。 */
const AROUND = { width: 60, height: 80 } as const;

/** 次に押せるキーの一覧。Space の案内と、今いる所のキーの一覧。 */
export function KeyGuide(props: { popup: Popup }): JSX.Element {
  const ui = useEditorUi();
  const items = () => listsOf(props.popup.body)[0]?.items ?? [];
  const grid = () => {
    // 置く箱と同じ広さで数える（popup_layer.tsx の Placed）。SQL の欄では、欄ではなく、その外まで使える
    const r = ui.corner();
    return guideGrid(
      items().length,
      r.right - r.left - AROUND.width,
      r.bottom - r.top - AROUND.height,
    );
  };
  return (
    <>
      <header class="ed-popup-title">
        <Show
          when={props.popup.from}
          fallback={<span>{props.popup.title?.trim()}</span>}
        >
          {(from) => (
            <>
              <Keys text={from().key ?? ""} />
              <span>{from().name}</span>
            </>
          )}
        </Show>
      </header>
      <ul
        class="ed-guide-keys"
        style={{
          "grid-template-rows": `repeat(${grid().rows}, ${GUIDE_PX.row}px)`,
          "grid-template-columns": `repeat(${grid().cols}, auto)`,
        }}
      >
        <For each={items()}>
          {(it) => (
            <li data-group={it.group ? "" : undefined}>
              <span>
                <Kbd>{it.key ?? ""}</Kbd>
              </span>
              <span class="ed-name">
                {textOf(it.label)}
                {it.group ? " ›" : ""}
              </span>
            </li>
          )}
        </For>
      </ul>
    </>
  );
}

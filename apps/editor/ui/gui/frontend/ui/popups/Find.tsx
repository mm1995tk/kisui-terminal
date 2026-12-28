import { For, Show, type JSX } from "solid-js";

import { textOf } from "../../features/listParts.ts";
import { listsOf } from "../../features/popups.ts";
import type { Popup } from "../../../schema/wire.ts";
import { FieldView } from "../FieldView.tsx";
import { Icon } from "../Icon.tsx";
import { Keys } from "../Keys.tsx";
import { hintsOf, Toggles, usePick } from "./parts.tsx";

/** ファイル内検索。中身の並びは、条件・決めるキー・前後の一致への矢印の順。 */
export function Find(props: { popup: Popup }): JSX.Element {
  const lists = () => listsOf(props.popup.body);
  const [pickKey, pickArrow] = [usePick("find", 1), usePick("find", 2)];
  const count = () => {
    const v = props.popup.body?.find((v) => v.kind === "text");
    return v?.kind === "text" ? textOf(v.lines?.[0]?.t).trim() : "";
  };
  return (
    <>
      <div class="ed-find-line">
        <div class="ed-well ed-input" data-focused="">
          <Icon name="search" />
          <Show when={props.popup.fields?.[0]}>
            {(f) => <FieldView field={f()} />}
          </Show>
          <span class="ed-count">{count()}</span>
        </div>
        <For each={lists()[2]?.items}>
          {(it, i) => (
            <span
              class="ed-tool"
              onPointerDown={(e) => pickArrow(lists()[2]!, i(), e)}
            >
              <Icon name={it.key === "↑" ? "up" : "down"} />
            </span>
          )}
        </For>
      </div>
      <div class="ed-find-line">
        <Toggles view={lists()[0]} name="find" list={0} />
        <span class="ed-end ed-hints">
          <For each={hintsOf(lists()[1])}>
            {(h, i) => (
              <span
                class="ed-hint"
                data-press=""
                onPointerDown={(e) => pickKey(lists()[1]!, i(), e)}
              >
                <Keys text={h.key ?? ""} />
                {h.name}
              </span>
            )}
          </For>
        </span>
      </div>
    </>
  );
}

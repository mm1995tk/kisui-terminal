import { For, Show, type JSX } from "solid-js";

import { typeWords } from "../../features/list-parts.ts";
import { listsOf } from "../../features/popups.ts";
import type { Popup } from "../../../schema/wire.ts";
import { T } from "../../i18n/index.ts";
import { useEditorUi } from "../context.ts";
import { Hints } from "../keys.tsx";
import { Kind, Matched, Rows } from "./parts.tsx";

/** 補完の候補：種類の印、名前、型。 */
export function Completion(props: { popup: Popup }): JSX.Element {
  const { field } = useEditorUi();
  return (
    <Show when={listsOf(props.popup.body)[0]}>
      {(v) => (
        <>
          <Rows
            view={v()}
            name="completion"
            row={(it) => (
              <>
                <Kind kind={it.kind ?? ""} />
                <Matched class="ed-name" spans={it.label} />
                <span class="ed-sub">{typeWords(it)}</span>
              </>
            )}
          />
          <Show when={field}>
            <div class="ed-popup-foot">
              <Hints
                items={[
                  { key: "Tab", name: T("field.keys.accept") },
                  { key: "Esc", name: T("field.keys.close") },
                ]}
              />
            </div>
          </Show>
        </>
      )}
    </Show>
  );
}

/** 引数の案内。今の引数を目立たせる。 */
export function Signature(props: { popup: Popup }): JSX.Element {
  const lines = () => {
    const v = props.popup.body?.[0];
    return v?.kind === "text" ? v.lines : [];
  };
  return (
    <div class="ed-signature ed-selectable">
      <For each={lines()}>{(l) => <Matched class="ed-line" spans={l.t} />}</For>
    </div>
  );
}

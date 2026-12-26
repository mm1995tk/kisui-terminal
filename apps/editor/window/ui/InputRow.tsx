import { For, Show, type JSX } from "solid-js";

import type { Popup } from "../features/wire.ts";
import { LabeledField } from "./FieldView.tsx";

/** 状態行の所に、1 行に置く入力欄（コマンド行）。 */
export function InputRow(props: { popup: Popup }): JSX.Element {
  return (
    <div class="ed-input-row ed-popup" data-name={props.popup.name}>
      <For each={props.popup.fields}>{(f) => <LabeledField field={f} />}</For>
      <Show when={props.popup.hint}>
        <span class="ed-hint">{props.popup.hint}</span>
      </Show>
    </div>
  );
}

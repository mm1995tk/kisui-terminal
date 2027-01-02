import { For, Show, type JSX } from "solid-js";

import { keyWays } from "../features/key_names.ts";
import type { Hint, Slice } from "../../schema/wire.ts";
import { Kbd } from "#support/ui/components/key_guide/key_guide.tsx";

/** キーの案内 text（"Ctrl+S / Space b s"）を、キーの印で並べる。 */
export function Keys(props: { text: string }): JSX.Element {
  return (
    <span class="ed-keys">
      <For each={keyWays(props.text)}>
        {(way) => (
          <span class="ed-way">
            <For each={way.keys}>{(k) => <Kbd>{k}</Kbd>}</For>
            <Show when={way.where}>
              <span class="ed-where">{way.where}</span>
            </Show>
          </span>
        )}
      </For>
    </span>
  );
}

/** キーと、それがすることの並び。入りきらないものは、項目ごと出さない。 */
export function Hints(props: { items: Slice<Hint> | undefined }): JSX.Element {
  return (
    <span class="ed-hints">
      <For each={props.items}>
        {(h) => (
          <span class="ed-hint">
            <Keys text={h.key ?? ""} />
            {h.name}
          </span>
        )}
      </For>
    </span>
  );
}

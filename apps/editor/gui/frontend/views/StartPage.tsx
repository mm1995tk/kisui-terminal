import { For, type JSX } from "solid-js";

import type { Start } from "../../schema/wire.ts";
import { Keys } from "./Keys.tsx";

/** ファイルを開く前の画面：名前と、始めるためのキー。 */
export function StartPage(props: { start: Start }): JSX.Element {
  return (
    <div class="ed-start">
      <h2>{props.start.title}</h2>
      <dl>
        <For each={props.start.keys}>
          {(h) => (
            <>
              <dt>{h.name}</dt>
              <dd>
                <Keys text={h.key ?? ""} />
              </dd>
            </>
          )}
        </For>
      </dl>
    </div>
  );
}

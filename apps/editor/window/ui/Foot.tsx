import { For, Show, type JSX } from "solid-js";

import type { Bar, Popup } from "../features/wire.ts";
import { BarView } from "./BarView.tsx";
import { InputRow } from "./InputRow.tsx";
import { ListBody } from "./ListBody.tsx";

/** 画面の下の帯。最後の帯が状態行で、コマンド行を開いている間は、そこに入力欄を出す（状態行で確かめることが無ければ）。 */
export function Foot(props: {
  bars: readonly Bar[];
  cmdline: Popup | undefined;
  confirm: Popup | undefined;
  ref: (el: HTMLElement) => void;
}): JSX.Element {
  const status = () => props.bars.at(-1);
  return (
    <div class="ed-foot" ref={props.ref}>
      <For each={props.bars.slice(0, -1)}>{(b) => <BarView bar={b} />}</For>
      <Show
        when={!props.confirm && props.cmdline}
        fallback={<Show when={status()}>{(b) => <BarView bar={b()} />}</Show>}
      >
        {(p) => <InputRow popup={p()} />}
      </Show>
      <Show when={props.confirm}>{(p) => <Confirm popup={p()} />}</Show>
    </div>
  );
}

/** 状態行での確認の答え（y・n）。問いの文は、状態行が出している。押しても答えられる。答えに説明があれば、状態行の上に出す。 */
function Confirm(props: { popup: Popup }): JSX.Element {
  return (
    <For each={props.popup.body}>
      {(v, i) =>
        v.kind === "list" ? (
          <div
            class="ed-popup ed-confirm"
            data-said={v.items?.some((it) => it.label?.length) ? "" : undefined}
          >
            <ListBody view={v} name="confirm" index={i()} />
          </div>
        ) : null
      }
    </For>
  );
}

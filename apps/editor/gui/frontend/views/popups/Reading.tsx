// 文章を読んで、キーで答えるもの：レビューのコメント、コメントを書く欄、AI の指差し・変更の提案・渡す文章、フォルダを信頼するか。
import { For, Show, type JSX } from "solid-js";

import { textOf } from "../../features/listParts.ts";
import { listsOf, moreOf } from "../../features/popups.ts";
import type { Popup, TextView } from "../../../schema/wire.ts";
import { FieldView } from "../FieldView.tsx";
import { Hints } from "../Keys.tsx";
import { PopupText } from "../PopupText.tsx";
import { Foot, keysOf, Matched, Rows, Title } from "./parts.tsx";

const textIn = (p: Popup): TextView | undefined =>
  p.body?.find((v): v is TextView => v.kind === "text");

/** 桁でそろえることのない文。kisui のほかの画面と同じ字で、行は届いたまま並べる。 */
function Prose(props: { view: TextView }): JSX.Element {
  return (
    <div class="ed-sentences ed-selectable">
      <For each={props.view.lines}>
        {(l) => (
          // shj の薄い字の色は、暗い地の上のもの。面の上の薄い字の色に替える
          <div data-dim={l.t?.[0]?.fg === "lineno" ? "" : undefined}>
            <Matched class="" spans={l.t} />
          </div>
        )}
      </For>
    </div>
  );
}

/** 見出しと文章とキーの案内。well なら、文章を、本文と同じ地に置く。prose なら、桁でそろえない文として出す。 */
function Reading(props: {
  popup: Popup;
  well?: boolean;
  prose?: boolean;
}): JSX.Element {
  const text = () => textIn(props.popup);
  return (
    <>
      <Show when={props.popup.title}>
        <Title popup={props.popup} />
      </Show>
      <Show when={text()}>
        {(v) => (
          <div class="ed-reading" classList={{ "ed-preview": !!props.well }}>
            <Show when={props.prose} fallback={<PopupText view={v()} />}>
              <Prose view={v()} />
            </Show>
          </div>
        )}
      </Show>
      <Show when={listsOf(props.popup.body)[0]}>
        {(v) => (
          <Rows
            view={v()}
            name={props.popup.name}
            row={(it) => <Matched class="ed-name" spans={it.label} />}
          />
        )}
      </Show>
      <Foot items={keysOf(props.popup)} end={moreOf(text())} />
    </>
  );
}

/** レビューのコメント。 */
export const Card = (props: { popup: Popup }): JSX.Element => (
  <Reading popup={props.popup} />
);

/** フォルダを信頼するかの問い。 */
export const Trust = (props: { popup: Popup }): JSX.Element => (
  <Reading popup={props.popup} prose />
);

/** AI が頼む変更。 */
export const Proposal = (props: { popup: Popup }): JSX.Element => (
  <Reading popup={props.popup} well />
);

/** AI に渡す文章。 */
export const Context = (props: { popup: Popup }): JSX.Element => (
  <Reading popup={props.popup} well />
);

/** コメントを書く欄と、その見え方。 */
export function Composer(props: { popup: Popup }): JSX.Element {
  return (
    <>
      <Title popup={props.popup} />
      <For each={props.popup.fields}>
        {(f) => (
          <div class="ed-well ed-mono" data-focused="">
            <FieldView field={f} />
          </div>
        )}
      </For>
      <Show when={textIn(props.popup)}>
        {(v) => (
          <>
            <div class="ed-caption">{textOf(v().head?.left).trim()}</div>
            <div class="ed-reading ed-preview">
              <PopupText view={v()} />
            </div>
          </>
        )}
      </Show>
      <Foot items={keysOf(props.popup)} />
    </>
  );
}

/** AI の指差しの吹き出し。行の間に空けてある高さ（文章の行 + 2 行）にちょうど入れるので、見出しとキーを 1 行にまとめる。 */
export function Point(props: { popup: Popup }): JSX.Element {
  return (
    <>
      <Title popup={props.popup}>
        <Hints items={keysOf(props.popup)} />
      </Title>
      <Show when={textIn(props.popup)}>{(v) => <Prose view={v()} />}</Show>
    </>
  );
}

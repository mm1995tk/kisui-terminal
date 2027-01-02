import { createEffect, createMemo, For, on, Show, type JSX } from "solid-js";

import { textOf } from "../../features/list-parts.ts";
import { listsOf, moreOf } from "../../features/popups.ts";
import type { Block, Popup, Section, TextView } from "../../../schema/wire.ts";
import { FieldView } from "../field.tsx";
import { Hints } from "../keys.tsx";
import { Foot, keysOf, Matched, PopupText, Rows, Title } from "./parts.tsx";
import { useEditorUi } from "../context.ts";
import { Icon } from "../icon.tsx";
import { Spans } from "../spans.tsx";

/** ホバー。部分ごとに見出しを付けて、文は枠の幅で折り返す。 */
export function Hover(props: { popup: Popup }): JSX.Element {
  const ui = useEditorUi();
  const view = () => props.popup.body?.[0] as TextView | undefined;
  // スクロールしただけで描き直すと、選んでいる字が外れる
  const sections = createMemo(() => props.popup.sections ?? [], undefined, {
    equals: (a, b) => JSON.stringify(a) === JSON.stringify(b),
  });
  let box!: HTMLDivElement;

  /** shj が数える、上に隠れている行と、隠せる一番多い行 */
  const top = () => view()?.top ?? 0;
  const most = () =>
    Math.max(0, (view()?.total ?? 0) - (view()?.lines?.length ?? 0));
  /** ここから shj に知らせた位置。戻ってきても、動かさない */
  let told: number | undefined;
  // 折り返しが shj と違うので、位置は割合で合わせる
  createEffect(
    on(top, (at) => {
      if (at === told) return;
      told = at;
      const room = box.scrollHeight - box.clientHeight;
      if (most() > 0) box.scrollTop = (at / most()) * room;
    }),
  );
  const onScroll = () => {
    const room = box.scrollHeight - box.clientHeight;
    if (room <= 0) return;
    const at = Math.round((box.scrollTop / room) * most());
    const was = told ?? top();
    if (at === was) return;
    told = at;
    ui.send({ t: "popupScroll", name: "hover", by: at - was });
  };
  createEffect(
    on(
      () => sections().findIndex((s) => s.current),
      (i) => box.children[i]?.scrollIntoView({ block: "nearest" }),
      { defer: true },
    ),
  );

  return (
    <>
      <div class="ed-hover ed-selectable" ref={box} onScroll={onScroll}>
        <For
          each={sections()}
          fallback={
            <Show when={view()}>{(v) => <PopupText view={v()} />}</Show>
          }
        >
          {(s) => <Part section={s} />}
        </For>
      </div>
      <Foot items={keysOf(props.popup)} end={moreOf(view())} />
    </>
  );
}

function Part(props: { section: Section }): JSX.Element {
  const { section } = props;
  return (
    <section data-current={section.current ? "" : undefined}>
      <header data-do={section.focus}>
        {section.title}
        <Show when={section.tag}>{(t) => <Spans spans={[t()]} />}</Show>
        <span class="ed-copy" data-do={section.copy}>
          <Icon name={section.copied ? "check" : "copy"} />
        </span>
      </header>
      <For each={section.blocks}>{(b) => <Paragraph block={b} />}</For>
    </section>
  );
}

function Paragraph(props: { block: Block }): JSX.Element {
  const lines = () => (
    <For each={props.block.lines}>
      {(l) => (
        <div>
          <Spans spans={l} />
        </div>
      )}
    </For>
  );
  return (
    <div
      class={props.block.code ? "ed-well ed-mono" : "ed-prose"}
      data-code={props.block.code ? "" : undefined}
    >
      {lines()}
    </div>
  );
}

// 文章を読んで、キーで答えるもの：レビューのコメント、コメントを書く欄、AI の指差し・変更の提案・渡す文章、フォルダを信頼するか。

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

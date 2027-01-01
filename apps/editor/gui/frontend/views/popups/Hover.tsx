import { createEffect, createMemo, For, on, Show, type JSX } from "solid-js";

import { moreOf } from "../../features/popups.ts";
import type { Block, Popup, Section, TextView } from "../../../schema/wire.ts";
import { useEditorUi } from "../context.ts";
import { Icon } from "../Icon.tsx";
import { PopupText } from "../PopupText.tsx";
import { Spans } from "../Spans.tsx";
import { Foot, keysOf } from "./parts.tsx";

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

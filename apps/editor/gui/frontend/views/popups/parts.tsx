// ポップアップの中で使い回す部品。
import {
  createEffect,
  For,
  Index,
  on,
  onCleanup,
  Show,
  type JSX,
} from "solid-js";

import { kindMark, textOf, toggleParts } from "../../features/listParts.ts";
import type {
  Hint,
  ListItem,
  ListView,
  Popup,
  PopupName,
  Slice,
  Span,
} from "../../../schema/wire.ts";
import { Kbd } from "#ui-kit/components/key-guide/KeyHints.tsx";
import { scrollSelectedIntoView } from "#ui-kit/behaviors/scrollSelected.ts";
import { useEditorUi } from "../context.ts";
import { Hints } from "../Keys.tsx";

/** 項目を押したことを shj に知らせる関数。list は、ポップアップの中の何番目の並びか。 */
export function usePick(name: PopupName, list: number) {
  const { send } = useEditorUi();
  return (view: ListView, i: number, e: PointerEvent) => {
    if (e.button !== 0) return;
    e.preventDefault();
    const clicks = Math.max(1, e.detail);
    send({ t: "item", name, list, row: view.top + i, clicks });
  };
}

/** 選んだ項目が替わったら、見える所まで動かす。row は、選んだ項目の要素を返す。 */
export function followActive(
  view: () => ListView,
  row: (active: number) => Element | null | undefined,
): void {
  createEffect(
    on(
      () => (view().active < 0 ? -1 : view().top + view().active),
      (at) => {
        if (at < 0) return;
        // 並びを描き終えてから動かす
        const frame = requestAnimationFrame(() =>
          scrollSelectedIntoView(row(view().active) as HTMLElement | undefined),
        );
        onCleanup(() => cancelAnimationFrame(frame));
      },
    ),
  );
}

/** 縦に並べた項目。row は、1 行の中身。 */
export function Rows(props: {
  view: ListView;
  name: PopupName;
  row: (item: ListItem) => JSX.Element;
}): JSX.Element {
  const pick = usePick(props.name, 0);
  let host!: HTMLDivElement;
  followActive(
    () => props.view,
    (i) => host.children[i],
  );
  return (
    <div class="ed-items" role="listbox" ref={host}>
      <Index
        each={props.view.items}
        fallback={<div class="ed-empty">{props.view.empty?.trim()}</div>}
      >
        {(it, i) => (
          <div
            class="ed-item"
            role="option"
            aria-selected={i === props.view.active}
            onPointerDown={(e) => pick(props.view, i, e)}
          >
            {props.row(it())}
          </div>
        )}
      </Index>
    </div>
  );
}

/** 名前。打った字に合った所を目立たせる。 */
export function Matched(props: {
  class: string;
  spans: Slice<Span> | undefined;
}): JSX.Element {
  return (
    <span class={props.class}>
      <For each={props.spans}>
        {(s) => (
          <Show when={s.fg === "palette.hi" || s.bg === "match"} fallback={s.s}>
            <mark class="ed-match">{s.s}</mark>
          </Show>
        )}
      </For>
    </span>
  );
}

/** 記号の種類の印。 */
export function Kind(props: { kind: string }): JSX.Element {
  const mark = () => kindMark(props.kind);
  return (
    <span class="ed-kind" data-tone={mark().tone} title={props.kind}>
      {mark().sign}
    </span>
  );
}

/** 効くキー。分けて送らない古い shj では、案内の文。 */
export const keysOf = (p: Popup): Slice<Hint> =>
  p.keys ?? (p.hint?.trim() ? [{ name: p.hint.trim() }] : null);

/** 並びの項目を、キーの案内にする。 */
export const hintsOf = (v: ListView | undefined): Hint[] =>
  (v?.items ?? []).map((it) => ({ key: it.key, name: textOf(it.label) }));

/** 見出し。end は、右端に出すもの。 */
export function Title(props: {
  popup: Popup;
  children?: JSX.Element;
}): JSX.Element {
  return (
    <header class="ed-popup-title">
      <span>{props.popup.title?.trim()}</span>
      <Show when={props.popup.more?.trim()}>
        {(m) => <span class="ed-count">{m()}</span>}
      </Show>
      {props.children}
    </header>
  );
}

/** 下のキーの案内。入りきらない項目は出さない。 */
export function Foot(props: {
  items: Slice<Hint> | undefined;
  /** 文章のどこを出しているか */
  end?: string;
}): JSX.Element {
  return (
    <footer class="ed-popup-foot">
      <Hints items={props.items} />
      <Show when={props.end}>
        <span class="ed-count">{props.end}</span>
      </Show>
    </footer>
  );
}

/** 検索の条件。入っているものを明るくする。list は、ポップアップの中の何番目の並びか。 */
export function Toggles(props: {
  view: ListView | undefined;
  name: PopupName;
  list: number;
}): JSX.Element {
  const pick = usePick(props.name, props.list);
  return (
    <div class="ed-toggles">
      <For each={props.view?.items}>
        {(it, i) => {
          const parts = toggleParts(textOf(it.label));
          return (
            <span
              class="ed-toggle"
              role="checkbox"
              aria-checked={it.toggle === "on"}
              onPointerDown={(e) => pick(props.view!, i(), e)}
            >
              <b>{parts.sign}</b>
              {parts.name}
              <Kbd>{it.key ?? ""}</Kbd>
            </span>
          );
        }}
      </For>
    </div>
  );
}

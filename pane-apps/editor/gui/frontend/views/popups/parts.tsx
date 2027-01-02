// ポップアップの中で使い回す部品。
import {
  createEffect,
  createMemo,
  For,
  Index,
  on,
  onCleanup,
  Show,
  type JSX,
} from "solid-js";

import { kindMark, textOf, toggleParts } from "../../features/list-parts.ts";
import type {
  Hint,
  Line,
  ListItem,
  ListView,
  Popup,
  PopupName,
  Slice,
  Span,
  TextView,
} from "../../../schema/wire.ts";
import { Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import { scrollSelectedIntoView } from "#support/ui/behaviors/scroll_selected.ts";
import { useEditorUi } from "../context.ts";
import { Hints } from "../keys.tsx";
import { leftOf } from "../../features/popups.ts";
import { inCols } from "../cell_size.ts";
import { rowEl, underEl, type RowLook } from "../row_dom.ts";
import { imageEl } from "../text_surface.ts";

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

/** 行の差分の印。行に付いていなければ、地の色から決める。 */
function signOf(line: Line): string {
  if (line.sign) return line.sign.s;
  if (line.bg === "diff.add.bg") return "+";
  return line.bg === "diff.del.bg" ? "-" : "";
}

/** ポップアップの中の文章。届いた行をそのまま並べる（スクロールは shj が持つ）。見出しは、置く側が描く。 */
export function PopupText(props: { view: TextView }): JSX.Element {
  const ui = useEditorUi();
  let host!: HTMLDivElement;
  const lines = createMemo(() => props.view.lines ?? []);

  createEffect(() => {
    const { view } = props;
    const look: RowLook = {
      spans: ui.spans(),
      cell: ui.cell,
      edit: undefined,
      side: view.side ?? "",
    };
    const digits = view.edit
      ? Math.max(3, String(view.edit.numbers).length)
      : 0;
    // 検索に合った所が見えるように、行をそろえてずらす
    const cols = Math.floor(host.clientWidth / ui.cell.w) - digits - 3;
    const left =
      view.edit && cols > 0
        ? Math.max(0, ...lines().map((l) => leftOf(l.t ?? [], cols)))
        : 0;
    host.replaceChildren(
      ...lines().map((line) => {
        const el = document.createElement("div");
        el.className = "ed-popup-row";
        const under = underEl(line, look);
        const text = rowEl(line, look);
        if (line.rule) el.dataset.rule = "";
        if (view.edit || (view.side === "unified" && line.no >= 0)) {
          const sign = signOf(line);
          const lead = document.createElement("span");
          lead.className = "ed-lead";
          lead.textContent = view.edit
            ? `${(sign ? "" : String(line.no + 1)).padStart(digits)} ${sign || " "} `
            : `${sign || " "} `;
          el.append(lead);
        }
        if (left > 0) text.style.marginLeft = inCols(-left);
        const clip = document.createElement("div");
        clip.className = "ed-popup-line";
        clip.append(text);
        el.append(...(under ? [under] : []), clip);
        // 右端に押せる印のある行（ホバーの見出し）では、残りの全部が先頭の印になる
        const first = line.right?.length && line.t?.[0]?.do;
        if (first) el.dataset.do = first;
        return el;
      }),
      ...(view.images ?? []).flatMap((im) => {
        ui.imagesRev();
        if (ui.store.wantsImage(im.blob)) ui.send({ t: "blob", blob: im.blob });
        const src = ui.store.image(im.blob);
        const row = im.row - (view.top ?? 0);
        return src ? [imageEl({ ...im, row }, src, ui.cell)] : [];
      }),
    );
  });

  return (
    <div
      class="ed-popup-text ed-selectable ed-mono"
      data-fit={props.view.cols ? "" : undefined}
      // 左右に 1 桁ずつ空ける
      style={{
        width: props.view.cols ? inCols(props.view.cols + 2) : undefined,
      }}
    >
      <div class="ed-popup-rows" ref={host} />
    </div>
  );
}

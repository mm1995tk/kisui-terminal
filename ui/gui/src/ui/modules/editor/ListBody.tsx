import { createEffect, For, Match, Show, Switch, type JSX } from "solid-js";

import {
  cutStart,
  spansWidth,
  widthOf,
} from "../../../features/editor/cells.ts";
import {
  GROUP_MARK,
  keyGrid,
  leftOf,
} from "../../../features/editor/popups.ts";
import type {
  ListItem,
  ListView,
  PopupName,
} from "../../../features/editor/wire.ts";
import { scrollSelectedIntoView } from "../../components/scrollSelected.ts";
import { useEditorUi } from "./context.ts";
import { Spans } from "./Spans.tsx";

/** 並びの行の高さ（px）。editor.css の .ed-item と同じ。 */
const ITEM_PX = 18;

interface ListProps {
  view: ListView;
  /** 置いてあるポップアップと、その中の何番目の並びか */
  name: PopupName;
  index: number;
}

/** 項目の並び。 */
export function ListBody(props: ListProps): JSX.Element {
  return (
    <Switch>
      <Match when={!props.view.items?.length && props.view.empty}>
        <div class="ed-item ed-dim">{props.view.empty}</div>
      </Match>
      <Match when={props.view.flow === "grid"}>
        <KeyGrid {...props} />
      </Match>
      <Match when={props.view.flow === "line"}>
        <KeyLine {...props} />
      </Match>
      <Match when={true}>
        <Rows {...props} />
      </Match>
    </Switch>
  );
}

/** 押した項目を shj に知らせる関数。 */
function usePick(props: ListProps) {
  const ui = useEditorUi();
  return (i: number, e: PointerEvent) => {
    if (e.button !== 0) return;
    ui.send({
      t: "item",
      name: props.name,
      list: props.index,
      row: props.view.top + i,
      clicks: Math.max(1, e.detail),
    });
  };
}

/** 縦に 1 行ずつ。 */
function Rows(props: ListProps): JSX.Element {
  const pick = usePick(props);
  let host!: HTMLDivElement;
  createEffect(() => {
    const { active, items } = props.view;
    if (active >= 0 && items) scrollSelectedIntoView(host.children[active]);
  });
  return (
    <div class="ed-items" role="listbox" ref={host}>
      <For each={props.view.items}>
        {(it, i) => (
          <div
            class="ed-item"
            role="option"
            aria-selected={i() === props.view.active}
            onPointerDown={(e) => pick(i(), e)}
          >
            <Show
              when={props.name === "search"}
              fallback={<Name item={it} name={props.name} />}
            >
              <Found item={it} />
            </Show>
          </div>
        )}
      </For>
    </div>
  );
}

/** 名前と説明と種類。 */
function Name(props: { item: ListItem; name: PopupName }): JSX.Element {
  return (
    <>
      <Show when={props.item.key}>
        <span class="ed-key">{props.item.key} </span>
      </Show>
      <Spans class="ed-item-label" spans={props.item.label} />
      {/* 補完では、種類だけを出す（TUI と同じ） */}
      <Show when={props.item.detail?.length && !props.item.kind}>
        <Spans class="ed-item-detail" spans={props.item.detail} />
      </Show>
      <Show when={props.item.kind}>
        <span class="ed-item-kind">{props.item.kind}</span>
      </Show>
    </>
  );
}

/** 検索に合った行：印、場所（長ければ前を省く）、行の中身（合った所が見えるようにずらす）。 */
function Found(props: { item: ListItem }): JSX.Element {
  const ui = useEditorUi();
  let host!: HTMLSpanElement;
  let place!: HTMLSpanElement;
  createEffect(() => {
    const cols = Math.floor((host.parentElement?.clientWidth ?? 0) / ui.cell.w);
    const at = (props.item.label ?? []).map((s) => s.s).join("");
    const text = cutStart(at, Math.max(12, Math.floor((cols * 3) / 5)), "…");
    place.textContent = `${(props.item.mark ?? "").padEnd(2)}${text}  `;
    const room = cols - widthOf(text) - 4;
    const left = leftOf(props.item.detail ?? [], Math.max(1, room));
    host.style.setProperty("--ed-shift", `${-left}ch`);
  });
  return (
    <>
      <span class="ed-item-place" ref={place} />
      <span class="ed-item-line" ref={host}>
        <Spans spans={props.item.detail} />
      </span>
    </>
  );
}

/** キーの一覧。広さに合わせて列を決める。 */
function KeyGrid(props: ListProps): JSX.Element {
  const ui = useEditorUi();
  const pick = usePick(props);
  const grid = () => {
    const r = ui.region();
    return keyGrid(
      props.view.items ?? [],
      Math.floor((r.right - r.left) / ui.cell.w) - 2,
      Math.floor((r.bottom - r.top) / ITEM_PX) - 1,
    );
  };
  return (
    <div
      class="ed-grid"
      role="list"
      style={{
        "grid-template-rows": `repeat(${grid().rows}, ${ITEM_PX}px)`,
        "grid-auto-columns": `${grid().cellW}ch`,
      }}
    >
      <For each={props.view.items}>
        {(it, i) => (
          <div
            class="ed-key-item"
            role="listitem"
            onPointerDown={(e) => pick(i(), e)}
          >
            <span class="ed-key" style={{ width: `${grid().keyW + 1}ch` }}>
              {it.key}
            </span>
            <span classList={{ "ed-dim": it.group }}>
              <Spans spans={it.label} />
              {it.group ? GROUP_MARK : ""}
            </span>
          </div>
        )}
      </For>
    </div>
  );
}

/** 1 行に横へ並べたキー。切り替える項目は、入っているものを明るくする。 */
function KeyLine(props: ListProps): JSX.Element {
  const pick = usePick(props);
  return (
    <div class="ed-line" role="list">
      <For each={props.view.items}>
        {(it, i) => (
          <div
            class="ed-key-item"
            role="listitem"
            data-toggle={it.toggle || undefined}
            onPointerDown={(e) => pick(i(), e)}
          >
            <span class="ed-key">{it.key}</span>
            <Show when={spansWidth(it.label) > 0}>
              {" "}
              <Spans class="ed-toggle" spans={it.label} />
            </Show>
          </div>
        )}
      </For>
    </div>
  );
}

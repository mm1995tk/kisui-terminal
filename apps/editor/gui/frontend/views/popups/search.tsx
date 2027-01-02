import { createMemo, For, Show, type JSX } from "solid-js";

import {
  byFile,
  pathParts,
  splitAtCol,
  textOf,
} from "../../features/list-parts.ts";
import { leftOf, listsOf } from "../../features/popups.ts";
import type {
  ListItem,
  ListView,
  Popup,
  SplitView,
  TextView,
} from "../../../schema/wire.ts";
import { useEditorUi } from "../context.ts";
import { FieldView } from "../field.tsx";
import { FileIcon, Icon } from "../icon.tsx";
import {
  followActive,
  Foot,
  hintsOf,
  Matched,
  PopupText,
  Toggles,
  usePick,
} from "./parts.tsx";
import { Keys } from "../keys.tsx";

/** ファイル内検索。中身の並びは、条件・決めるキー・前後の一致への矢印の順。 */
export function Find(props: { popup: Popup }): JSX.Element {
  const lists = () => listsOf(props.popup.body);
  const [pickKey, pickArrow] = [usePick("find", 1), usePick("find", 2)];
  const count = () => {
    const v = props.popup.body?.find((v) => v.kind === "text");
    return v?.kind === "text" ? textOf(v.lines?.[0]?.t).trim() : "";
  };
  return (
    <>
      <div class="ed-find-line">
        <div class="ed-well ed-input" data-focused="">
          <Icon name="search" />
          <Show when={props.popup.fields?.[0]}>
            {(f) => <FieldView field={f()} />}
          </Show>
          <span class="ed-count">{count()}</span>
        </div>
        <For each={lists()[2]?.items}>
          {(it, i) => (
            <span
              class="ed-tool"
              onPointerDown={(e) => pickArrow(lists()[2]!, i(), e)}
            >
              <Icon name={it.key === "↑" ? "up" : "down"} />
            </span>
          )}
        </For>
      </div>
      <div class="ed-find-line">
        <Toggles view={lists()[0]} name="find" list={0} />
        <span class="ed-end ed-hints">
          <For each={hintsOf(lists()[1])}>
            {(h, i) => (
              <span
                class="ed-hint"
                data-press=""
                onPointerDown={(e) => pickKey(lists()[1]!, i(), e)}
              >
                <Keys text={h.key ?? ""} />
                {h.name}
              </span>
            )}
          </For>
        </span>
      </div>
    </>
  );
}

/** 全文検索。中身の並びは、条件・合った行・キーの順。合った行の隣に、そのファイルを出す。 */
export function Search(props: { popup: Popup }): JSX.Element {
  const lists = () => listsOf(props.popup.body);
  const part = <K extends "text" | "split">(kind: K) =>
    props.popup.body?.find((v) => v.kind === kind);
  const split = () => part("split") as SplitView | undefined;
  const count = () =>
    textOf((part("text") as TextView | undefined)?.lines?.[0]?.t).trim();
  return (
    <>
      <div class="ed-search-top">
        <div class="ed-search-fields">
          <For each={props.popup.fields}>
            {(f) => (
              <div class="ed-labeled">
                <span>{f.label}</span>
                <div
                  class="ed-well ed-input"
                  data-focused={f.focused ? "" : undefined}
                >
                  <FieldView field={f} />
                </div>
              </div>
            )}
          </For>
        </div>
        <div class="ed-find-line">
          <Toggles view={lists()[0]} name="search" list={0} />
          <span class="ed-end ed-count">{count()}</span>
        </div>
      </div>
      <Show when={split()}>
        {(v) => (
          <div class="ed-search-split">
            <Hits view={v().first as ListView} />
            <Preview
              view={v().second as TextView}
              path={activePath(v().first as ListView)}
            />
          </div>
        )}
      </Show>
      <Foot items={hintsOf(lists()[2])} />
    </>
  );
}

/** 選んでいる行のファイル。 */
const activePath = (v: ListView): string | undefined =>
  v.items?.[v.active]?.about?.path;

/** ファイルの名前の行。 */
function FileLine(props: {
  path: string;
  children?: JSX.Element;
}): JSX.Element {
  const parts = () => pathParts(props.path);
  return (
    <div class="ed-file-line">
      <FileIcon name={parts().name} />
      <span class="ed-name">{parts().name}</span>
      <span class="ed-sub">{parts().dir}</span>
      {props.children}
    </div>
  );
}

/** 行の番号と余白が、合った行の前に取る幅（px）。 */
const HIT_LEAD_PX = 100;

/** 合った行を、ファイルごとに。 */
function Hits(props: { view: ListView }): JSX.Element {
  const ui = useEditorUi();
  const pick = usePick("search", 1);
  const groups = createMemo(() => byFile(props.view.items ?? []));
  let host!: HTMLDivElement;
  followActive(
    () => props.view,
    (i) => host.querySelectorAll('[role="option"]')[i],
  );
  /** 行の中身を出せる桁。画面の半分から、行の番号と余白を除いたもの */
  const cols = () => {
    const r = ui.room();
    const px = (r.right - r.left) / 2 - HIT_LEAD_PX;
    return Math.max(12, Math.floor(px / ui.cell.w));
  };
  /** 合った所が見えるように、長い行は前を省く */
  const shown = (it: ListItem) => {
    const left = leftOf(it.detail ?? [], cols());
    return left > 0
      ? [{ s: "…" }, ...splitAtCol(it.detail, left)]
      : (it.detail ?? []);
  };
  return (
    <div class="ed-hits" role="listbox" ref={host}>
      <For
        each={groups()}
        fallback={<div class="ed-empty">{props.view.empty?.trim()}</div>}
      >
        {(g) => (
          <>
            <FileLine path={g.file}>
              <span class="ed-end ed-count">{g.hits.length}</span>
            </FileLine>
            <For each={g.hits}>
              {(h) => (
                <div
                  class="ed-item"
                  role="option"
                  aria-selected={h.at === props.view.active}
                  // 置き換えから外した行
                  data-out={h.item.mark === "x" ? "" : undefined}
                  onPointerDown={(e) => pick(props.view, h.at, e)}
                >
                  <span class="ed-hit-no">{h.line || ""}</span>
                  <Matched class="ed-name" spans={shown(h.item)} />
                </div>
              )}
            </For>
          </>
        )}
      </For>
    </div>
  );
}

/** 選んでいる行のあるファイル。 */
function Preview(props: {
  view: TextView;
  path: string | undefined;
}): JSX.Element {
  return (
    <div class="ed-preview">
      <Show when={props.path ?? textOf(props.view.head?.left).trim()}>
        {(p) => <FileLine path={p()} />}
      </Show>
      <PopupText view={props.view} />
    </div>
  );
}

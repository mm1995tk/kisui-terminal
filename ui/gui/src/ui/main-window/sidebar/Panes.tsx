// サイドバーの、タブの段の下の部分（ファイルツリーと CHANGES）。描くのは file-tree/TreeView.tsx と changes/ChangesView.tsx。
// キーを向けている Pane の App が出すものがある間は、ファイルツリーの場所をその App に渡し、ファイルツリーと CHANGES は外さずに見えなくする（状態を保つ）。
import { T } from "../../../i18n/index.ts";
import { onCleanup, onMount, Show, type JSX } from "solid-js";

import type { Row } from "../../../features/workspaces/rows.ts";
// CSS を持つ部品の import は、この順（CHANGES → ツリー）を変えない（理由は ../page.tsx）
import { ChangesView } from "./changes/ChangesView.tsx";
import { TreeView } from "./file-tree/TreeView.tsx";
import { appSideShown, type Handlers } from "./handlers.ts";

/**
 * タブの段の下の、ファイルツリーの段と CHANGES の段（フォーカスしているペインで shj が動いている、フォーカスしているワークスペースだけ）。
 * 境目（タブの段との）をつかむ所も、ここに置く。
 */
export function Panes(props: Handlers & { row: Row }): JSX.Element {
  const b = () => props.row.band;
  const appShown = () => appSideShown(props, b().focused);
  // ブラウザのタブを出している間は、外さずに見えなくして、状態を保つ（#268。隠すのは帯の data-panes-hidden、sidebar.css）
  return (
    <div class="panes" data-app={appShown() ? "" : undefined}>
      <div class="tabs-border">
        <div
          class="tabs-resizer"
          data-border="tabs"
          aria-hidden="true"
          onPointerDown={(e) => props.onTabsResize?.(e)}
          onDblClick={() => props.onTabsResizeReset?.()}
        />
      </div>
      <Show when={appShown()}>
        <AppPlace setPlace={(el) => props.appSide?.setPlace(el)} />
      </Show>
      {/* ファイルツリーの段。ツリーはこの段の中だけでスクロールする（行を出していなくても、段は残す） */}
      <div class="tree-section">
        <Show when={b().focused && props.treeOf?.(props.row.target, b().id)}>
          {(rows) => (
            <TreeView
              rows={rows()}
              label={T("sidebar.files", { title: b().title })}
              onToggle={(p) => props.onToggle?.(props.row.target, b().id, p)}
              onOpen={(p) => props.onOpen?.(props.row.target, b().id, p)}
              current={props.currentOf?.(props.row.target, b().id)}
              onMenu={
                props.onTreeMenu
                  ? (row, x, y) =>
                      props.onTreeMenu?.(props.row.target, b().id, row, x, y)
                  : undefined
              }
              onAction={
                props.onTreeAction
                  ? (row, a) =>
                      props.onTreeAction?.(props.row.target, b().id, row, a)
                  : undefined
              }
              edit={props.treeEditOf?.(props.row.target, b().id)}
              onEditSubmit={(v) => props.onTreeEditSubmit?.(v)}
              onEditCancel={(byKey) => props.onTreeEditCancel?.(byKey)}
              onResizeMode={props.onTreeResize}
            />
          )}
        </Show>
      </div>
      <Show when={b().focused && props.changesOf?.(props.row.target, b().id)}>
        {(c) => (
          <ChangesView
            rows={c().rows}
            base={c().base}
            label={T("sidebar.changes", { title: b().title })}
            onSelect={(p) => props.onChange?.(props.row.target, b().id, p)}
            onShjKey={(k) => props.onChangesKey?.(props.row.target, b().id, k)}
            onExplorer={() =>
              props.onChangesExplorer?.(props.row.target, b().id)
            }
            onLeave={() => props.onChangesLeave?.(props.row.target, b().id)}
            onResizeStart={props.onChangesResize}
            onResizeReset={props.onChangesResizeReset}
            onResizeMode={props.onTreeResize}
          />
        )}
      </Show>
    </div>
  );
}

/** キーを向けている Pane の App が、自分のものを描く場所（base/panes/app.ts の PaneSidebar）。 */
function AppPlace(props: {
  setPlace: (el: HTMLElement | undefined) => void;
}): JSX.Element {
  let el!: HTMLDivElement;
  onMount(() => props.setPlace(el));
  onCleanup(() => props.setPlace(undefined));
  return <div class="app-side" ref={el} />;
}

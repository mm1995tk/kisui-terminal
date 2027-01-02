// 今出しているタブのペインの Dialog（リーダーの `p`）と、キーを向けているペインの App の Dialog（リーダーの `a`）を出す。
// ペインの Dialog は、どの App にキーがあっても同じもの。App の Dialog は、App の登録表（registry/views.tsx）から引く。
// 開く・閉じるの状態を持つのは page.tsx、種類を決めるのは features/commands/tabWindow.ts。
import { createEffect, createMemo, on, Show, type JSX } from "solid-js";
import { Dynamic } from "solid-js/web";

import type { PaneMapPort } from "../../../../features/serve-panes/paneMap.ts";
import type { TabKind } from "../../../../features/commands/tabWindow.ts";
import type { BesideTab } from "../../../../features/workspaces/beside.ts";
import { refKey } from "../../../../features/workspaces/model.ts";
import { type TabPanes } from "../../../../features/workspaces/tabPanes.ts";
import { paneMapOf } from "../../../../features/workspaces/tab_pane-map.ts";
import { PanesDialog } from "../../../modules/panes-dialog/PanesDialog.tsx";
import { openKeyList } from "../../../modules/commands/KeyListDialog.tsx";
import {
  appWindowOf,
  type AppWindowProps,
} from "../../../../registry/views.tsx";
import { BesidePicker } from "./BesidePicker.tsx";

/** 出している Dialog。panes はペインの Dialog、ほかは、その種類のペインの App の Dialog。 */
export type OpenTabWindow = "panes" | TabKind;

/** ペインの Dialog か、App の Dialog を出す。出していなければ（open が undefined）何も描かない。 */
export function TabWindows(
  props: AppWindowProps & {
    open: OpenTabWindow | undefined;
    /** 今キーを向けているペインの種類（App の Dialog を出している間に変わったら、Dialog を閉じる） */
    shown: TabKind | undefined;
    /** 今出している Tab の Pane */
    tabPanes: TabPanes;
    /** 今出している Tab に、種類の違う Pane を並べる・外す */
    beside: BesideTab;
    /** 今のターミナルのタブのマシンの色 */
    accent?: string;
    /** リサイズモードに入る */
    onResizeMode: () => void;
    /** 今出しているタブを、Detached Window へ移す・戻す（#614） */
    onDetach: () => void;
  },
): JSX.Element {
  const panesOpen = () => props.open === "panes";
  /** 出している App の Dialog の種類 */
  const app = createMemo(() =>
    props.open === "panes" ? undefined : props.open,
  );
  // App の Dialog の相手が無くなった・別の種類のペインに替わった（閉じた、など）ら、Dialog を閉じる。別の種類のペインに、開いていた Dialog の操作をしない
  // （同じ種類で別のペインに替わったときは、App の Dialog が自分で閉じる）
  createEffect(() => {
    if (app() !== undefined && props.shown !== app()) props.onClose(true);
  });
  // 部品は作り直さないので、持ち物は 1 回だけ取り出す
  const { tabPanes, beside } = props;
  // ペインの Dialog は、キーの行き先が別の種類の Pane に移っても（ページを隣に足した、など）閉じない。別の Tab に替わったら閉じる
  const shownRefs = createMemo(() =>
    panesOpen() ? (tabPanes.shown()?.refs.map(refKey) ?? []) : undefined,
  );
  createEffect(
    on(shownRefs, (now, was) => {
      if (now && was && !now.some((k) => was.includes(k))) props.onClose(true);
    }),
  );
  const paneMap: PaneMapPort = {
    ...paneMapOf(tabPanes),
    floatPane: tabPanes.floatPane,
    beside: beside.port,
  };
  return (
    <>
      <Show when={panesOpen()}>
        <PanesDialog
          panes={paneMap}
          accent={props.accent}
          onFocusPane={(id) => {
            // 先に Dialog を閉じる（閉じると、開く前にフォーカスがあった所へ戻る）。そのあとで、選んだペインにキーを向ける
            props.onClose(false);
            tabPanes.focusPane(id);
          }}
          onResize={() => {
            props.onClose(true);
            props.onResizeMode();
          }}
          onCancel={(acted) => props.onClose(acted)}
          onDetach={props.onDetach}
          onHelp={() => openKeyList("termWindow")}
        />
      </Show>
      <Show when={appWindowOf(app())}>
        {(window) => <Dynamic component={window()} {...props} />}
      </Show>
      <Show when={beside.picking()}>
        <BesidePicker
          tabs={beside.choices()}
          onChoose={beside.choose}
          onCancel={beside.cancelPick}
        />
      </Show>
    </>
  );
}

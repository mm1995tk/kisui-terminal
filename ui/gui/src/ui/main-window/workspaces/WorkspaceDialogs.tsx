// ワークスペースとタブにかかわる Dialog。閉じる前の確認・種類を選ぶ Dialog・マシンを選ぶ Dialog・タブを移す先を選ぶ Dialog。
// タブの名前は、サイドバーのタブの行の中で変える（sidebar/workspaces/TabRow.tsx）。Workspace switcher（リーダーの w）は、Dialog ではなくサイドバーの中に出す（sidebar/switcher/）。
// 何を出すかは features/workspaces/controller.ts と features/workspaces/tabs/controller.ts の状態で決まる。
import { Show, type JSX } from "solid-js";

import { T } from "../../../i18n/index.ts";
import type { Workspaces } from "../../../features/workspaces/controller.ts";
import type { Tabs } from "../../../features/workspaces/tabs/controller.ts";
import { MachinePicker } from "../sessions/MachinePicker.tsx";
import type { CloseAsks } from "../../../features/workspaces/closeAsk.ts";
import { CloseCard } from "../../modules/closing/CloseCard.tsx";
import { WorkspaceKindPicker } from "./WorkspaceKindPicker.tsx";
import { TabMovePicker } from "./TabMovePicker.tsx";

/** ワークスペースとタブにかかわる Dialog をまとめて出す。出していない Dialog は何も描かない。 */
export function WorkspaceDialogs(props: {
  workspaces: Workspaces;
  tabs: Tabs;
  /** 閉じてよいかの問い。行の無い操作のものを、Dialog で聞く */
  asks: CloseAsks;
}): JSX.Element {
  // 部品は作り直さないので、持ち物は 1 回だけ取り出す
  const {
    rows,
    pickingKind,
    closeKindPicker,
    createBrowserWorkspace,
    newTerminalWorkspace,
    pickingMachine,
    closeMachinePicker,
    creatable,
    currentTarget,
    createWorkspace,
  } = props.workspaces;
  const {
    pickingFor,
    closeTabMachinePicker,
    newTerminalTab,
    movingTab,
    cancelTabMove,
    submitTabMove,
  } = props.tabs;
  return (
    <>
      <Show when={props.asks.at("dialog")} keyed>
        {(a) => (
          <CloseCard
            what={a.key === undefined ? "workspace" : "tab"}
            name={a.name}
            loss={a.loss}
            onYes={() => props.asks.answer("dialog", true)}
            onNo={() => props.asks.answer("dialog", false)}
          />
        )}
      </Show>
      <Show when={pickingKind()}>
        <WorkspaceKindPicker
          onChoose={(kind) => {
            closeKindPicker();
            if (kind === "browser") createBrowserWorkspace();
            else newTerminalWorkspace();
          }}
          onCancel={closeKindPicker}
        />
      </Show>
      <Show when={pickingMachine()}>
        <MachinePicker
          rows={creatable()}
          initial={currentTarget()}
          onChoose={(t) => {
            closeMachinePicker();
            void createWorkspace(t);
          }}
          onCancel={closeMachinePicker}
        />
      </Show>
      <Show when={pickingFor()} keyed>
        {(gid) => (
          <MachinePicker
            rows={creatable()}
            initial={currentTarget()}
            onChoose={(t) => {
              closeTabMachinePicker();
              void newTerminalTab(gid, t);
            }}
            onCancel={closeTabMachinePicker}
          />
        )}
      </Show>
      <Show when={movingTab()} keyed>
        {(m) => (
          <TabMovePicker
            title={
              rows()
                .flatMap((r) => r.tabs.items)
                .find((t) => t.key === m.key)?.title ?? ""
            }
            rows={rows().filter((r) => r.gws !== m.from)}
            onChoose={(gid) => submitTabMove(m.key, gid)}
            onCancel={cancelTabMove}
          />
        )}
      </Show>
    </>
  );
}

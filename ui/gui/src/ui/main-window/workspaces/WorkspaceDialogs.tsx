// ワークスペースとタブにかかわる Dialog。閉じる前の確認・Workspace switcher（リーダーの w）・種類を選ぶ Dialog・マシンを選ぶ Dialog・タブを移す先を選ぶ Dialog。
// タブの名前は、サイドバーのタブの行か、Workspace switcher の右の列の行の中で変える（sidebar/workspaces/TabRow.tsx）。
// 何を出すかは features/workspaces/controller.ts と features/workspaces/tabs/controller.ts の状態で決まる。
import { createEffect, Show, type JSX } from "solid-js";

import { T } from "../../../i18n/index.ts";
import type { SwitcherStart } from "../../../features/commands/run.ts";
import type { Workspaces } from "../../../features/workspaces/controller.ts";
import type { EmptyTabs } from "../../../features/workspaces/emptyTabs.ts";
import type { Tabs } from "../../../features/workspaces/tabs/controller.ts";
import { MachinePicker } from "../sessions/MachinePicker.tsx";
import { closeAsks } from "../../../features/workspaces/closeAsk.ts";
import { CloseCard } from "../../modules/closing/CloseCard.tsx";
import { WorkspaceKindPicker } from "./WorkspaceKindPicker.tsx";
import { WorkspaceSwitcher } from "./WorkspaceSwitcher.tsx";
import { TabMovePicker } from "./TabMovePicker.tsx";

/** ワークスペースとタブにかかわる Dialog をまとめて出す。出していない Dialog は何も描かない。 */
export function WorkspaceDialogs(props: {
  workspaces: Workspaces;
  tabs: Tabs;
  emptyTabs: Pick<EmptyTabs, "add">;
  /** Workspace switcher を出しているか（出していれば、開いたときの初めの状態。リーダーの w は ws、t は tab） */
  switcherOpen: SwitcherStart | undefined;
  onCloseSwitcher: () => void;
}): JSX.Element {
  // 部品は作り直さないので、持ち物は 1 回だけ取り出す
  const {
    askCloseWorkspace,
    rows,
    goRow,
    reorder,
    dropBefore,
    createEmptyWorkspace,
    newWorkspaceAuto,
    renameInit,
    renameWorkspace,
    pickingKind,
    closeKindPicker,
    createBrowserWorkspace,
    newTerminalWorkspace,
    pickingMachine,
    closeMachinePicker,
    creatable,
    currentTarget,
    createWorkspace,
    gws,
  } = props.workspaces;
  const {
    selectTab,
    pickingFor,
    closeTabMachinePicker,
    newTerminalTab,
    moveTabBefore,
    tabRenameInit,
    renameTab,
    closeTabRow,
    moveTabByStep,
    movingTab,
    cancelTabMove,
    submitTabMove,
  } = props.tabs;
  // 閉じてよいかの問い。Workspace switcher の行の操作はその行の中で、行の無い操作は Dialog で聞く
  const asks = closeAsks(props.workspaces, props.tabs);
  // Workspace switcher を閉じた後に、失うものを調べた返事が届いたら、聞く所が無いので、聞くのをやめる
  createEffect(() => {
    if (asks.at("switcher") && !props.switcherOpen) asks.cancel();
  });
  const closeSwitcher = () => props.onCloseSwitcher();
  return (
    <>
      <Show when={asks.at("dialog")} keyed>
        {(a) => (
          <CloseCard
            what={a.key === undefined ? "workspace" : "tab"}
            name={a.name}
            loss={a.loss}
            onYes={() => asks.answer("dialog", true)}
            onNo={() => asks.answer("dialog", false)}
          />
        )}
      </Show>
      <Show when={props.switcherOpen}>
        <WorkspaceSwitcher
          initialCol={props.switcherOpen}
          rows={rows()}
          onGo={(r) => {
            closeSwitcher();
            goRow(r);
          }}
          onTab={(gid, key) => {
            closeSwitcher();
            selectTab(gid, key);
          }}
          onReorder={reorder}
          onDrop={dropBefore}
          onTabMove={(key, gid, before) => moveTabBefore(gid, key, before)}
          onCreate={createEmptyWorkspace}
          createInit={newWorkspaceAuto}
          renameInit={renameInit}
          onRename={renameWorkspace}
          onClose={(gid) => void askCloseWorkspace(gid, "switcher")}
          asking={asks.at("switcher")}
          onAskAnswer={(yes) => asks.answer("switcher", yes)}
          onAskCancel={asks.cancel}
          tabRenameInit={tabRenameInit}
          onTabRename={renameTab}
          onTabClose={(gid, key) => closeTabRow(gid, key, "switcher")}
          onTabReorder={moveTabByStep}
          onNewTab={(gid) => props.emptyTabs.add(gid)}
          onCancel={closeSwitcher}
        />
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

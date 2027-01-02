// Workspace switcher（リーダーの w・t）を開く・閉じる。選んでいる間の持ち物（create_switcher.ts）を、開くたびに作り、閉じたら捨てる。
// Dialog ではなくサイドバーの中に出すので、キーの行き先と、外を押したときに閉じることは、ここで決める：
// - やめたら（Esc）、開く前の所へキーを戻す。それがペインで、タブを Detached Window に出していれば、その Window を前に出す。
//   選んだら、選んだタブの Pane へ向ける。
// - 外を押した・ほかの操作がキーをほかへ向けたら、キーはそのままにして閉じる。`?` の一覧などの Dialog が上に出ている間は閉じない。
import {
  createEffect,
  createMemo,
  createSignal,
  onCleanup,
  untrack,
  type Accessor,
} from "solid-js";

import type { SwitcherStart } from "../../../../features/commands/run.ts";
import type { CloseAsks } from "../../../../features/workspaces/close_ask.ts";
import type { Workspaces } from "../../../../features/workspaces/controller.ts";
import type { EmptyTabs } from "../../../../features/workspaces/empty_tabs.ts";
import type { Tabs } from "../../../../features/workspaces/tabs/controller.ts";
import type { FocusUi } from "../../focus.ts";
import { createSwitcher, type Switcher } from "./create_switcher.ts";

/**
 * 押した所・キーの移った先 to が、Workspace switcher の外か。上に出ている Dialog の中は、外としない。
 * サイドバーの中でも、Pane の App が出すもの（ファイルの木など）は、自分でキーを受けるので外とする。
 */
const isOutside = (to: EventTarget | null) =>
  to instanceof Element &&
  (!to.closest(".sidebar-column, dialog") || !!to.closest(".panes"));

/** 開く前にキーがあった所 el に、キーを戻せるか。開いている間に、el のある Pane が今の Pane でなくなっていれば、戻せない */
function canReturn(el: HTMLElement): boolean {
  const pane = el.closest(".pane");
  return el.isConnected && (!pane || pane.hasAttribute("data-active"));
}

/** Workspace switcher を開く・閉じる操作と、開いている間の持ち物を作る。 */
export function createSwitching(deps: {
  workspaces: Pick<
    Workspaces,
    | "rows"
    | "goRow"
    | "reorder"
    | "dropBefore"
    | "createEmptyWorkspace"
    | "newWorkspaceAuto"
    | "renameInit"
    | "renameWorkspace"
    | "askCloseWorkspace"
  >;
  tabs: Pick<
    Tabs,
    | "selectTab"
    | "moveTabBefore"
    | "tabRenameInit"
    | "renameTab"
    | "closeTabRow"
    | "moveTabByStep"
  >;
  emptyTabs: Pick<EmptyTabs, "add">;
  asks: Pick<CloseAsks, "at" | "answer" | "cancel">;
  focusUi: Pick<
    FocusUi,
    "focusTerminal" | "hasPageReturn" | "keyInPane" | "passToDetached"
  >;
}): {
  /** 開いている間の持ち物。開いていなければ undefined */
  switcher: Accessor<Switcher | undefined>;
  /** 開く（w は ws、t は tab）。もう開いていれば、キーをその列へ移す */
  open: (start: SwitcherStart) => void;
  /** 開いているか */
  isOpen: () => boolean;
  /** 開いていれば、何も選ばずに閉じて、キーを開く前の所へ戻す */
  leave: () => void;
} {
  const { workspaces, tabs, asks, focusUi } = deps;
  const [opened, setOpened] = createSignal<{
    start: SwitcherStart;
    /** 開く前に、キーがあった所。内蔵ブラウザのページにあったか、どこにも無ければ undefined */
    back: HTMLElement | undefined;
  }>();
  const close = () => setOpened(undefined);

  /** 選んだ。選んだタブの Pane へキーを向ける（ワークスペースを移り終えてから向け直すのは、移る側がする） */
  function choose(go: () => void) {
    close();
    go();
    focusUi.focusTerminal();
  }
  /** 何も選ばずに閉じて、キーを開く前の所へ戻す。戻した先（戻るのがこの後のこともある）がペインなら true */
  function cancel(): boolean {
    const back = untrack(opened)?.back;
    close();
    if (back && canReturn(back)) {
      back.focus({ preventScroll: true });
      return focusUi.keyInPane();
    }
    // 起動の直後など、開く前にキーがどこにも無かった。キーがペインに移るのは後なので、今のキーの場所では決めない
    focusUi.focusTerminal();
    return true;
  }

  const switcher = createMemo(() => {
    const o = opened();
    if (!o) return undefined;
    return untrack(() =>
      createSwitcher({
        start: o.start,
        get rows() {
          return workspaces.rows();
        },
        onGo: (r) => {
          const here = r.band.focused;
          choose(() => workspaces.goRow(r));
          // 今のワークスペースを選び直した。出しているタブは替わらないので、Detached Window を前に出すのは、ここで頼む
          if (here) focusUi.passToDetached();
        },
        onTab: (gid, key) => choose(() => tabs.selectTab(gid, key)),
        onReorder: workspaces.reorder,
        onDrop: workspaces.dropBefore,
        onTabMove: (key, gid, before) => tabs.moveTabBefore(gid, key, before),
        onCreate: workspaces.createEmptyWorkspace,
        createInit: workspaces.newWorkspaceAuto,
        renameInit: workspaces.renameInit,
        onRename: workspaces.renameWorkspace,
        onClose: (gid) => void workspaces.askCloseWorkspace(gid, "switcher"),
        get asking() {
          return asks.at("switcher");
        },
        onAskAnswer: (yes) => asks.answer("switcher", yes),
        onAskCancel: asks.cancel,
        tabRenameInit: tabs.tabRenameInit,
        onTabRename: tabs.renameTab,
        onTabClose: (gid, key) => void tabs.closeTabRow(gid, key, "switcher"),
        onTabReorder: tabs.moveTabByStep,
        onNewTab: (gid) => deps.emptyTabs.add(gid),
        // ほかの操作をするために閉じる leave では、前に出さない（その操作は、この Window でする）
        onCancel: () => {
          if (cancel()) focusUi.passToDetached();
        },
      }),
    );
  });

  // 閉じた後に、失うものを調べた返事が届いたら、聞く所が無いので、聞くのをやめる
  createEffect(() => {
    if (asks.at("switcher") && !opened()) asks.cancel();
  });
  createEffect(() => {
    if (!opened()) return;
    const leave = (e: Event) => {
      if (isOutside(e.target)) close();
    };
    // 内蔵ブラウザのページ（子の webview）を押すと、画面にはキーが外れた知らせだけが来る（ほかのアプリに切り替えただけなら、キーは持ったまま）
    // 画面の中で移る途中も activeElement は body になるので、移る先が無いときだけ、移り終えてから見る
    const toPage = (e: FocusEvent) => {
      if (e.relatedTarget) return;
      setTimeout(() => {
        if (!document.hasFocus() && document.activeElement === document.body)
          close();
      });
    };
    window.addEventListener("pointerdown", leave, true);
    document.addEventListener("focusin", leave);
    document.addEventListener("focusout", toPage);
    onCleanup(() => {
      window.removeEventListener("pointerdown", leave, true);
      document.removeEventListener("focusin", leave);
      document.removeEventListener("focusout", toPage);
    });
  });

  return {
    switcher,
    isOpen: () => untrack(opened) !== undefined,
    leave() {
      if (untrack(opened)) cancel();
    },
    open(start) {
      const now = untrack(switcher);
      if (now) {
        if (start === "ws") now.toWs();
        else now.toTabs();
        now.focusList();
        return;
      }
      const at = document.activeElement;
      const back =
        at instanceof HTMLElement &&
        at !== document.body &&
        !focusUi.hasPageReturn()
          ? at
          : undefined;
      setOpened({ start, back });
    },
  };
}

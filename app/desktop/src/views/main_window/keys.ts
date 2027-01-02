// メインウィンドウが受けるキー（入力）。リーダー（Cmd+K / Ctrl+Shift+K）と Shortcut、リサイズモードのキー。
// 何を受けるかは、コマンドの表（features/commands/commands.ts）が決める。受けたコマンドを動かすのは runCommand（features/commands/run.ts）。
// リーダーに入っている間は、次に押せるキーの一覧を出す（commands/leader_menu.tsx）。
import { onCleanup, onMount, untrack, type Accessor } from "solid-js";

import type { TabAppFeatures } from "../../features/apps/tab_apps.ts";
import type { Command } from "../../features/commands/commands.ts";
import {
  afterKeyUp,
  IDLE,
  route,
  type RouterState,
} from "../../features/commands/key_route.ts";
import {
  closeTarget,
  IS_MAC,
  type KeyLike,
} from "../../features/commands/gui_keys.ts";
import type { NativeApi } from "../../features/sessions/native.ts";
import { isOperationKey } from "../../features/workspaces/last_tab.ts";
import type { TermGroup } from "../../features/serve_panes/group.ts";
import { setLeaderPath } from "./commands/leader_menu.tsx";
import type { WindowEls } from "./els.ts";
import type { FocusUi } from "./focus.ts";
import {
  resizeAction,
  resizeKeyName,
} from "../../features/serve_panes/resize_keys.ts";

/** createGuiKeys が返すもの。 */
export type GuiKeys = ReturnType<typeof createGuiKeys>;

/** メインウィンドウのキーの受け取りを始める。window の keydown を capture で受け、コマンドの表に当たるキーを runCommand に渡す。出すのをやめたら受け取りもやめる。 */
export function createGuiKeys(deps: {
  els: WindowEls;
  native: Pick<NativeApi, "onCloseRequest" | "windowClose">;
  /** ページにキーがあるときに押されたキーの知らせ（内蔵ブラウザを使わないなら undefined） */
  onTabKey: TabAppFeatures["onPageKey"];
  resizeMode: Accessor<boolean>;
  /** リサイズモードで key（resizeKeyName の名前）を押した */
  resizeKey: (key: string) => void;
  /** 今のワークスペースで出しているブラウザのタブ（ターミナルのタブを出していれば undefined） */
  shownBrowserTab: Accessor<unknown>;
  /** 今のワークスペースで出している DB のタブ（#347。出していなければ undefined） */
  shownDbTab: Accessor<unknown>;
  /** 今のワークスペースで出している空のタブ（出していなければ undefined） */
  shownEmptyTab: Accessor<unknown>;
  /** フォーカスしているワークスペースのターミナル */
  termGroup: () => TermGroup | undefined;
  /** 種類の違う Pane を並べた Tab を出しているか（どの Pane も見えている） */
  mixedShown: () => boolean;
  runCommand: (c: Command) => void;
  /** 人が何か操作した（キーを打った・画面を押した・スクロールした） */
  touched: () => void;
  /** 移っている間に打たれたキー e を取っておいたか（取ったら、前のターミナルには渡さない） */
  typedAhead: (e: KeyboardEvent) => boolean;
  /**
   * リーダーの途中で、この Window からキーが離れた。画面が Detached Window を前に出すのと行き違っただけなら、キーを取り戻して true
   * （リーダーを続ける）
   */
  takeBack: () => boolean;
  /** この Window を使ったまま、リーダーを閉じた（リーダーで選んだ操作があれば、その操作を始めた後に呼ぶ） */
  leaderLeft: () => void;
  /** リーダーを閉じた（続けてワークスペースを移る間は隠していた、App がサイドバーに出すものを出す） */
  endWalk: () => void;
  focusUi: Pick<
    FocusUi,
    "hasPageReturn" | "markPageReturn" | "returnToPageLater"
  >;
}) {
  const { els, resizeMode, resizeKey, shownBrowserTab, termGroup, runCommand } =
    deps;
  const api = deps.native;
  const { returnToPageLater } = deps.focusUi;
  /**
   * 要素 at にキーがあるとき、Cmd+W（Mac）が今の欄を閉じるか。ページのタブ（ブラウザのタブ・DB のタブ）だけを出している間は、
   * 見えないペインを閉じない。空のタブを出している間は、そのタブを閉じる
   */
  const closesPane = (at: EventTarget | null) => {
    const mixed = deps.mixedShown();
    if (!mixed && (shownBrowserTab() || deps.shownDbTab())) return false;
    const card = els.main?.querySelector(":scope > .pane-grid");
    const pane = mixed || !!deps.shownEmptyTab() || !!termGroup();
    return closeTarget(at, card, pane) === "pane";
  };
  // リーダー（Cmd+K / Ctrl+Shift+K）の状態。入っている間は、次に押せるキーの一覧を出す（LeaderMenu）
  let router: RouterState = IDLE;
  const setRouter = (next: RouterState) => {
    if (next.leader !== router.leader) setLeaderPath(next.leader, next.escaped);
    // リーダーを閉じたら、続けて移る間は隠していた、App がサイドバーに出すものを出す
    if (!next.leader) deps.endWalk();
    const left = router.leader !== null && next.leader === null;
    router = next;
    // ページから入ったリーダーを出たら、ページにキーを戻す（内蔵ブラウザ）
    if (left && deps.focusUi.hasPageReturn()) returnToPageLater();
    // 選んだ操作は、この後に始まる。ほかの Window・ほかのアプリへ移ったために閉じたのなら、知らせない
    if (left)
      queueMicrotask(() => {
        if (document.hasFocus()) deps.leaderLeft();
      });
  };
  // GUI が受けるキーなので、欄やターミナルに届く前（capture）に取って、shj にもシェルにも送らない。
  // 何を受けるかは、コマンドの表（commands.ts）が決める。リーダーに入っていないときは、その表のキーに当たるものだけを受け、
  // ほかのキーは今までどおりターミナル（shj やシェル）に届く
  const onGuiKey = (e: KeyboardEvent) => {
    if (isOperationKey(e, IS_MAC)) deps.touched();
    const routed = route(router, e, {
      mac: IS_MAC,
      dialogOpen: !!document.querySelector("dialog[open]"),
      resizeMode: resizeMode(),
      // Cmd+W（Mac）は、キーがターミナルの欄（画像・動画・PDF の欄を含む）に向いているときか、どこにも向いていないときに、
      // 今の欄だけを閉じる。どちらでも、アプリの Window は閉じない（#83）
      inPane: closesPane(e.target),
      // 内蔵ブラウザのタブを出している間は、Cmd+R / Ctrl+Shift+R を読み込み直しにする
      browser: !!shownBrowserTab(),
      // Shortcut にするキーを押すのを待っている間（settings/shortcuts_dialog.tsx）は、今の Shortcut を動かさずに Dialog に渡す
      shortcuts: !document.querySelector("dialog[open] [data-takes-keys]"),
    });
    setRouter(routed.state);
    if (routed.consume) {
      e.preventDefault();
      e.stopPropagation();
      if (routed.run && (!e.repeat || routed.repeat)) runCommand(routed.run);
      return;
    }
    // リサイズモード（#526）：キーは Pane border を動かすのに使い、ターミナルには送らない。入るのは Cmd+R / Ctrl+Shift+R（Alt+R は端末に渡す）
    const rname = resizeKeyName(e, IS_MAC);
    if (rname && resizeMode()) {
      e.preventDefault();
      e.stopPropagation();
      if (!e.repeat || resizeAction(rname).kind !== "exit") resizeKey(rname);
      return;
    }
    if (deps.typedAhead(e)) {
      e.preventDefault();
      e.stopPropagation();
    }
  };
  const onGuiKeyUp = () => setRouter(afterKeyUp(router));
  // Dialog を離れたり、画面を押したりしたら、リーダーを出る（キーが向く先が変わるため）
  const leaveLeader = () => {
    if (router.leader) setRouter(IDLE);
  };
  window.addEventListener("keydown", onGuiKey, true);
  window.addEventListener("keyup", onGuiKeyUp, true);
  const onBlur = () => {
    if (router.leader && !deps.takeBack()) leaveLeader();
  };
  window.addEventListener("blur", onBlur);
  window.addEventListener("pointerdown", leaveLeader, true);
  window.addEventListener("pointerdown", deps.touched, true);
  window.addEventListener("wheel", deps.touched, {
    capture: true,
    passive: true,
  });
  // await の後は Owner が無いので、onCleanup は先に登録する
  const offs: (() => void)[] = [];
  onCleanup(() => {
    window.removeEventListener("keydown", onGuiKey, true);
    window.removeEventListener("keyup", onGuiKeyUp, true);
    window.removeEventListener("blur", onBlur);
    window.removeEventListener("pointerdown", leaveLeader, true);
    window.removeEventListener("pointerdown", deps.touched, true);
    window.removeEventListener("wheel", deps.touched, true);
    offs.forEach((f) => f());
  });

  /** ページにキーがあったときに押されたキー（リーダー・Shortcut と、リーダーに入ったあと画面に移るまでのキー）。 */
  function onPageKey(e: KeyLike) {
    deps.touched();
    deps.focusUi.markPageReturn();
    const routed = route(router, e, {
      mac: IS_MAC,
      dialogOpen: !!document.querySelector("dialog[open]"),
      resizeMode: resizeMode(),
      // ページを出している間は、ペインに向いていないものとする（Cmd+W で、見えないペインを閉じない）
      inPane: false,
      browser: !!shownBrowserTab(),
    });
    setRouter(routed.state);
    if (routed.consume && routed.run && (!e.repeat || routed.repeat))
      runCommand(routed.run);
    returnToPageLater();
  }

  onMount(async () => {
    // Mac のメニューの「閉じる」（Cmd+W）。PDF の欄の中を押した後は、キーが画面に届かないので、ここで受ける（#111）。
    // キーが画面に届くときは、onGuiKey が先に受けて止めるので、ここには来ない
    if (api.onCloseRequest) {
      offs.push(
        await api.onCloseRequest(() => {
          // ページのタブ（内蔵ブラウザのタブ・DB のタブ）を出している間は、見えないペインも Dialog も閉じない
          if (
            !untrack(deps.mixedShown) &&
            (untrack(shownBrowserTab) || untrack(deps.shownDbTab))
          )
            return;
          if (untrack(() => closesPane(document.activeElement))) {
            runCommand({ id: "pane.close" });
          } else {
            void api.windowClose?.();
          }
        }),
      );
    }
    if (deps.onTabKey) offs.push(await deps.onTabKey(onPageKey));
  });

  return {
    /** リーダーに入っているか */
    inLeader: () => !!router.leader,
  };
}

// 今出しているタブの種類ごとの Dialog（リーダーの `a`。#457）を出し分ける。ブラウザと DB の Dialog では、もう 1 度 `a` を押すと、
// タブのペインの Dialog（TerminalWindow）に替わる（#753）。
// リーダーの `a` は 1 つで、開く Dialog だけがタブの種類で変わる。種類を決めるのは features/commands/tabWindow.ts の shownTabKind、
// 開く・閉じるの状態を持つのは page.tsx で、ここは種類ごとの Dialog の出し分けだけを持つ。
// ターミナルのタブの Dialog（#457）・DB のタブの Dialog（#458）・ブラウザのタブの Dialog（#459）で、タブの種類（TabKind）の全部に Dialog がある。
// 種類を足すときは、下の出し分けに Dialog を 1 つ足す（リーダーの定義とコマンドは変えない）。
import {
  createEffect,
  createMemo,
  createSignal,
  Match,
  on,
  Show,
  Switch,
  type JSX,
} from "solid-js";

import type { PaneMapPort } from "../../../features/terminal/paneMap.ts";
import type { TabKind } from "../../../features/commands/tabWindow.ts";
import type { BesideTab } from "../../../features/workspaces/beside.ts";
import { refKey } from "../../../features/workspaces/model.ts";
import type { TabPanes } from "../../../features/workspaces/tabPanes.ts";
import { TerminalWindow } from "../../modules/terminal/TerminalWindow.tsx";
import { openKeyList } from "../commands/KeyListDialog.tsx";
import { DbWindow } from "./DbWindow.tsx";
import { BesidePicker } from "./BesidePicker.tsx";
import { BrowserWindow } from "./BrowserWindow.tsx";

/** タブの種類ごとの Dialog を出す。出していなければ（open が undefined）何も描かない。 */
export function TabWindows(props: {
  /** 出している Dialog の種類（リーダーの `a` を押したときに出していたタブの種類）。出していなければ undefined */
  open: TabKind | undefined;
  /** 今出しているタブの種類（Dialog を出している間に変わったら、Dialog を閉じる） */
  shown: TabKind | undefined;
  /** Dialog を閉じる。refocus なら、閉じたあと、今のタブの今の場所（ペイン・SQL の入力欄）にキーを向け直す */
  onClose: (refocus: boolean) => void;
  /** 今出している Tab の Pane */
  tabPanes: TabPanes;
  /** 今出している Tab に、種類の違う Pane を並べる・外す */
  beside: BesideTab;
  /** 今のターミナルのタブのマシンの色 */
  accent?: string;
  /** リサイズモードに入る */
  onResizeMode: () => void;
  /** DB のタブ（DB のタブの Dialog が使う持ち物） */
  db: Parameters<typeof DbWindow>[0]["db"];
  /** マシンの名前 */
  labelOf: (target: string) => string;
  /** マシンにつながっているか */
  connected: (target: string) => boolean;
  /** 今出しているタブを、Detached Window へ移す・戻す（#614） */
  onDetach: () => void;
  /** macOS か */
  mac: boolean;
  /** サイドバーの DB のタブの木にキーを向ける */
  onFocusDbTree: () => void;
  /** 今出しているブラウザのタブ（ブラウザのタブの Dialog の相手） */
  shownBrowserTab: Parameters<typeof BrowserWindow>[0]["shown"];
  /** ブラウザのタブのページに操作を行う（features/commands/run.ts の runBrowserOn） */
  runBrowser: Parameters<typeof BrowserWindow>[0]["run"];
}): JSX.Element {
  // ブラウザか DB の Dialog から、ペインの Dialog に替えたか
  const [switched, setSwitched] = createSignal(false);
  createEffect(() => {
    if (props.open === undefined) setSwitched(false);
  });
  const panesOpen = createMemo(
    () => props.open === "terminal" || (props.open !== undefined && switched()),
  );
  // Dialog の相手のタブが無くなった・別の種類のタブに替わった（タブが閉じた、など）ら、Dialog を閉じる。別の種類のタブに、開いていた Dialog の操作をしない
  // （同じ種類で別のタブに替わったときは、DB・ブラウザのタブの Dialog が自分で閉じる）
  createEffect(() => {
    if (props.open !== undefined && !panesOpen() && props.shown !== props.open)
      props.onClose(true);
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
    panes: tabPanes.cells,
    paneNeighbor: tabPanes.neighborOf,
    splitPane: tabPanes.split,
    swapPane: (id, dir) => tabPanes.swap(dir, id),
    closePane: tabPanes.close,
    setZoom: () => tabPanes.setZoom(),
    canZoom: tabPanes.canZoom,
    beside: beside.port,
  };
  return (
    <>
      <Switch>
        <Match when={panesOpen()}>
          <TerminalWindow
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
        </Match>
        <Match when={props.open === "db"}>
          <DbWindow
            db={props.db}
            labelOf={props.labelOf}
            connected={props.connected}
            mac={props.mac}
            onFocusTree={props.onFocusDbTree}
            onDetach={props.onDetach}
            onPanes={() => setSwitched(true)}
            onClose={props.onClose}
          />
        </Match>
        <Match when={props.open === "browser"}>
          <BrowserWindow
            shown={props.shownBrowserTab}
            run={props.runBrowser}
            onDetach={props.onDetach}
            onPanes={() => setSwitched(true)}
            onClose={props.onClose}
          />
        </Match>
      </Switch>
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

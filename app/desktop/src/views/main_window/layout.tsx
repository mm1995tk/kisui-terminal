// メインウィンドウの割り付け。左にサイドバー、その右の境目のつまみ、右にペイン（ターミナルのグリッドとブラウザのページ）。
// Dialog・知らせ・リーダーの案内など、上に重ねて出すものは children に並べる。
// Pane border の大きさ・光らせる Pane border・マシンの色は、main.app の属性と CSS の変数で伝える（決まりは layout.css）。
// 何を出すかは決めない（決めるのは page.tsx）。
import type { JSX } from "solid-js";

import type { PaneLayout } from "../../infrastructure/rpc/protocol.ts";

import {
  PROXY_PANEL_MIN_WIDTH,
  PROXY_PANEL_RATIO,
  rightMinWidth,
} from "./sidebar_max.ts";
import { paneGap } from "../../panes/gap.ts";
import { WindowGround } from "../modules/window_ground/window_ground.tsx";
import type { WindowGround as Ground } from "../modules/window_ground/ground.ts";
import { termCellWidth } from "./term_cell.ts";
import "./layout.css";

/** メインウィンドウの割り付け。サイドバー・境目のつまみ・右のペインを並べ、上に重ねるもの（children）をその後ろに置く。 */
export function MainWindowLayout(props: {
  /** Window 全体の要素を受け取る */
  ref: (el: HTMLElement) => void;
  /** リサイズモードか */
  resizing: boolean;
  /** サイドバーを開けているか */
  sidebarOpen: boolean;
  /** サイドバーの幅（px） */
  sidebarWidth: number;
  /** 右の欄の配置（サイドバーの幅の上限で、どのペインにも 20 列残す。分けていなければ undefined） */
  termLayout: PaneLayout | undefined;
  /** タブの段の高さの上限（サイドバーの高さに対する %）。tabsFixed なら高さそのもの */
  tabsPct: number;
  /** タブの段の高さを境目で決めたか。決めていれば、タブが少なくてもその高さを保つ。false は決めていない（tabsPct を上限に、中身の高さまで縮む） */
  tabsFixed: boolean;
  /** サイドバーの境目を光らせるか */
  litSidebar: boolean;
  /** タブの段とその下の境目を光らせるか */
  litTabs: boolean;
  /** フォーカスしているワークスペースのマシンの色（無ければ付けない） */
  machineColor: string | undefined;
  /** サイドバーの境目のつまみをつかんだ */
  onSidebarResize: (e: PointerEvent) => void;
  /** サイドバーの境目のつまみをダブルクリックした（幅を元に戻す） */
  onSidebarResizeReset: () => void;
  /** Window の地（Tauri の外では無い）と、表示の倍率 */
  ground?: Ground;
  zoom?: () => number;
  /** Window の地の要素を受け取る */
  groundRef?: (el: HTMLElement) => void;
  sidebar: JSX.Element;
  content: JSX.Element;
  /** 上に重ねて出すもの（Dialog・知らせ・リーダーの案内） */
  children: JSX.Element;
}): JSX.Element {
  return (
    <main
      aria-label="shijimi-editor"
      class="app"
      ref={props.ref}
      data-resizing={props.resizing ? "" : undefined}
      data-lit-tabs={props.litTabs ? "" : undefined}
      data-tabs-fixed={props.tabsFixed ? "" : undefined}
      data-sidebar={props.sidebarOpen ? "open" : "closed"}
      style={{
        "--sidebar-w": `${props.sidebarWidth}px`,
        "--term-min-w": `${rightMinWidth(termCellWidth(), paneGap(), false, props.termLayout)}px`,
        "--proxy-panel-min-w": `${PROXY_PANEL_MIN_WIDTH}px`,
        "--proxy-panel-ratio": String(PROXY_PANEL_RATIO),
        "--right-min-w-proxy": `${rightMinWidth(termCellWidth(), paneGap(), true, props.termLayout)}px`,
        "--tabs-h": String(props.tabsPct),
        ...(props.machineColor
          ? { "--machine-color": props.machineColor }
          : {}),
      }}
    >
      <WindowGround
        sidebar
        ground={props.ground}
        zoom={props.zoom}
        ref={props.groundRef}
      />
      {props.sidebar}
      <div
        class="resizer"
        data-axis="x"
        data-border="sidebar"
        data-lit={props.litSidebar ? "" : undefined}
        aria-hidden="true"
        onPointerDown={(e) => props.onSidebarResize(e)}
        onDblClick={() => props.onSidebarResizeReset()}
      />
      {props.content}
      {props.children}
    </main>
  );
}

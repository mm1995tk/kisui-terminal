// Tab に置く App の Pane の枠（app_pane.tsx の TabAppPane）と、App の部品の間の取り決め（docs/design/panes.md の「Pane の上の端の帯」）。

import type { Accessor, Component } from "solid-js";

import type { PaneContent, PaneSidebar } from "../../../panes/app.ts";
import type { AppContext } from "../../../features/apps/context.ts";
import type { PageRef } from "../../../features/workspaces/refs.ts";

/** App の部品に渡すもの。部品は、帯の下の場所いっぱいに描く。 */
export interface TabAppProps {
  /** App を見分ける id（同じ種類の中で重ならない） */
  id: string;
  /**
   * Pane の上の端の帯の、App の部分の要素。帯の面・マシンの名前・通信を記録している印は kisui が描き、残りの幅は App のもの。
   * App は、ここに自分の部品を描く（Solid の Portal）
   */
  bar: HTMLElement;
  /** 帯を出すかを替える（はじめは出している）。出さない間、帯の下の場所は Pane いっぱいに広がる */
  useBar: (on: boolean) => void;
  /** App のいるワークスペースのコンテキスト（読むだけ）。人が足す・消すたびに替わる */
  context: Accessor<AppContext>;
  /** サイドバーに出す口。サイドバーの無い画面では undefined */
  sidebar: PaneSidebar | undefined;
  /** この Pane にキーを向ける関数を渡す（部品が無くなるとき undefined を渡す） */
  focusRef: (focus: (() => void) | undefined) => void;
}

/** Tab の中身の種類。 */
export type TabAppKind = PageRef["kind"];

/** 登録する App 1 つ。 */
export interface TabApp {
  view: Component<TabAppProps>;
  /** 傍受できる通信の層。持つ App の帯には、記録している間、印を出す */
  layers?: PaneContent["layers"];
  /** Detached Window に出しているタブの、Main Window の側の画面も、App が描くか。描かなければ、kisui が 1 行だけ出す */
  drawsDetached?: boolean;
}

/** 種類 → App。 */
export type TabApps = Partial<Record<TabAppKind, TabApp>>;

// Tab に置く App の Pane の枠（TabAppPane.tsx）と、App の部品の間の取り決め（docs/design/panes.md の「Pane の上の端の帯」）。

import type { Accessor, Component } from "solid-js";

import type { PaneSidebar } from "../../../panes/app.ts";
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
  /** App のいるワークスペースのコンテキスト（読むだけ）。人が足す・消すたびに替わる */
  context: Accessor<AppContext>;
  /** サイドバーに出す口。サイドバーの無い画面では undefined */
  sidebar: PaneSidebar | undefined;
  /** この Pane にキーを向ける関数を渡す（部品が無くなるとき undefined を渡す） */
  focusRef: (focus: (() => void) | undefined) => void;
}

/** Tab の中身の種類。 */
export type TabAppKind = PageRef["kind"];

/** 種類 → App の部品。 */
export type TabApps = Partial<Record<TabAppKind, Component<TabAppProps>>>;

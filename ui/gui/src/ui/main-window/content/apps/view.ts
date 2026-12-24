// App のペインの枠（AppPane.tsx）と、App ごとの描く部品の間の取り決め。

import type { Component } from "solid-js";

import type { AppPort } from "../../../../features/apps/port.ts";
import type { ExtraPane } from "../../../../infrastructure/rpc/protocol.ts";

/** App を描く部品に渡すもの。 */
export interface AppViewProps {
  /** ペイン。path が、App が開いたファイルかフォルダ */
  pane: ExtraPane;
  /** App とのやりとり。部品は、描くときに 1 回 start し、外れるときに、返ってきた関数を呼ぶ */
  port: AppPort;
  /** キーを向けているペインか */
  active: boolean;
  /** このペインにキーを向ける関数を渡す（部品が無くなるとき undefined を渡す） */
  focusRef: (focus: (() => void) | undefined) => void;
}

/** App の名前 → 描く部品。 */
export type AppViews = Readonly<Record<string, Component<AppViewProps>>>;

// kisui serve が覚えているファイルのペイン（kisui open --pane で開いた動画・画像・PDF）の枠（app_pane.tsx の FileAppPane）と、App の部品の間の取り決め。

import type { Accessor, Component } from "solid-js";

import type { AppContext } from "../../../features/apps/context.ts";
import type {
  ExtraPane,
  Requests,
} from "../../../infrastructure/rpc/protocol.ts";

type FileRead = Requests["media.read"];

/** App の部品に渡すもの。部品は、帯の下の場所いっぱいに描く。 */
export interface FileAppProps {
  /** ペイン。path が、開いたファイル */
  pane: ExtraPane;
  /** ファイルの中身を取る関数（ペインの id は束ねてある） */
  read: (
    params: Pick<FileRead["params"], "offset">,
  ) => Promise<FileRead["result"]>;
  /** Pane の上の端の帯の、App の部分の要素（TabAppProps の bar と同じ） */
  bar: HTMLElement;
  /** App のいるワークスペースのコンテキスト（読むだけ）。人が足す・消すたびに替わる */
  context: Accessor<AppContext>;
  /** 隠れているか（ほかの Tab か、ほかのペインだけを出しているとき） */
  hidden: boolean;
  /** このペインを閉じてもらう */
  onClose: () => void;
  /** このペインから、ターミナルへキーを戻してもらう */
  onLeave: () => void;
  /** このペインにキーを向ける関数を渡す（部品が無くなるとき undefined を渡す） */
  focusRef: (focus: (() => void) | undefined) => void;
}

/** ファイルの種類 → App の部品。 */
export type FileApps = Readonly<
  Record<Exclude<ExtraPane["kind"], "app">, Component<FileAppProps>>
>;

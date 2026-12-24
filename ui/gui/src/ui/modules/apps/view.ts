// App のペインの枠（AppPane.tsx）と、App ごとの描く部品の間の取り決め。

import type { Component } from "solid-js";

import type { PaneSidebar } from "#base/panes/app.ts";
import type { AppPort, AppTerminalAct } from "../../../features/apps/port.ts";
import type { KeyValueStore } from "../../../features/keyValueStore.ts";
import type { ExtraPane } from "../../../infrastructure/rpc/protocol.ts";

/** App が、置かれた画面に頼むこと。 */
export interface AppOutside {
  /** OS のクリップボードに書く */
  copy(text: string): void;
  /** 選んだ文字をコピーした（「コピーしました」を出す） */
  copied(): void;
  /**
   * ブラウザで開く。by が "app"（App の頼み）なら、開けなければ、画面には出さず、理由を持って失敗する Promise を返す。
   * "user"（人が押したリンク）なら、開けなかったことは、置かれた画面が人に知らせる
   */
  openUrl(url: string, by: "app" | "user"): Promise<void>;
  /**
   * 隣のターミナル（無ければ、下に分けて、環境変数 env を渡して足す）。text は、run と paste では打つ文字、cd では移る先の絶対パス。
   * cd が断られたら、画面には出さず、理由を持って失敗する
   */
  terminal(
    act: AppTerminalAct,
    text: string,
    env?: Readonly<Record<string, string>>,
  ): Promise<void>;
  /** 部品の大きさなどの記録（この PC だけ） */
  store: KeyValueStore | undefined;
}

/** App を描く部品に渡すもの。 */
export interface AppViewProps {
  /** ペイン。path が、App が開いたファイルかフォルダ */
  pane: ExtraPane;
  /** App とのやりとり。部品は、描くときに 1 回 start し、外れるときに、返ってきた関数を呼ぶ */
  port: AppPort;
  /** キーを向けているペインか */
  active: boolean;
  outside: AppOutside;
  /** サイドバーに出す口。無い画面では undefined */
  sidebar?: PaneSidebar;
  /** このペインにキーを向ける関数を渡す（部品が無くなるとき undefined を渡す） */
  focusRef: (focus: (() => void) | undefined) => void;
  /**
   * ペインを閉じる頼みを受ける関数を渡す（保存していないものを、App が確かめるため）。App に頼んだら真を返し、App が終わるとペインが
   * 閉じる。偽を返すと、すぐに閉じる。渡さなければ、いつもすぐに閉じる。部品が無くなるとき undefined を渡す
   */
  closeRef: (close: (() => boolean) | undefined) => void;
  /** ペインの名前（読み上げに使う） */
  onTitle: (title: string) => void;
}

/** App の名前 → 描く部品。 */
export type AppViews = Readonly<Record<string, Component<AppViewProps>>>;

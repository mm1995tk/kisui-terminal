// App のペインの枠（app_pane.tsx の AppPane）と、App ごとの描く部品の間の取り決め。

import type { Accessor, Component } from "solid-js";

import type { PaneSidebar } from "../../../panes/app.ts";
import type {
  AppPort,
  AppTerminalAct,
  CloseAnswer,
} from "../../../features/apps/port.ts";
import type { AppContext } from "../../../features/apps/context.ts";
import type { KeyValueStore } from "../../../features/key_value_store.ts";
import type { ExtraPane } from "../../../infrastructure/rpc/protocol.ts";

/** App が、置かれた画面に頼むこと。 */
export interface AppOutside {
  /** OS のクリップボードに書く */
  copy(text: string): void;
  /**
   * この PC の OS のクリップボードの文字（無ければ空）。App に渡してよいかは、置かれた画面が決め、渡さないなら、画面には出さず、
   * 理由を持って失敗する
   */
  readClipboard(): Promise<string>;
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
  /**
   * Pane の上の端の帯の、App の部分の要素。帯の面とマシンの名前は kisui が描き、残りの幅は App のもの（Solid の Portal で描く）。
   * 帯が出ていない間は undefined
   */
  bar: Accessor<HTMLElement | undefined>;
  /** 帯の App の部分に、出すものがあるかを知らせる。無く、マシンの名前も出さないなら、kisui は帯ごと出さない */
  useBar: (on: boolean) => void;
  outside: AppOutside;
  /** App のいるワークスペースのコンテキスト（読むだけ）。人が足す・消すたびに替わる */
  context: Accessor<AppContext>;
  /**
   * 保存していないものを捨てて閉じてよいかを、この画面が利用者に聞いている間か（App の答えを待たずに、Tab やワークスペースごと閉じるとき）。
   * その間、App は自動で保存しない（捨てると答えたものが、ファイルに残らないように）
   */
  discardAsked?: boolean;
  /** サイドバーに出す口。無い画面では undefined */
  sidebar?: PaneSidebar;
  /** このペインにキーを向ける関数を渡す（部品が無くなるとき undefined を渡す） */
  focusRef: (focus: (() => void) | undefined) => void;
  /**
   * ペインを閉じる頼みを受ける関数を渡す（保存していないものを、App が確かめるため）。"asked" を返したら、ペインは App が終わるまで
   * 閉じない。"silent" を返すと、保存していないものがあっても閉じる。"unready" を返すか、関数を渡していなければ、保存していないものが
   * 無いときだけ閉じる（kisui serve が確かめる）。部品が無くなるとき undefined を渡す
   */
  closeRef: (close: (() => CloseAnswer) | undefined) => void;
  /**
   * 最初の画面を描けたら呼ぶ（何度呼んでもよい）。それまでは、前に出していた Tab を見せておく。呼ばないと、DRAWN_TIMEOUT_MS
   * （app/desktop/src/panes/app.ts）だけ待つ
   */
  onDrawn: () => void;
  /** ペインの名前（読み上げに使う） */
  onTitle: (title: string) => void;
}

/** App の名前 → 描く部品。 */
export type AppViews = Readonly<Record<string, Component<AppViewProps>>>;

// kisui serve が動かしているプログラム（今はターミナルだけ）のペインの枠（program_pane.tsx）と、それを描く App の部品の間の取り決め。

import type { Component } from "solid-js";

import type {
  AskClipboardRead,
  ClipboardOs,
} from "../../../features/clipboard/clipboard_bridge.ts";
import type {
  AskTransfer,
  TransferOs,
} from "../../../features/file_transfer/transfer.ts";
import type { ShowOsNotification } from "../../../features/os_notify.ts";
import type { Problem } from "../../../features/problem.ts";
import type {
  NewProgram,
  PaneProgram,
} from "../../../features/serve_panes/program.ts";
import type { UrlClick } from "../../../features/url_open.ts";

/**
 * プログラムを描く部品が、置かれた画面に頼むこと。画面（Main Window・Detached Window）ごとに、できることが違う
 * （OS のクリップボード・ファイル転送・OS の通知の native 側の命令と、人に聞く Dialog は、Main Window の画面のもの）ので、
 * 部品は本物を直に読まず、ここから受け取る。
 */
export interface ProgramOutside {
  /** OS のクリップボード */
  clipboard: ClipboardOs;
  /** クリップボードの読み取りを許すかを人に聞く */
  askClipboardRead: AskClipboardRead;
  /** プログラムとのファイル転送 */
  transfer: TransferOs;
  /** ファイル転送を許すかを人に聞く */
  askTransfer: AskTransfer;
  /** OS の通知 */
  notify: ShowOsNotification;
  /** 選んだ文字を OS のクリップボードに入れた（「コピーしました」を出す） */
  copied(): void;
  /** できなかったことを知らせる */
  failed(problem: Problem): void;
  /** 開いたペインの字 1 つの幅（CSS ピクセル）が分かった・変わった */
  cellWidth(width: number): void;
}

/** プログラムを描く部品に渡すもの。部品は、帯の下いっぱいに描く。 */
export interface ProgramViewProps {
  /** 描くプログラム。部品が無くなるまで替わらない */
  program: PaneProgram;
  /** 画面に見えているか（ほかのペインだけを出している・別の Tab を出している・App の後ろに隠れている間は偽。中身は動き続ける） */
  shown: boolean;
  /** 別の Tab を出している間、見せずに描いたまま残しているところか。大きさには、また見えるときに合わせればよい */
  behind: boolean;
  outside: ProgramOutside;
  /** 出している Tab の中で、このペインを、キーを向ける相手にする（ファイルを落とされたとき） */
  onFocus: () => void;
  /** このペインを、別の Tab・別のワークスペースを出していても前に出し、キーを向ける（通知が押されたとき） */
  onFront: () => void;
  /** 画面の URL がクリックされた。開くかどうか・開く先は、置かれた画面が決める（#47） */
  onUrl?: (click: UrlClick) => void;
  /** このペインにキーを向ける関数を渡す（部品が無くなるとき undefined を渡す） */
  focusRef: (focus: (() => void) | undefined) => void;
  /** 最初の画面を描けた。それまで、枠は中身を見せない。プログラムが答えないときも、DRAWN_TIMEOUT_MS で呼ぶ */
  onDrawn: () => void;
}

/** kisui serve が動かすプログラムの、App の側のもの。 */
export interface ProgramApp {
  /** プログラム 1 つを受け持つものを作る */
  create: NewProgram;
  view: Component<ProgramViewProps>;
}

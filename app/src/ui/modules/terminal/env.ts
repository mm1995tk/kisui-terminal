// ターミナルのペイン（TerminalView）が、置かれた画面に頼むこと。画面（Main Window・Detached Window）ごとに、できることが違う
// （OS のクリップボード・ファイル転送・OS の通知の殻の命令と、人に聞く Dialog は、Main Window の画面のもの）ので、
// 部品は本物を直に読まず、ここから受け取る。画面が TerminalEnvContext.Provider で渡す。
import { createContext, useContext } from "solid-js";

import type {
  AskClipboardRead,
  ClipboardOs,
} from "../../../features/clipboard/clipboardBridge.ts";
import type {
  AskTransfer,
  TransferOs,
} from "../../../features/file-transfer/transfer.ts";
import type { ShowOsNotification } from "../../../features/terminal/notify.ts";

/** ターミナルのペインが、置かれた画面に頼むこと。 */
export interface TerminalEnv {
  /** OS のクリップボード */
  clipboard: ClipboardOs;
  /** クリップボードの読み取りを許すかを人に聞く */
  askClipboardRead: AskClipboardRead;
  /** ターミナルのファイル転送 */
  transfer: TransferOs;
  /** ファイル転送を許すかを人に聞く */
  askTransfer: AskTransfer;
  /** OS の通知 */
  notify: ShowOsNotification;
  /** 選んだ文字を OS のクリップボードに入れた（「コピーしました」を出す） */
  copied(): void;
  /** 開いたターミナルの字 1 つの幅（CSS ピクセル）が分かった・変わった */
  cellWidth(width: number): void;
}

/** ターミナルのペインに TerminalEnv を配る。 */
export const TerminalEnvContext = createContext<TerminalEnv>();

/** 今の画面の TerminalEnv。TerminalEnvContext.Provider の外で呼ぶと投げる。 */
export function useTerminalEnv(): TerminalEnv {
  const e = useContext(TerminalEnvContext);
  if (!e) throw new Error("TerminalEnvContext.Provider is missing");
  return e;
}

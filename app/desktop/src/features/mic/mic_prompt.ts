// マイクを使わせるかを人に聞く列（#717）。mic_dialog.tsx が先頭の 1 つを出す。画面にも Tauri にも触らない。
// 答えは 3 つ（Do not allow・Allow once・Always allow on <Machine>）。許す答えは、出してから少したつまで効かない（ask_queue.ts）。
import { createAskQueue } from "../ask_queue.ts";

/** 聞く中身（画面に見せるもの）。 */
export interface MicAskInfo {
  /** マシンの名前 */
  machine: string;
  /** Terminal tab の名前 */
  tab: string;
  /** 録りたいプログラムの名前（分からなければ ""） */
  program: string;
}

/** 人の答え。 */
export type MicAnswer = "deny" | "once" | "always";

const queue = createAskQueue<{ info: MicAskInfo; always: () => void }>();

/** いま画面に出す頼み（先頭 1 つ）。resolve(true) の前に always() を呼ぶと「いつも許す」になる。 */
export const currentMicPrompt = queue.current;

/** いま画面に出している頼みを、許せるようになったか。 */
export const canAllowMic = queue.canAllow;

/** 人に聞く。cancel は、答えが要らなくなったときに断りとして取り下げる。 */
export function askMic(info: MicAskInfo): {
  answer: Promise<MicAnswer>;
  cancel: () => void;
} {
  let remember = false;
  const asked = queue.ask({ info, always: () => (remember = true) });
  return {
    answer: asked.allowed.then((ok) =>
      !ok ? "deny" : remember ? "always" : "once",
    ),
    cancel: asked.cancel,
  };
}
